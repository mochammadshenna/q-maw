package flows

import (
	"context"
	"fmt"

	"q-maw/internal/types"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// Tool input structures for better UI examples
type WeatherInput struct {
	Location string `json:"location" jsonschema_description:"The location to get weather for"`
}

type ToolCodeReviewInput struct {
	Code      string `json:"code" jsonschema_description:"The code to review"`
	Language  string `json:"language" jsonschema_description:"Programming language"`
	Framework string `json:"framework" jsonschema_description:"Framework being used"`
	Standards string `json:"standards" jsonschema_description:"Coding standards to apply"`
}

type MenuQuestionToolInput struct {
	Question string `json:"question" jsonschema_description:"Question about the menu"`
	Context  string `json:"context" jsonschema_description:"Additional context"`
}

type ImageAnalysisInput struct {
	ImageURL string `json:"image_url" jsonschema_description:"URL of the image to analyze"`
	Question string `json:"question" jsonschema_description:"Question about the image"`
}

type TTSInput struct {
	Text     string `json:"text" jsonschema_description:"Text to convert to speech"`
	Language string `json:"language" jsonschema_description:"Language for TTS"`
	Voice    string `json:"voice" jsonschema_description:"Voice type for TTS"`
}

type ToolProjectStructureInput struct {
	ProjectType string `json:"project_type" jsonschema_description:"Type of project to generate"`
	Language    string `json:"language" jsonschema_description:"Programming language"`
	Framework   string `json:"framework" jsonschema_description:"Framework to use"`
}

// Archipelago Hotels specific input structures
type HotelSearchInput struct {
	Location   string   `json:"location" jsonschema_description:"City or country to search hotels in"`
	StarRating *int     `json:"star_rating,omitempty" jsonschema_description:"Minimum star rating (1-5)"`
	MaxPrice   *float64 `json:"max_price,omitempty" jsonschema_description:"Maximum price per night"`
	Amenities  []string `json:"amenities,omitempty" jsonschema_description:"Required amenities"`
}

type HotelDetailsInput struct {
	HotelID string `json:"hotel_id" jsonschema_description:"ID of the hotel to get details for"`
}

type MenuSearchInput struct {
	Query               string   `json:"query" jsonschema_description:"Search query for menu items"`
	HotelID             *string  `json:"hotel_id,omitempty" jsonschema_description:"Specific hotel ID to search in"`
	Cuisine             *string  `json:"cuisine,omitempty" jsonschema_description:"Cuisine type to filter by"`
	MaxPrice            *float64 `json:"max_price,omitempty" jsonschema_description:"Maximum price for menu items"`
	DietaryRestrictions []string `json:"dietary_restrictions,omitempty" jsonschema_description:"Dietary restrictions (vegetarian, vegan, gluten-free)"`
}

// SetupToolFlows sets up tool-based flows using .prompt files
func SetupToolFlows(g *genkit.Genkit, model ai.Model) {
	// Create tool-based flows that use .prompt files
	createToolBasedFlows(g, model)
}

// createToolBasedFlows creates flows that use .prompt files with tools
func createToolBasedFlows(g *genkit.Genkit, model ai.Model) {
	// Weather Flow using .prompt file
	genkit.DefineFlow(g, "weather-assistant", func(ctx context.Context, input WeatherInput) (map[string]interface{}, error) {
		// Load the weather prompt
		weatherPrompt := genkit.LookupPrompt(g, "weather-tool")
		if weatherPrompt == nil {
			return nil, fmt.Errorf("no prompt named 'weather-tool' found")
		}

		// Execute the prompt with input
		resp, err := weatherPrompt.Execute(ctx,
			ai.WithInput(map[string]any{"location": input.Location}),
		)
		if err != nil {
			return nil, fmt.Errorf("prompt execution failed: %w", err)
		}

		return map[string]interface{}{
			"location": input.Location,
			"response": resp.Text(),
			"source":   "weather-assistant",
		}, nil
	})

	// Code Review Flow using .prompt file
	genkit.DefineFlow(g, "code-review-assistant", func(ctx context.Context, input ToolCodeReviewInput) (map[string]interface{}, error) {
		// Load the code review prompt
		codeReviewPrompt := genkit.LookupPrompt(g, "code-review-tool")
		if codeReviewPrompt == nil {
			return nil, fmt.Errorf("no prompt named 'code-review-tool' found")
		}

		// Execute the prompt with input
		resp, err := codeReviewPrompt.Execute(ctx,
			ai.WithInput(map[string]any{
				"code":      input.Code,
				"language":  input.Language,
				"framework": input.Framework,
				"standards": input.Standards,
			}),
		)
		if err != nil {
			return nil, fmt.Errorf("prompt execution failed: %w", err)
		}

		return map[string]interface{}{
			"code":     input.Code,
			"language": input.Language,
			"response": resp.Text(),
			"source":   "code-review-assistant",
		}, nil
	})

	// Enhanced Tool-based Menu Flow using .prompt file
	genkit.DefineFlow(g, "tool-menu-enhanced", func(ctx context.Context, input *types.MenuQuestionInput) (*types.AnswerOutput, error) {
		// Load the menu prompt
		menuPrompt := genkit.LookupPrompt(g, "menu-tool")
		if menuPrompt == nil {
			return nil, fmt.Errorf("no prompt named 'menu-tool' found")
		}

		// Execute the prompt with input
		resp, err := menuPrompt.Execute(ctx,
			ai.WithInput(map[string]any{
				"question": input.Question,
				"context":  "",
			}),
		)
		if err != nil {
			return nil, fmt.Errorf("prompt execution failed: %w", err)
		}

		return &types.AnswerOutput{
			Answer: resp.Text(),
			Source: "tool-menu-enhanced",
		}, nil
	})

	// Image Analysis Flow using .prompt file
	genkit.DefineFlow(g, "image-analysis", func(ctx context.Context, input ImageAnalysisInput) (map[string]interface{}, error) {
		// Load the image analysis prompt
		imagePrompt := genkit.LookupPrompt(g, "image-analysis-tool")
		if imagePrompt == nil {
			return nil, fmt.Errorf("no prompt named 'image-analysis-tool' found")
		}

		// Execute the prompt with input
		resp, err := imagePrompt.Execute(ctx,
			ai.WithInput(map[string]any{
				"image_url": input.ImageURL,
				"question":  input.Question,
			}),
		)
		if err != nil {
			return nil, fmt.Errorf("prompt execution failed: %w", err)
		}

		return map[string]interface{}{
			"image_url": input.ImageURL,
			"question":  input.Question,
			"response":  resp.Text(),
			"source":    "image-analysis",
		}, nil
	})

	// TTS Flow using .prompt file
	genkit.DefineFlow(g, "text-to-speech", func(ctx context.Context, input TTSInput) (map[string]interface{}, error) {
		// Load the TTS prompt
		ttsPrompt := genkit.LookupPrompt(g, "tts-tool")
		if ttsPrompt == nil {
			return nil, fmt.Errorf("no prompt named 'tts-tool' found")
		}

		// Execute the prompt with input
		resp, err := ttsPrompt.Execute(ctx,
			ai.WithInput(map[string]any{
				"text":     input.Text,
				"language": input.Language,
				"voice":    input.Voice,
			}),
		)
		if err != nil {
			return nil, fmt.Errorf("prompt execution failed: %w", err)
		}

		return map[string]interface{}{
			"text":     input.Text,
			"language": input.Language,
			"response": resp.Text(),
			"source":   "text-to-speech",
		}, nil
	})

	// Note: project-structure-generator is already defined in workflow-flows.go

	// Hotel Search Flow using .prompt file
	genkit.DefineFlow(g, "hotel-search", func(ctx context.Context, input HotelSearchInput) (map[string]interface{}, error) {
		// Load the hotel search prompt
		hotelSearchPrompt := genkit.LookupPrompt(g, "hotel-search-tool")
		if hotelSearchPrompt == nil {
			return nil, fmt.Errorf("no prompt named 'hotel-search-tool' found")
		}

		// Prepare input for prompt
		inputMap := map[string]any{
			"location":    input.Location,
			"star_rating": 5,
			"max_price":   500.0,
			"amenities":   []string{"Spa", "Pool", "Beach Access"},
		}

		// Override with provided values
		if input.StarRating != nil {
			inputMap["star_rating"] = *input.StarRating
		}
		if input.MaxPrice != nil {
			inputMap["max_price"] = *input.MaxPrice
		}
		if len(input.Amenities) > 0 {
			inputMap["amenities"] = input.Amenities
		}

		// Execute the prompt with input
		resp, err := hotelSearchPrompt.Execute(ctx,
			ai.WithInput(inputMap),
		)
		if err != nil {
			return nil, fmt.Errorf("prompt execution failed: %w", err)
		}

		return map[string]interface{}{
			"location": input.Location,
			"response": resp.Text(),
			"source":   "hotel-search",
		}, nil
	})

	// Hotel Details Flow using .prompt file
	genkit.DefineFlow(g, "hotel-details", func(ctx context.Context, input HotelDetailsInput) (map[string]interface{}, error) {
		// Load the hotel details prompt
		hotelDetailsPrompt := genkit.LookupPrompt(g, "hotel-details-tool")
		if hotelDetailsPrompt == nil {
			return nil, fmt.Errorf("no prompt named 'hotel-details-tool' found")
		}

		// Execute the prompt with input
		resp, err := hotelDetailsPrompt.Execute(ctx,
			ai.WithInput(map[string]any{"hotel_id": input.HotelID}),
		)
		if err != nil {
			return nil, fmt.Errorf("prompt execution failed: %w", err)
		}

		return map[string]interface{}{
			"hotel_id": input.HotelID,
			"response": resp.Text(),
			"source":   "hotel-details",
		}, nil
	})

	// Menu Search Flow using .prompt file
	genkit.DefineFlow(g, "menu-search", func(ctx context.Context, input MenuSearchInput) (map[string]interface{}, error) {
		// Load the menu search prompt
		menuSearchPrompt := genkit.LookupPrompt(g, "menu-search-tool")
		if menuSearchPrompt == nil {
			return nil, fmt.Errorf("no prompt named 'menu-search-tool' found")
		}

		// Prepare input for prompt
		inputMap := map[string]any{
			"query":                input.Query,
			"hotel_id":             "",
			"cuisine":              "",
			"max_price":            50.0,
			"dietary_restrictions": []string{},
		}

		// Override with provided values
		if input.HotelID != nil {
			inputMap["hotel_id"] = *input.HotelID
		}
		if input.Cuisine != nil {
			inputMap["cuisine"] = *input.Cuisine
		}
		if input.MaxPrice != nil {
			inputMap["max_price"] = *input.MaxPrice
		}
		if len(input.DietaryRestrictions) > 0 {
			inputMap["dietary_restrictions"] = input.DietaryRestrictions
		}

		// Execute the prompt with input
		resp, err := menuSearchPrompt.Execute(ctx,
			ai.WithInput(inputMap),
		)
		if err != nil {
			return nil, fmt.Errorf("prompt execution failed: %w", err)
		}

		return map[string]interface{}{
			"query":    input.Query,
			"response": resp.Text(),
			"source":   "menu-search",
		}, nil
	})

	// Note: testing-standards is already defined in workflow-flows.go

	// Note: TTS flows are already defined in tts.go

	// Note: Voice processing flows are already defined in tts.go

	// Note: image-optimization is already defined in workflow-flows.go

	// Note: dotprompt flows are already defined in dotprompt.go

	// Note: Development flows are already defined in workflow-flows.go
}
