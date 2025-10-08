package flows

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"q-maw/internal/types"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
)

// PromptBasedFlowManager manages all flows using Dotprompt
type PromptBasedFlowManager struct {
	genkit *genkit.Genkit
}

// NewPromptBasedFlowManager creates a new prompt-based flow manager
func NewPromptBasedFlowManager(g *genkit.Genkit) *PromptBasedFlowManager {
	return &PromptBasedFlowManager{genkit: g}
}

// SetupPromptBasedFlows sets up all flows using Dotprompt
func (pbfm *PromptBasedFlowManager) SetupPromptBasedFlows() {
	// Basic flows
	pbfm.setupBasicPromptFlows()

	// Advanced flows
	pbfm.setupAdvancedPromptFlows()

	// Chat flows
	pbfm.setupChatPromptFlows()

	// RAG flows
	pbfm.setupRAGPromptFlows()

	// Vision flows
	pbfm.setupVisionPromptFlows()

	// Tool flows
	pbfm.setupToolPromptFlows()
}

// setupBasicPromptFlows sets up basic flows using prompts
func (pbfm *PromptBasedFlowManager) setupBasicPromptFlows() {
	// Vanilla flow
	genkit.DefineFlow(pbfm.genkit, "vanilla", func(ctx context.Context, input *types.MenuQuestionInput) (*types.AnswerOutput, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "vanilla")
		if prompt == nil {
			return nil, fmt.Errorf("vanilla prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result types.AnswerOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// Static menu flow
	genkit.DefineFlow(pbfm.genkit, "static-menu", func(ctx context.Context, input *types.MenuQuestionInput) (*types.AnswerOutput, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "static-menu")
		if prompt == nil {
			return nil, fmt.Errorf("static-menu prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result types.AnswerOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})
}

// setupAdvancedPromptFlows sets up advanced flows using prompts
func (pbfm *PromptBasedFlowManager) setupAdvancedPromptFlows() {
	// Generate flow
	genkit.DefineFlow(pbfm.genkit, "generate", func(ctx context.Context, input *types.GenerateInput) (string, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "generate")
		if prompt == nil {
			return "", fmt.Errorf("generate prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return "", err
		}

		return resp.Text(), nil
	})

	// Generate structured flow
	genkit.DefineFlow(pbfm.genkit, "generate-structured", func(ctx context.Context, input *types.GenerateStructuredInput) (*types.MenuItem, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "generate-structured")
		if prompt == nil {
			return nil, fmt.Errorf("generate-structured prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input))
		if err != nil {
			return nil, err
		}

		var result types.MenuItem
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})

	// Generate streaming flow
	genkit.DefineStreamingFlow(pbfm.genkit, "generate-streaming", func(ctx context.Context, input *types.GenerateInput, cb ai.ModelStreamCallback) (string, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "generate-streaming")
		if prompt == nil {
			return "", fmt.Errorf("generate-streaming prompt not found")
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(input), ai.WithStreaming(cb))
		if err != nil {
			return "", err
		}

		return resp.Text(), nil
	})

	// Generate multimodal flow
	genkit.DefineFlow(pbfm.genkit, "generate-multimodal", func(ctx context.Context, input *types.GenerateMultimodalInput) (string, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "generate-multimodal")
		if prompt == nil {
			return "", fmt.Errorf("generate-multimodal prompt not found")
		}

		resp, err := prompt.Execute(ctx,
			ai.WithInput(input),
			ai.WithMessages(
				ai.NewUserMessage(
					ai.NewMediaPart("image/jpeg", input.ImageURL),
					ai.NewTextPart("Process this image"),
				),
			),
		)
		if err != nil {
			return "", err
		}

		return resp.Text(), nil
	})
}

// setupChatPromptFlows sets up chat flows using prompts
func (pbfm *PromptBasedFlowManager) setupChatPromptFlows() {
	chatStore := NewChatHistoryStore()

	genkit.DefineFlow(pbfm.genkit, "chat", func(ctx context.Context, input *types.ChatSessionInput) (*types.ChatSessionOutput, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "chat")
		if prompt == nil {
			return nil, fmt.Errorf("chat prompt not found")
		}

		// Get conversation history
		history := chatStore.GetHistory(input.SessionID)
		historyJSON, _ := json.Marshal(history)

		// Prepare input for prompt
		promptInput := map[string]interface{}{
			"sessionID": input.SessionID,
			"question":  input.Question,
			"history":   string(historyJSON),
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(promptInput))
		if err != nil {
			return nil, err
		}

		var result struct {
			SessionID string `json:"sessionID"`
			Answer    string `json:"answer"`
			History   string `json:"history"`
		}
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		// Store conversation
		chatStore.AddMessage(input.SessionID, types.ChatMessage{Role: "user", Content: input.Question})
		chatStore.AddMessage(input.SessionID, types.ChatMessage{Role: "assistant", Content: result.Answer})

		return &types.ChatSessionOutput{
			SessionID: result.SessionID,
			History:   result.History,
		}, nil
	})
}

// setupRAGPromptFlows sets up RAG flows using prompts
func (pbfm *PromptBasedFlowManager) setupRAGPromptFlows() {
	// RAG menu flow
	genkit.DefineFlow(pbfm.genkit, "rag-menu", func(ctx context.Context, input *types.MenuQuestionInput) (*types.AnswerOutput, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "rag-menu")
		if prompt == nil {
			return nil, fmt.Errorf("rag-menu prompt not found")
		}

		// For now, use static context - in real implementation, retrieve from vector store
		context := "Menu items: Regular Burger $12, Fancy Burger $13, Bacon Burger $13, Everything Burger $14, Chicken Breast Sandwich $12"

		promptInput := map[string]interface{}{
			"question": input.Question,
			"context":  context,
		}

		resp, err := prompt.Execute(ctx, ai.WithInput(promptInput))
		if err != nil {
			return nil, err
		}

		var result types.AnswerOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})
}

// setupVisionPromptFlows sets up vision flows using prompts
func (pbfm *PromptBasedFlowManager) setupVisionPromptFlows() {
	// Vision menu flow
	genkit.DefineFlow(pbfm.genkit, "vision-menu", func(ctx context.Context, input *types.ImageURLInput) (*types.AnswerOutput, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "vision-menu")
		if prompt == nil {
			return nil, fmt.Errorf("vision-menu prompt not found")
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

		var result struct {
			ExtractedText string `json:"extractedText"`
			Answer        string `json:"answer"`
		}
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &types.AnswerOutput{
			Answer: result.Answer,
			Source: "vision-menu",
		}, nil
	})
}

// setupToolPromptFlows sets up tool flows using prompts
func (pbfm *PromptBasedFlowManager) setupToolPromptFlows() {
	// Get menu tool
	getMenuTool := genkit.DefineTool(pbfm.genkit, "getMenu", "Get the current menu items", func(ctx *ai.ToolContext, _ any) ([]*types.MenuItem, error) {
		// Load menu from testdata
		data, err := os.ReadFile("testdata/menu.json")
		if err != nil {
			return nil, err
		}

		var menuItems []*types.MenuItem
		if err := json.Unmarshal(data, &menuItems); err != nil {
			return nil, err
		}

		return menuItems, nil
	})

	// Tool-based menu flow
	genkit.DefineFlow(pbfm.genkit, "tool-menu", func(ctx context.Context, input *types.MenuQuestionInput) (*types.AnswerOutput, error) {
		prompt := genkit.LookupPrompt(pbfm.genkit, "vanilla") // Reuse vanilla prompt
		if prompt == nil {
			return nil, fmt.Errorf("vanilla prompt not found")
		}

		resp, err := prompt.Execute(ctx,
			ai.WithInput(input),
			ai.WithTools(getMenuTool),
		)
		if err != nil {
			return nil, err
		}

		var result types.AnswerOutput
		if err := resp.Output(&result); err != nil {
			return nil, err
		}

		return &result, nil
	})
}
