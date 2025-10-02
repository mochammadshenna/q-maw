
package main

import (
    "context"
    "encoding/base64"
    "os"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/genkit"
    "google.golang.org/genai"
)

type imageURLInput struct {
    ImageURL string `json:"imageUrl"`
}

var (
    FlowS05ReadMenu           *genkit.Flow[struct{}, string]
    FlowS05TextMenuQuestion   *genkit.Flow[*textMenuQuestionInput, *answerOutput]
    FlowS05VisionMenuQuestion *genkit.Flow[*menuQuestionInput, *answerOutput]
)

func setup05(g *genkit.Genkit, model ai.Model) error {
    visionPrompt := genkit.DefinePrompt(
        g, "s05_readMenu",
        ai.WithPrompt("Extract _all_ of the text, in order, from the following image of a restaurant menu.\n\n{{media url=imageUrl}}"),
        ai.WithModel(model),
        ai.WithInputType(imageURLInput{}),
        ai.WithOutputFormat(ai.OutputFormatText),
        ai.WithConfig(&genai.GenerateContentConfig{Temperature: genai.Ptr[float32](0.1)}),
    )

    textMenuPrompt := genkit.DefinePrompt(
        g, "s05_textMenu",
        ai.WithPrompt("You are Q-MAW. Here is the text of today's menu:\n{{menuText}}\nAnswer the customer's question: {{question}}?"),
        ai.WithModel(model),
        ai.WithInputType(textMenuQuestionInput{}),
        ai.WithOutputFormat(ai.OutputFormatText),
        ai.WithConfig(&genai.GenerateContentConfig{Temperature: genai.Ptr[float32](0.3)}),
    )

    FlowS05ReadMenu = genkit.DefineFlow(
        g, "s05_readMenuFlow",
        func(ctx context.Context, _ struct{}) (string, error) {
            image, err := os.ReadFile("testdata/menu.png")
            if err != nil { return "", err }
            data := make([]byte, base64.StdEncoding.EncodedLen(len(image)))
            base64.StdEncoding.Encode(data, image)
            imageDataURL := "data:image/png;base64," + string(data)
            presp, err := visionPrompt.Execute(ctx, ai.WithInput(&imageURLInput{ImageURL: imageDataURL}))
            if err != nil { return "", err }
            return presp.Message.Content[0].Text, nil
        },
    )

    FlowS05TextMenuQuestion = genkit.DefineFlow(
        g, "s05_textMenuQuestion",
        func(ctx context.Context, input *textMenuQuestionInput) (*answerOutput, error) {
            presp, err := textMenuPrompt.Execute(ctx, ai.WithInput(input))
            if err != nil { return nil, err }
            return &answerOutput{Answer: presp.Message.Content[0].Text}, nil
        },
    )

    FlowS05VisionMenuQuestion = genkit.DefineFlow(
        g, "s05_visionMenuQuestion",
        func(ctx context.Context, input *menuQuestionInput) (*answerOutput, error) {
            menuText, err := FlowS05ReadMenu.Run(ctx, struct{}{})
            if err != nil { return nil, err }
            return FlowS05TextMenuQuestion.Run(ctx, &textMenuQuestionInput{MenuText: menuText, Question: input.Question})
        },
    )

    return nil
}
