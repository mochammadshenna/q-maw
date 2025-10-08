package flows

import (
	"context"
	"fmt"

	"q-maw/internal/types"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// SetupDotpromptFlows sets up Dotprompt-based flows
func SetupDotpromptFlows(g *genkit.Genkit) {
	// Menu assistant using Dotprompt - matches documentation name
	genkit.DefineFlow(g, "menu-assistant", func(ctx context.Context, input *types.MenuAssistantInput) (*types.MenuAssistantOutput, error) {
		prompt := genkit.LookupPrompt(g, "menu-assistant")
		if prompt == nil {
			return nil, fmt.Errorf("menu-assistant prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result types.MenuAssistantOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// Menu item generator using Dotprompt - matches documentation name
	genkit.DefineFlow(g, "menu-item-generator", func(ctx context.Context, input *types.MenuItemGeneratorInput) (*types.MenuItem, error) {
		prompt := genkit.LookupPrompt(g, "menu-item-generator")
		if prompt == nil {
			return nil, fmt.Errorf("menu-item-generator prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var item types.MenuItem
		if err := resp.Output(&item); err != nil {
			return nil, err
		}

		return &item, nil
	})

	// Vision menu reader using Dotprompt - matches documentation name
	genkit.DefineFlow(g, "vision-menu-reader", func(ctx context.Context, input *types.VisionMenuReaderInput) (*types.VisionMenuReaderOutput, error) {
		prompt := genkit.LookupPrompt(g, "vision-menu-reader")
		if prompt == nil {
			return nil, fmt.Errorf("vision-menu-reader prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result types.VisionMenuReaderOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// Keep old names for backward compatibility
	genkit.DefineFlow(g, "dotprompt-menu-assistant", func(ctx context.Context, input *types.DotpromptMenuAssistantInput) (map[string]interface{}, error) {
		prompt := genkit.LookupPrompt(g, "menu-assistant")
		if prompt == nil {
			return nil, fmt.Errorf("menu-assistant prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result map[string]interface{}
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return result, nil
	})

	genkit.DefineFlow(g, "dotprompt-menu-generator", func(ctx context.Context, input *types.DotpromptMenuGeneratorInput) (*types.MenuItem, error) {
		prompt := genkit.LookupPrompt(g, "menu-item-generator")
		if prompt == nil {
			return nil, fmt.Errorf("menu-item-generator prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var item types.MenuItem
		if err := resp.Output(&item); err != nil {
			return nil, err
		}

		return &item, nil
	})

	genkit.DefineFlow(g, "dotprompt-vision-reader", func(ctx context.Context, input *types.ImageURLInput) (map[string]interface{}, error) {
		prompt := genkit.LookupPrompt(g, "vision-menu-reader")
		if prompt == nil {
			return nil, fmt.Errorf("vision-menu-reader prompt not found")
		}

		resp, err := prompt.Execute(ctx,
			ai.WithInput(input),
			ai.WithMessages(
				ai.NewUserMessage(
					ai.NewMediaPart("image/jpeg", input.ImageURL),
					ai.NewTextPart("Process this menu image"),
				),
			),
		)
		if err != nil {
			return nil, err
		}

		var result map[string]interface{}
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return result, nil
	})
}
