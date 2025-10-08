package flows

import (
	"context"
	"fmt"

	"q-maw/internal/types"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

// SetupAdvancedFlows sets up advanced flows
func SetupAdvancedFlows(g *genkit.Genkit, model ai.Model) {
	// Basic generation flow
	genkit.DefineFlow(g, "generate", func(ctx context.Context, input *types.GenerateInput) (string, error) {
		resp, err := genkit.Generate(ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(input.Prompt),
			ai.WithConfig(&genai.GenerateContentConfig{
				Temperature: genai.Ptr[float32](0.7),
			}),
		)
		if err != nil {
			return "", err
		}
		return resp.Text(), nil
	})

	// Structured output flow
	genkit.DefineFlow(g, "generate-structured", func(ctx context.Context, input *types.GenerateStructuredInput) (*types.MenuItem, error) {
		item, _, err := genkit.GenerateData[types.MenuItem](ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithConfig(&genai.GenerateContentConfig{
				MaxOutputTokens: int32(500),
				Temperature:     genai.Ptr(float32(0.7)),
			}),
			ai.WithSystem("You are a food industry marketing consultant. Always provide accurate nutritional information."),
			ai.WithPrompt(input.Prompt),
		)
		if err != nil {
			return nil, err
		}
		return item, nil
	})

	// Streaming flow
	genkit.DefineStreamingFlow(g, "generate-streaming", func(ctx context.Context, input *types.GenerateInput, cb ai.ModelStreamCallback) (string, error) {
		resp, err := genkit.Generate(ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(input.Prompt),
			ai.WithStreaming(cb),
		)
		if err != nil {
			return "", err
		}
		return resp.Text(), nil
	})

	// Multimodal flow
	genkit.DefineFlow(g, "generate-multimodal", func(ctx context.Context, input *types.GenerateMultimodalInput) (string, error) {
		resp, err := genkit.Generate(ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithMessages(
				ai.NewUserMessage(
					ai.NewMediaPart("image/jpeg", input.ImageURL),
					ai.NewTextPart(input.Prompt),
				),
			),
		)
		if err != nil {
			return "", err
		}
		return resp.Text(), nil
	})

	// Cached flow
	genkit.DefineFlow(g, "generate-cached", func(ctx context.Context, input *types.GenerateInput) (string, error) {
		resp, err := genkit.Generate(ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(input.Prompt),
		)
		if err != nil {
			return "", err
		}
		return resp.Text(), nil
	})

	// JSONL format flow
	genkit.DefineFlow(g, "generate-jsonl", func(ctx context.Context, input *types.GenerateInput) (string, error) {
		resp, err := genkit.Generate(ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(input.Prompt),
			ai.WithOutputFormat(ai.OutputFormatJSONL),
		)
		if err != nil {
			return "", err
		}
		return resp.Text(), nil
	})

	// Function-based prompt flow
	genkit.DefineFlow(g, "generate-with-functions", func(ctx context.Context, input *types.GenerateWithFunctionsInput) (string, error) {
		promptFunc := func(topic string) string {
			return fmt.Sprintf("Write a creative story about %s. Make it engaging and suitable for all ages.", topic)
		}

		resp, err := genkit.Generate(ctx, g,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(promptFunc(input.Topic)),
		)
		if err != nil {
			return "", err
		}
		return resp.Text(), nil
	})
}
