package flows

import (
	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// SetupBasicFlows sets up basic AI flows
func SetupBasicFlows(g *genkit.Genkit, model ai.Model) {
	// Basic vanilla flow
	// 	genkit.DefineFlow(g, "vanilla", func(ctx context.Context, input *types.MenuQuestionInput) (*types.AnswerOutput, error) {
	// 		resp, err := genkit.Generate(ctx, g,
	// 			ai.WithModel(model),
	// 			ai.WithPrompt("You are a helpful AI assistant named Walt that can answer questions about food. Customer says: "+input.Question),
	// 		)
	// 		if err != nil {
	// 			return nil, err
	// 		}

	// 		return &types.AnswerOutput{
	// 			Answer: resp.Text(),
	// 			Source: "vanilla",
	// 		}, nil
	// 	})

	// 	// Static menu flow
	// 	genkit.DefineFlow(g, "static-menu", func(ctx context.Context, input *types.MenuQuestionInput) (*types.AnswerOutput, error) {
	// 		staticMenu := `Here is today's menu:
	// - The Regular Burger $12 - Classic charbroiled to perfection
	// - The Fancy Burger $13 - Classic burger topped with bacon & Blue Cheese
	// - The Bacon Burger $13 - Bacon cheeseburger with your choice of cheese
	// - Everything Burger $14 - Heinz 57 sauce, American cheese, bacon, fried egg & crispy onion bits
	// - Chicken Breast Sandwich $12 - Tender juicy chicken breast on a brioche roll`

	// 		resp, err := genkit.Generate(ctx, g,
	// 			ai.WithModel(model),
	// 			ai.WithPrompt("You are Walt, a helpful AI assistant. Answer this customer's question about the menu: "+input.Question+"\n\n"+staticMenu),
	// 		)
	// 		if err != nil {
	// 			return nil, err
	// 		}

	//		return &types.AnswerOutput{
	//			Answer: resp.Text(),
	//			Source: "static-menu",
	//		}, nil
	//	})
}
