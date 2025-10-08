package flows

import (
	"context"

	"q-maw/internal/types"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

// SetupVisionFlows sets up vision-related flows
func SetupVisionFlows(g *genkit.Genkit, model ai.Model) {
	// Read menu from image
	genkit.DefineFlow(g, "read-menu", func(ctx context.Context, input *types.ImageURLInput) (string, error) {
		resp, err := genkit.Generate(ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithMessages(
				ai.NewUserMessage(
					ai.NewMediaPart("image/jpeg", input.ImageURL),
					ai.NewTextPart("Extract all text from this menu image in order."),
				),
			),
			ai.WithConfig(&genai.GenerateContentConfig{
				Temperature: genai.Ptr[float32](0.1),
			}),
		)
		if err != nil {
			return "", err
		}

		return resp.Text(), nil
	})

	// Vision menu question
	genkit.DefineFlow(g, "vision-menu", func(ctx context.Context, input *types.ImageURLInput) (*types.AnswerOutput, error) {
		// First extract text from image
		menuText, err := genkit.Generate(ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithMessages(
				ai.NewUserMessage(
					ai.NewMediaPart("image/jpeg", input.ImageURL),
					ai.NewTextPart("Extract all text from this menu image."),
				),
			),
		)
		if err != nil {
			return nil, err
		}

		// Then answer question about the menu
		prompt := "You are Walt, a helpful AI assistant. Here is the menu text extracted from an image:\n\n" + menuText.Text() + "\n\nAnswer this question: " + input.Prompt

		resp, err := genkit.Generate(ctx, g,
			ai.WithModel(model),
			ai.WithPrompt(prompt),
		)
		if err != nil {
			return nil, err
		}

		return &types.AnswerOutput{
			Answer: resp.Text(),
			Source: "vision-menu",
		}, nil
	})
}
