package types

// Data structures for the application

// MenuItem represents a menu item
type MenuItem struct {
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	Category    string  `json:"category"`
	Available   bool    `json:"available"`
}

// MenuQuestionInput represents input for menu questions
type MenuQuestionInput struct {
	Question string `json:"question"`
}

// AnswerOutput represents an answer to a question
type AnswerOutput struct {
	Answer string `json:"answer"`
	Source string `json:"source"`
}

// ChatMessage represents a chat message
type ChatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// ChatSessionInput represents input for chat sessions
type ChatSessionInput struct {
	SessionID string `json:"sessionID"`
	Question  string `json:"question"`
}

// ChatSessionOutput represents output for chat sessions
type ChatSessionOutput struct {
	SessionID string `json:"sessionID"`
	History   string `json:"history"` // JSON string for simplicity
}

// IndexResult represents the result of indexing
type IndexResult struct {
	Rows int `json:"rows"`
}

// ImageURLInput represents input for image processing
type ImageURLInput struct {
	ImageURL string `json:"imageUrl"`
	Prompt   string `json:"prompt,omitempty"`
}

// HealthResponse represents health check response
type HealthResponse struct {
	Status    string `json:"status"`
	Timestamp int64  `json:"timestamp"`
	Version   string `json:"version"`
}

// GenerateInput represents input for generation flows
type GenerateInput struct {
	Prompt string `json:"prompt"`
}

// GenerateStructuredInput represents input for structured generation
type GenerateStructuredInput struct {
	Prompt string `json:"prompt"`
}

// GenerateMultimodalInput represents input for multimodal generation
type GenerateMultimodalInput struct {
	ImageURL string `json:"imageUrl"`
	Prompt   string `json:"prompt"`
}

// GenerateWithFunctionsInput represents input for function-based generation
type GenerateWithFunctionsInput struct {
	Topic string `json:"topic"`
}

// DotpromptMenuAssistantInput represents input for dotprompt menu assistant
type DotpromptMenuAssistantInput struct {
	Question string `json:"question"`
	Context  string `json:"context,omitempty"`
}

// DotpromptMenuGeneratorInput represents input for dotprompt menu generator
type DotpromptMenuGeneratorInput struct {
	Theme    string `json:"theme"`
	Category string `json:"category,omitempty"`
}

// MenuAssistantInput represents input for menu assistant flow (matches documentation)
type MenuAssistantInput struct {
	Question string `json:"question"`
	Context  string `json:"context,omitempty"`
}

// MenuAssistantOutput represents output for menu assistant flow (matches documentation)
type MenuAssistantOutput struct {
	Answer string `json:"answer"`
	Source string `json:"source"`
}

// MenuItemGeneratorInput represents input for menu item generator flow (matches documentation)
type MenuItemGeneratorInput struct {
	Theme               string   `json:"theme"`
	Category            string   `json:"category,omitempty"`
	DietaryRestrictions []string `json:"dietary_restrictions,omitempty"`
	PriceRange          string   `json:"price_range,omitempty"`
}

// VisionMenuReaderInput represents input for vision menu reader flow (matches documentation)
type VisionMenuReaderInput struct {
	ImageURL string `json:"imageUrl"`
	Question string `json:"question"`
}

// VisionMenuReaderOutput represents output for vision menu reader flow (matches documentation)
type VisionMenuReaderOutput struct {
	ExtractedText string `json:"extractedText"`
	Answer        string `json:"answer"`
}

// Embedding-related types for RAG flows

// HotelRecommendationInput represents input for hotel recommendation RAG flow
type HotelRecommendationInput struct {
	GuestID string `json:"guest_id"`
	Query   string `json:"query"`
	City    string `json:"city,omitempty"`
	Country string `json:"country,omitempty"`
}

// HotelRecommendationOutput represents output for hotel recommendation RAG flow
type HotelRecommendationOutput struct {
	Recommendations string   `json:"recommendations"`
	Sources         []string `json:"sources"`
	GuestID         string   `json:"guest_id"`
}

// MenuRecommendationInput represents input for menu recommendation RAG flow
type MenuRecommendationInput struct {
	GuestID  string `json:"guest_id"`
	Query    string `json:"query"`
	Category string `json:"category,omitempty"`
}

// MenuRecommendationOutput represents output for menu recommendation RAG flow
type MenuRecommendationOutput struct {
	Recommendations string   `json:"recommendations"`
	Sources         []string `json:"sources"`
	GuestID         string   `json:"guest_id"`
}

// DestinationRecommendationInput represents input for destination recommendation RAG flow
type DestinationRecommendationInput struct {
	GuestID string `json:"guest_id"`
	Query   string `json:"query"`
	City    string `json:"city,omitempty"`
}

// DestinationRecommendationOutput represents output for destination recommendation RAG flow
type DestinationRecommendationOutput struct {
	Recommendations string   `json:"recommendations"`
	Sources         []string `json:"sources"`
	GuestID         string   `json:"guest_id"`
}

// ServiceRecommendationInput represents input for service recommendation RAG flow
type ServiceRecommendationInput struct {
	GuestID     string `json:"guest_id"`
	Query       string `json:"query"`
	ServiceType string `json:"service_type,omitempty"`
}

// ServiceRecommendationOutput represents output for service recommendation RAG flow
type ServiceRecommendationOutput struct {
	Recommendations string   `json:"recommendations"`
	Sources         []string `json:"sources"`
	GuestID         string   `json:"guest_id"`
}
