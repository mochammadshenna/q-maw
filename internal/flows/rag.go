package flows

import (
	"context"
	"fmt"

	"q-maw/internal/types"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/localvec"
)

// SetupRAGFlows sets up RAG-related flows
func SetupRAGFlows(g *genkit.Genkit, model ai.Model, retriever ai.Retriever) {
	// Index menu items
	genkit.DefineFlow(g, "index-menu", func(ctx context.Context, input []*types.MenuItem) (*types.IndexResult, error) {
		var docs []*ai.Document
		for _, item := range input {
			text := fmt.Sprintf("%s - $%.2f\n%s", item.Title, item.Price, item.Description)
			metadata := map[string]any{"menuItem": item}
			docs = append(docs, ai.DocumentFromText(text, metadata))
		}

		if err := localvec.Index(ctx, docs, nil); err != nil {
			return nil, err
		}

		return &types.IndexResult{Rows: len(input)}, nil
	})

	// RAG menu question
	genkit.DefineFlow(g, "rag-menu", func(ctx context.Context, input *types.MenuQuestionInput) (*types.AnswerOutput, error) {
		// Retrieve relevant documents
		resp, err := genkit.Retrieve(ctx, g,
			ai.WithRetriever(retriever),
			ai.WithTextDocs(input.Question),
			ai.WithConfig(&localvec.RetrieverOptions{K: 3}),
		)
		if err != nil {
			return nil, err
		}

		// Build context from retrieved documents
		var context string
		for _, doc := range resp.Documents {
			context += doc.Content[0].Text + "\n"
		}

		// Generate answer with context
		genResp, err := genkit.Generate(ctx, g,
			ai.WithModel(model),
			ai.WithPrompt("You are Walt, a helpful AI assistant. Answer this customer's question about the menu using the provided context:\n\nContext:\n"+context+"\n\nQuestion: "+input.Question),
		)
		if err != nil {
			return nil, err
		}

		return &types.AnswerOutput{
			Answer: genResp.Text(),
			Source: "rag-menu",
		}, nil
	})
}
