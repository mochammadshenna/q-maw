package database

import (
	"context"
	"database/sql"
	"fmt"

	"q-maw/internal/config"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/api"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	_ "github.com/lib/pq"
	pgv "github.com/pgvector/pgvector-go"
)

const provider = "pgvector"

// Database represents the database connection and operations
type Database struct {
	db        *sql.DB
	genkit    *genkit.Genkit
	embedder  ai.Embedder
	retriever ai.Retriever
	config    *config.DatabaseConfig
}

// New creates a new database instance
func New(cfg *config.DatabaseConfig, g *genkit.Genkit) (*Database, error) {
	// Open database connection
	db, err := sql.Open("postgres", cfg.ConnectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Initialize embedder
	embedder := googlegenai.GoogleAIEmbedder(g, cfg.EmbedderName)
	if embedder == nil {
		return nil, fmt.Errorf("embedder %s is not known to the googlegenai plugin", cfg.EmbedderName)
	}

	dbInstance := &Database{
		db:       db,
		genkit:   g,
		embedder: embedder,
		config:   cfg,
	}

	// Initialize retriever
	retriever, err := dbInstance.defineRetriever()
	if err != nil {
		return nil, fmt.Errorf("failed to define retriever: %w", err)
	}
	dbInstance.retriever = retriever

	return dbInstance, nil
}

// Close closes the database connection
func (d *Database) Close() error {
	return d.db.Close()
}

// GetRetriever returns the database retriever
func (d *Database) GetRetriever() ai.Retriever {
	return d.retriever
}

// GetDB returns the underlying sql.DB connection
func (d *Database) GetDB() *sql.DB {
	return d.db
}

// defineRetriever creates a retriever for the database
func (d *Database) defineRetriever() (ai.Retriever, error) {
	retOpts := &ai.RetrieverOptions{
		ConfigSchema: nil,
		Label:        "pgVector",
		Supports: &ai.RetrieverSupports{
			Media: false,
		},
	}

	f := func(ctx context.Context, req *ai.RetrieverRequest) (*ai.RetrieverResponse, error) {
		eres, err := genkit.Embed(ctx, d.genkit,
			ai.WithEmbedder(d.embedder),
			ai.WithDocs(req.Query))
		if err != nil {
			return nil, err
		}

		rows, err := d.db.QueryContext(ctx, `
			SELECT episode_id, season_number, chunk as content
			FROM embeddings
			WHERE show_id = $1
			ORDER BY embedding <#> $2
			LIMIT $3`,
			req.Options, pgv.NewVector(eres.Embeddings[0].Embedding), d.config.MaxResults)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		res := &ai.RetrieverResponse{}
		for rows.Next() {
			var eid, sn int
			var content string
			if err := rows.Scan(&eid, &sn, &content); err != nil {
				return nil, err
			}
			meta := map[string]any{
				"episode_id":    eid,
				"season_number": sn,
			}
			doc := &ai.Document{
				Content:  []*ai.Part{ai.NewTextPart(content)},
				Metadata: meta,
			}
			res.Documents = append(res.Documents, doc)
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return res, nil
	}

	return genkit.DefineRetriever(d.genkit, api.NewName(provider, "shows"), retOpts, f), nil
}

// IndexDocuments indexes documents in the database
func (d *Database) IndexDocuments(ctx context.Context, docs []*ai.Document) error {
	const query = `
		UPDATE embeddings
		SET embedding = $4
		WHERE show_id = $1 AND season_number = $2 AND episode_id = $3
	`

	res, err := genkit.Embed(ctx, d.genkit,
		ai.WithEmbedder(d.embedder),
		ai.WithDocs(docs...))
	if err != nil {
		return err
	}

	// Use batch functionality for efficiency
	for i, emb := range res.Embeddings {
		doc := docs[i]
		args := make([]any, 4)
		for j, k := range []string{"show_id", "season_number", "episode_id"} {
			if a, ok := doc.Metadata[k]; ok {
				args[j] = a
			} else {
				return fmt.Errorf("doc[%d]: missing metadata key %q", i, k)
			}
		}
		args[3] = pgv.NewVector(emb.Embedding)
		if _, err := d.db.ExecContext(ctx, query, args...); err != nil {
			return err
		}
	}
	return nil
}

// IndexExistingRows indexes existing rows in the database
func (d *Database) IndexExistingRows(ctx context.Context) error {
	rows, err := d.db.QueryContext(ctx, `SELECT show_id, season_number, episode_id, chunk FROM embeddings`)
	if err != nil {
		return err
	}
	defer rows.Close()

	var docs []*ai.Document
	for rows.Next() {
		var sid, chunk string
		var sn, eid int
		if err := rows.Scan(&sid, &sn, &eid, &chunk); err != nil {
			return err
		}
		docs = append(docs, &ai.Document{
			Content: []*ai.Part{ai.NewTextPart(chunk)},
			Metadata: map[string]any{
				"show_id":       sid,
				"season_number": sn,
				"episode_id":    eid,
			},
		})
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return d.IndexDocuments(ctx, docs)
}

// SetupDatabase initializes the database with required tables and extensions
func (d *Database) SetupDatabase(ctx context.Context) error {
	// Enable vector extension
	if _, err := d.db.ExecContext(ctx, "CREATE EXTENSION IF NOT EXISTS vector"); err != nil {
		return fmt.Errorf("failed to create vector extension: %w", err)
	}

	// Create embeddings table if it doesn't exist
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS embeddings (
			show_id TEXT NOT NULL,
			season_number INTEGER NOT NULL,
			episode_id INTEGER NOT NULL,
			chunk TEXT,
			embedding vector(768),
			PRIMARY KEY (show_id, season_number, episode_id)
		)
	`
	if _, err := d.db.ExecContext(ctx, createTableSQL); err != nil {
		return fmt.Errorf("failed to create embeddings table: %w", err)
	}

	// Insert sample data if table is empty
	var count int
	if err := d.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM embeddings").Scan(&count); err != nil {
		return fmt.Errorf("failed to check embeddings count: %w", err)
	}

	if count == 0 {
		logger.FromContext(ctx).Info("Inserting sample data...")
		insertSQL := `
			INSERT INTO embeddings (show_id, season_number, episode_id, chunk) VALUES 
				('La Vie', 1,  1,  'Natasha confesses her love for Pierre.'),
				('La Vie', 1,  2,  'Pierre and Natasha become engaged.'),
				('La Vie', 1,  3,  'Margot and Henri divorce.'),
				('Best Friends', 1,  1,  'Alice confesses her love for Oscar.'),
				('Best Friends', 1,  2,  'Oscar and Alice become engaged.'),
				('Best Friends', 1,  3,  'Bob and Pat divorce.')
		`
		if _, err := d.db.ExecContext(ctx, insertSQL); err != nil {
			return fmt.Errorf("failed to insert sample data: %w", err)
		}
	}

	return nil
}

// AskQuestion performs a question-answering query using RAG
func (d *Database) AskQuestion(ctx context.Context, question, show string) ([]*ai.Document, error) {
	res, err := genkit.Retrieve(ctx, d.genkit,
		ai.WithRetriever(d.retriever),
		ai.WithConfig(show),
		ai.WithTextDocs(question))
	if err != nil {
		return nil, err
	}

	return res.Documents, nil
}

// GetStats returns database statistics
func (d *Database) GetStats(ctx context.Context) (map[string]interface{}, error) {
	var totalRows, indexedRows int

	// Count total rows
	if err := d.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM embeddings").Scan(&totalRows); err != nil {
		return nil, err
	}

	// Count indexed rows (rows with embeddings)
	if err := d.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM embeddings WHERE embedding IS NOT NULL").Scan(&indexedRows); err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"total_rows":     totalRows,
		"indexed_rows":   indexedRows,
		"unindexed_rows": totalRows - indexedRows,
	}, nil
}
