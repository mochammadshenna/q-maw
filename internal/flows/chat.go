package flows

import (
	"context"
	"encoding/json"

	"q-maw/internal/types"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// ChatHistoryStore manages chat history
type ChatHistoryStore struct {
	sessions map[string][]types.ChatMessage
}

// NewChatHistoryStore creates a new chat history store
func NewChatHistoryStore() *ChatHistoryStore {
	return &ChatHistoryStore{
		sessions: make(map[string][]types.ChatMessage),
	}
}

// GetHistory retrieves chat history for a session
func (chs *ChatHistoryStore) GetHistory(sessionID string) []types.ChatMessage {
	if history, exists := chs.sessions[sessionID]; exists {
		return history
	}
	return []types.ChatMessage{}
}

// AddMessage adds a message to chat history
func (chs *ChatHistoryStore) AddMessage(sessionID string, message types.ChatMessage) {
	chs.sessions[sessionID] = append(chs.sessions[sessionID], message)
}

// SetupChatFlows sets up chat-related flows
func SetupChatFlows(g *genkit.Genkit, model ai.Model, retriever ai.Retriever) *ChatHistoryStore {
	chatStore := NewChatHistoryStore()

	genkit.DefineFlow(g, "chat", func(ctx context.Context, input *types.ChatSessionInput) (*types.ChatSessionOutput, error) {
		history := chatStore.GetHistory(input.SessionID)

		// Convert to AI messages
		var messages []*ai.Message
		for _, msg := range history {
			if msg.Role == "user" {
				messages = append(messages, ai.NewUserTextMessage(msg.Content))
			} else {
				messages = append(messages, ai.NewModelTextMessage(msg.Content))
			}
		}

		// Add current question
		messages = append(messages, ai.NewUserTextMessage(input.Question))

		resp, err := genkit.Generate(ctx, g,
			ai.WithModel(model),
			ai.WithMessages(messages...),
		)
		if err != nil {
			return nil, err
		}

		// Store conversation
		chatStore.AddMessage(input.SessionID, types.ChatMessage{Role: "user", Content: input.Question})
		chatStore.AddMessage(input.SessionID, types.ChatMessage{Role: "assistant", Content: resp.Text()})

		// Update history
		updatedHistory := chatStore.GetHistory(input.SessionID)
		historyJSON, _ := json.Marshal(updatedHistory)

		return &types.ChatSessionOutput{
			SessionID: input.SessionID,
			History:   string(historyJSON),
		}, nil
	})

	return chatStore
}
