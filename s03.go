
package main

import (
    "context"
    "slices"

    "github.com/firebase/genkit/go/ai"
    "github.com/firebase/genkit/go/genkit"
    "google.golang.org/genai"
)

type chatSessionInput struct {
    SessionID string `json:"sessionID"`
    Question  string `json:"question"`
}

type chatSessionOutput struct {
    SessionID string        `json:"sessionID"`
    History   []*ai.Message `json:"history"`
}

type chatHistory []*ai.Message
type chatHistoryStore struct {
    preamble chatHistory
    sessions map[string]chatHistory
}

func (ch *chatHistoryStore) Store(sessionID string, history chatHistory) {
    ch.sessions[sessionID] = history
}
func (ch *chatHistoryStore) Retrieve(sessionID string) chatHistory {
    if h, ok := ch.sessions[sessionID]; ok { return h }
    return ch.preamble
}

var FlowS03MultiTurnChat *genkit.Flow[*chatSessionInput, *chatSessionOutput]

func setup03(g *genkit.Genkit, m ai.Model) error {
    chatPreamblePrompt := genkit.DefinePrompt(
        g, "s03_chatPreamble",
        ai.WithMessages(
            ai.NewUserTextMessage("Hi. What's on the menu today?"),
            ai.NewModelTextMessage("I am Q-MAW, a helpful AI waiter. Do you have any questions about the menu?"),
        ),
        ai.WithModel(m),
        ai.WithInputType(dataMenuQuestionInput{}),
        ai.WithOutputFormat(ai.OutputFormatText),
        ai.WithConfig(&genai.GenerateContentConfig{Temperature: genai.Ptr[float32](0.3)}),
    )

    preamble, err := chatPreamblePrompt.Render(context.Background(), map[string]any{
        "menuData": []*menuItem{},
        "question": "",
    })
    if err != nil { return err }

    storedHistory := &chatHistoryStore{
        preamble: chatHistory(preamble.Messages),
        sessions: make(map[string]chatHistory),
    }

    FlowS03MultiTurnChat = genkit.DefineFlow(
        g, "s03_multiTurnChat",
        func(ctx context.Context, input *chatSessionInput) (*chatSessionOutput, error) {
            history := storedHistory.Retrieve(input.SessionID)
            msg := &ai.Message{Content: []*ai.Part{ai.NewTextPart(input.Question)}, Role: ai.RoleUser}
            messages := append(slices.Clip(history), msg)
            resp, err := genkit.Generate(ctx, g, ai.WithModel(m), ai.WithMessages(messages...))
            if err != nil { return nil, err }
            messages = append(messages, resp.Message)
            storedHistory.Store(input.SessionID, messages)
            return &chatSessionOutput{SessionID: input.SessionID, History: messages}, nil
        },
    )
    return nil
}
