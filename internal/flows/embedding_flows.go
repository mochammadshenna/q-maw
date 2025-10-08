package flows

import (
	"context"
	"fmt"

	"q-maw/internal/types"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
)

// SetupEmbeddingFlows sets up flows that use the enhanced embedding system
func SetupEmbeddingFlows(g *genkit.Genkit) {
	// Hotel recommendation flow with RAG
	genkit.DefineFlow(g, "hotel-recommendation-rag", func(ctx context.Context, input *types.HotelRecommendationInput) (*types.HotelRecommendationOutput, error) {
		logger.FromContext(ctx).Info("Hotel recommendation RAG flow started",
			"guest_id", input.GuestID,
			"query", input.Query,
		)

		// For now, use simple generation without RAG
		// In a real implementation, you would set up retrievers and use them
		response, err := genkit.Generate(ctx, g,
			ai.WithPrompt(fmt.Sprintf(`
You are a hotel concierge AI assistant. Based on the following information, provide personalized hotel recommendations.

Guest Query: %s
Guest ID: %s
City: %s
Country: %s

Please provide:
1. Top 3 hotel recommendations with detailed explanations
2. Why each hotel matches the guest's needs
3. Special considerations based on guest preferences
4. Additional suggestions for activities or services

Be helpful, professional, and focus on guest satisfaction.
			`, input.Query, input.GuestID, input.City, input.Country)),
			ai.WithModelName("googleai/gemini-2.5-flash"),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to generate hotel recommendation: %w", err)
		}

		return &types.HotelRecommendationOutput{
			Recommendations: response.Text(),
			Sources:         []string{"ai-generated"},
			GuestID:         input.GuestID,
		}, nil
	})

	// Menu recommendation flow with RAG
	genkit.DefineFlow(g, "menu-recommendation-rag", func(ctx context.Context, input *types.MenuRecommendationInput) (*types.MenuRecommendationOutput, error) {
		logger.FromContext(ctx).Info("Menu recommendation RAG flow started",
			"guest_id", input.GuestID,
			"query", input.Query,
		)

		// For now, use simple generation without RAG
		response, err := genkit.Generate(ctx, g,
			ai.WithPrompt(fmt.Sprintf(`
You are a restaurant manager AI assistant. Based on the following information, provide personalized menu recommendations.

Guest Query: %s
Guest ID: %s
Category: %s

Please provide:
1. Top 5 menu item recommendations with detailed descriptions
2. Nutritional information and allergen warnings
3. Why each item matches the guest's preferences
4. Alternative suggestions for dietary restrictions
5. Wine or beverage pairing suggestions

Be helpful, professional, and prioritize guest safety regarding allergies and dietary restrictions.
			`, input.Query, input.GuestID, input.Category)),
			ai.WithModelName("googleai/gemini-2.5-flash"),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to generate menu recommendation: %w", err)
		}

		return &types.MenuRecommendationOutput{
			Recommendations: response.Text(),
			Sources:         []string{"ai-generated"},
			GuestID:         input.GuestID,
		}, nil
	})

	// Destination recommendation flow with RAG
	genkit.DefineFlow(g, "destination-recommendation-rag", func(ctx context.Context, input *types.DestinationRecommendationInput) (*types.DestinationRecommendationOutput, error) {
		logger.FromContext(ctx).Info("Destination recommendation RAG flow started",
			"guest_id", input.GuestID,
			"query", input.Query,
		)

		// For now, use simple generation without RAG
		response, err := genkit.Generate(ctx, g,
			ai.WithPrompt(fmt.Sprintf(`
You are a concierge AI assistant specializing in local attractions and activities. Based on the following information, provide personalized destination recommendations.

Guest Query: %s
Guest ID: %s
City: %s

Please provide:
1. Top 5 destination recommendations with detailed descriptions
2. Why each destination matches the guest's interests
3. Practical information (hours, pricing, location)
4. Transportation and accessibility information
5. Seasonal considerations and best times to visit

Be helpful, professional, and focus on creating memorable experiences for the guest.
			`, input.Query, input.GuestID, input.City)),
			ai.WithModelName("googleai/gemini-2.5-flash"),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to generate destination recommendation: %w", err)
		}

		return &types.DestinationRecommendationOutput{
			Recommendations: response.Text(),
			Sources:         []string{"ai-generated"},
			GuestID:         input.GuestID,
		}, nil
	})

	// Service recommendation flow with RAG
	genkit.DefineFlow(g, "service-recommendation-rag", func(ctx context.Context, input *types.ServiceRecommendationInput) (*types.ServiceRecommendationOutput, error) {
		logger.FromContext(ctx).Info("Service recommendation RAG flow started",
			"guest_id", input.GuestID,
			"query", input.Query,
		)

		// For now, use simple generation without RAG
		response, err := genkit.Generate(ctx, g,
			ai.WithPrompt(fmt.Sprintf(`
You are a hotel service specialist AI assistant. Based on the following information, provide personalized service recommendations.

Guest Query: %s
Guest ID: %s
Service Type: %s

Please provide:
1. Top 5 service recommendations with detailed descriptions
2. Why each service matches the guest's needs
3. Pricing and availability information
4. Booking and scheduling details
5. Additional complementary services

Be helpful, professional, and focus on exceeding guest expectations.
			`, input.Query, input.GuestID, input.ServiceType)),
			ai.WithModelName("googleai/gemini-2.5-flash"),
		)
		if err != nil {
			return nil, fmt.Errorf("failed to generate service recommendation: %w", err)
		}

		return &types.ServiceRecommendationOutput{
			Recommendations: response.Text(),
			Sources:         []string{"ai-generated"},
			GuestID:         input.GuestID,
		}, nil
	})

	logger.FromContext(context.Background()).Info("Embedding flows setup completed")
}

// Helper functions

func formatDocuments(docs []*ai.Document) string {
	if len(docs) == 0 {
		return "No relevant information found."
	}

	var result string
	for i, doc := range docs {
		result += fmt.Sprintf("\n--- Document %d ---\n", i+1)
		for _, part := range doc.Content {
			if part.Text != "" {
				result += part.Text + "\n"
			}
		}
		if doc.Metadata != nil {
			result += fmt.Sprintf("Metadata: %+v\n", doc.Metadata)
		}
	}

	return result
}

func extractSources(docs []*ai.Document) []string {
	sources := make([]string, 0, len(docs))
	for _, doc := range docs {
		if doc.Metadata != nil {
			if id, ok := doc.Metadata["id"].(string); ok {
				sources = append(sources, id)
			}
		}
	}
	return sources
}
