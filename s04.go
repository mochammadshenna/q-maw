
package main

import (
    "context"
    "fmt"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/genkit"
    "github.com/firebase/genkit/go/plugins/localvec"
    "google.golang.org/genai"
)

var (
    FlowS04IndexMenuItems  *genkit.Flow[[]*menuItem, *struct{ Rows int `json:"rows"` }]
    FlowS04RagMenuQuestion *genkit.Flow[*menuQuestionInput, *answerOutput]
)

func setup04(
    ctx context.Context,
    g *genkit.Genkit,
    docStore *localvec.DocStore,
    retriever ai.Retriever,
    model ai.Model,
) error {
    ragDataMenuPrompt := genkit.DefinePrompt(
        g, "s04_ragDataMenu",
        ai.WithPrompt("You are Q-MAW. Here are relevant items. Answer the customer's question: {{question}}?"),
        ai.WithModel(model),
        ai.WithInputType(dataMenuQuestionInput{}),
        ai.WithOutputFormat(ai.OutputFormatText),
        ai.WithConfig(&genai.GenerateContentConfig{Temperature: genai.Ptr[float32](0.3)}),
    )

    FlowS04IndexMenuItems = genkit.DefineFlow(
        g, "s04_indexMenuItems",
        func(ctx context.Context, input []*menuItem) (*struct{ Rows int `json:"rows"` }, error) {
            var docs []*ai.Document
            for _, m := range input {
                s := fmt.Sprintf("%s %g \n %s", m.Title, m.Price, m.Description)
                metadata := map[string]any{"menuItem": m}
                docs = append(docs, ai.DocumentFromText(s, metadata))
            }
            if err := localvec.Index(ctx, docs, docStore); err != nil { return nil, err }
            return &struct{ Rows int `json:"rows"` }{Rows: len(input)}, nil
        },
    )

    FlowS04RagMenuQuestion = genkit.DefineFlow(
        g, "s04_ragMenuQuestion",
        func(ctx context.Context, input *menuQuestionInput) (*answerOutput, error) {
            resp, err := genkit.Retrieve(ctx, g, ai.WithRetriever(retriever), ai.WithTextDocs(input.Question), ai.WithConfig(&localvec.RetrieverOptions{K: 3}))
            if err != nil { return nil, err }
            var menuItems []*menuItem
            for _, doc := range resp.Documents { menuItems = append(menuItems, doc.Metadata["menuItem"].(*menuItem)) }
            questionInput := &dataMenuQuestionInput{MenuData: menuItems, Question: input.Question}
            presp, err := ragDataMenuPrompt.Execute(ctx, ai.WithInput(questionInput))
            if err != nil { return nil, err }
            return &answerOutput{Answer: presp.Message.Content[0].Text}, nil
        },
    )
    return nil
}
