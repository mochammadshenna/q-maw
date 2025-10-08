package main

import (
	"context"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/firebase/genkit/go/plugins/localvec"

	"q-maw/internal/config"
	"q-maw/internal/database"
	"q-maw/internal/flows"
	"q-maw/internal/server"
)

func main() {
	ctx := context.Background()

	// Load configuration
	cfg := config.Load()

	// Initialize Genkit with Google AI plugin
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
		genkit.WithPromptDir(cfg.Genkit.PromptDir),
	)

	// Initialize models (used by prompt-based flows)
	model := googlegenai.GoogleAIModel(g, cfg.AI.ModelName)
	embedder := googlegenai.GoogleAIEmbedder(g, cfg.AI.EmbedderName)

	logger.FromContext(ctx).Info("Using AI provider: %s with model: %s", 
		cfg.AI.DefaultProvider, cfg.AI.ModelName)

	// Initialize database
	db, err := database.New(&cfg.Database, g)
	if err != nil {
		logger.FromContext(ctx).Warn("Warning: Failed to initialize database: %v", "error", err)
		logger.FromContext(ctx).Info("Continuing without database support...")
	} else {
		defer db.Close()

		// Setup database
		if err := db.SetupDatabase(ctx); err != nil {
			logger.FromContext(ctx).Warn("Warning: Failed to setup database: %v", "error", err)
		} else {
			logger.FromContext(ctx).Info("Database initialized successfully")

			// Auto-index if enabled
			if cfg.Database.AutoIndex {
				if err := db.IndexExistingRows(ctx); err != nil {
					logger.FromContext(ctx).Warn("Warning: Failed to index existing rows: %v", "error", err)
				} else {
					logger.FromContext(ctx).Info("Database indexing completed")
				}
			}
		}
	}

	// Initialize local vector store as fallback
	if err := localvec.Init(); err != nil {
		logger.FromContext(ctx).Warn("Warning: Failed to initialize local vector store: %v", "error", err)
	} else {
		// Setup retriever for RAG (used by prompt-based flows)
		retrieverOptions := &ai.RetrieverOptions{
			Label:    "qmaw-menu-items",
			Supports: &ai.RetrieverSupports{Media: false},
		}
		_, _, err := localvec.DefineRetriever(g, "qmaw-menu-items", localvec.Config{
			Embedder: embedder,
		}, retrieverOptions)
		if err != nil {
			logger.FromContext(ctx).Warn("Warning: Failed to create local retriever: %v", "error", err)
		}
	}

	// Setup prompt-based flows (primary)
	promptFlowManager := flows.NewPromptBasedFlowManager(g)
	promptFlowManager.SetupPromptBasedFlows()

	// Setup workflow flows for development standards
	workflowFlowManager := flows.NewWorkflowFlowManager(g)
	workflowFlowManager.SetupWorkflowFlows()

	// Setup TTS flows for voice interactions
	ttsFlowManager := flows.NewTTSFlowManager(g)
	ttsFlowManager.SetupTTSFlows()

	// Setup Dotprompt flows (includes documentation-compliant flows)
	flows.SetupDotpromptFlows(g)

	// Note: All flows are now set up through the PromptBasedFlowManager above
	// The individual flow setup functions below are commented out to avoid duplicate registration

	// Setup tool flows with the provider's model
	flows.SetupToolFlows(g, model)
	// flows.SetupChatFlows(g, model, retriever)
	// flows.SetupRAGFlows(g, model, retriever)
	// flows.SetupVisionFlows(g, model)
	// flows.SetupEmbeddingFlows(g)

	// Initialize server
	srv := server.New(cfg, g, db)

	logger.FromContext(ctx).Info("Application started successfully")
	logger.FromContext(ctx).Info("Server running on http://%s:%s", cfg.Server.Host, cfg.Server.Port)
	if cfg.Genkit.DeveloperUI {
		logger.FromContext(ctx).Info("Genkit Developer UI: http://localhost:4000")
	}

	// Start server (blocking)
	if err := srv.Start(); err != nil {
		logger.FromContext(ctx).Error("Server error: %v", "error", err)
	}
}
