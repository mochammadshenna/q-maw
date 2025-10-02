
package main

import (
    "context"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/genkit"
)

var (
    FlowS01Vanilla    *genkit.Flow[*menuQuestionInput, *answerOutput]
    FlowS01StaticMenu *genkit.Flow[*menuQuestionInput, *answerOutput]
)

func setup01(g *genkit.Genkit, m ai.Model) error {
    vanilla := genkit.DefinePrompt(
        g, "s01_vanillaPrompt",
        ai.WithPrompt(`You are "Q-MAW", a helpful AI waiter that answers questions about a restaurant menu.
Customer says: {{question}}`),
        ai.WithModel(m),
        ai.WithInputType(menuQuestionInput{Question: "What's on the menu?"}),
    )

    staticDot := genkit.DefinePrompt(
        g, "s01_staticMenuDotPrompt",
        ai.WithPrompt(`You are "Q-MAW". Here is today's menu:
- The Regular Burger $12
- The Fancy Burger $13
- The Bacon Burger $13
- Everything Burger $14
- Chicken Breast Sandwich $12
Answer the customer's question concisely.
Question: {{question}} ?`),
        ai.WithModel(m),
        ai.WithInputType(menuQuestionInput{Question: "What's on the menu?"}),
        ai.WithOutputFormat(ai.OutputFormatText),
    )

    FlowS01Vanilla = genkit.DefineFlow(g, "s01_vanillaAnswer",
        func(ctx context.Context, in *menuQuestionInput) (*answerOutput, error) {
            resp, err := vanilla.Execute(ctx, ai.WithInput(in))
            if err != nil { return nil, err }
            return &answerOutput{Answer: resp.Text()}, nil
        },
    )
    FlowS01StaticMenu = genkit.DefineFlow(g, "s01_staticMenuAnswer",
        func(ctx context.Context, in *menuQuestionInput) (*answerOutput, error) {
            resp, err := staticDot.Execute(ctx, ai.WithInput(in))
            if err != nil { return nil, err }
            return &answerOutput{Answer: resp.Text()}, nil
        },
    )
    return nil
}
