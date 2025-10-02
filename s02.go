
package main

import (
    "context"
    "encoding/json"
    "os"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/genkit"
)

func menu(_ *ai.ToolContext, _ any) ([]*menuItem, error) {
    f, err := os.Open("testdata/menu.json")
    if err != nil { return nil, err }
    defer f.Close()
    var s []*menuItem
    if err := json.NewDecoder(f).Decode(&s); err != nil { return nil, err }
    return s, nil
}

var FlowS02MenuQuestion *genkit.Flow[*menuQuestionInput, *answerOutput]

func setup02(g *genkit.Genkit, m ai.Model) error {
    menuTool := genkit.DefineTool(g, "todaysMenu", "Use this tool to retrieve all the items on today's menu", menu)

    dataMenuPrompt := genkit.DefinePrompt(
        g, "s02_dataMenu",
        ai.WithPrompt(`You are Q-MAW, a helpful AI waiter.
Use the available tools to answer menu questions. DO NOT INVENT ITEMS NOT ON THE MENU.
Question:
{{question}} ?`),
        ai.WithModel(m),
        ai.WithInputType(menuQuestionInput{}),
        ai.WithTools(menuTool),
    )

    FlowS02MenuQuestion = genkit.DefineFlow(g, "s02_menuQuestion",
        func(ctx context.Context, input *menuQuestionInput) (*answerOutput, error) {
            resp, err := dataMenuPrompt.Execute(ctx, ai.WithInput(input))
            if err != nil { return nil, err }
            return &answerOutput{Answer: resp.Text()}, nil
        },
    )
    return nil
}
