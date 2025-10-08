package config

import (
	"os"
	"strconv"
)

// Config holds all configuration for our application
type Config struct {
	Environment    string
	Server         ServerConfig
	Genkit         GenkitConfig
	Database       DatabaseConfig
	AI             AIConfig
	Authentication AuthenticationConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Port         string
	Host         string
	ReadTimeout  int
	WriteTimeout int
}

// GenkitConfig holds Genkit-related configuration
type GenkitConfig struct {
	ProjectID   string
	Environment string
	Telemetry   bool
	DeveloperUI bool
	PromptDir   string
}

// DatabaseConfig holds database-related configuration
type DatabaseConfig struct {
	VectorStorePath  string
	ChatHistoryPath  string
	ConnectionString string
	EmbedderName     string
	MaxResults       int
	AutoIndex        bool
}

// AIConfig holds AI-related configuration
type AIConfig struct {
	// Provider configuration
	DefaultProvider string
	Providers       map[string]ProviderConfig

	// Legacy fields for backward compatibility
	ModelName    string
	EmbedderName string
	APIKey       string
	Temperature  float32
	MaxTokens    int32
}

// ProviderConfig holds configuration for a specific AI provider
type ProviderConfig struct {
	Enabled      bool
	APIKey       string
	ModelName    string
	EmbedderName string
	Temperature  float32
	MaxTokens    int32
	BaseURL      string
}

// AuthenticationConfig holds authentication-related configuration
type AuthenticationConfig struct {
	Method         string   // "bearer", "api_key", "both"
	BearerPriority bool     // true = Bearer first, false = API key first
	RequireAuth    bool     // true = authentication required
	SkipPaths      []string // paths to skip authentication
}

// Load loads configuration from environment variables
func Load() *Config {
	environment := getEnv("ENVIRONMENT", "dev")

	return &Config{
		Environment: environment,
		Server: ServerConfig{
			Port:         getEnv("SERVER_PORT", getDefaultPort(environment)),
			Host:         getEnv("SERVER_HOST", getDefaultHost(environment)),
			ReadTimeout:  getEnvAsInt("SERVER_READ_TIMEOUT", getDefaultReadTimeout(environment)),
			WriteTimeout: getEnvAsInt("SERVER_WRITE_TIMEOUT", getDefaultWriteTimeout(environment)),
		},
		Genkit: GenkitConfig{
			ProjectID:   getEnv("GENKIT_PROJECT_ID", "q-maw"),
			Environment: environment,
			Telemetry:   getEnvAsBool("GENKIT_TELEMETRY", getDefaultTelemetry(environment)),
			DeveloperUI: getEnvAsBool("GENKIT_DEVELOPER_UI", getDefaultDeveloperUI(environment)),
			PromptDir:   getEnv("GENKIT_PROMPT_DIR", "prompts"),
		},
		Database: DatabaseConfig{
			VectorStorePath:  getEnv("VECTOR_STORE_PATH", getDefaultVectorStorePath(environment)),
			ChatHistoryPath:  getEnv("CHAT_HISTORY_PATH", getDefaultChatHistoryPath(environment)),
			ConnectionString: getEnv("DATABASE_URL", getDefaultDatabaseURL(environment)),
			EmbedderName:     getEnv("DB_EMBEDDER_NAME", "text-embedding-004"),
			MaxResults:       getEnvAsInt("DB_MAX_RESULTS", getDefaultMaxResults(environment)),
			AutoIndex:        getEnvAsBool("DB_AUTO_INDEX", getDefaultAutoIndex(environment)),
		},
		AI: AIConfig{
			DefaultProvider: getEnv("AI_DEFAULT_PROVIDER", getDefaultProvider(environment)),
			Providers: map[string]ProviderConfig{
				"google": {
					Enabled:      getEnvAsBool("GOOGLE_AI_ENABLED", getDefaultGoogleEnabled(environment)),
					APIKey:       getEnv("GEMINI_API_KEY", ""),
					ModelName:    getEnv("GOOGLE_MODEL_NAME", getDefaultGoogleModel(environment)),
					EmbedderName: getEnv("GOOGLE_EMBEDDER_NAME", "text-embedding-004"),
					Temperature:  getEnvAsFloat32("GOOGLE_TEMPERATURE", getDefaultTemperature(environment)),
					MaxTokens:    int32(getEnvAsInt("GOOGLE_MAX_TOKENS", getDefaultMaxTokens(environment))),
				},
				"anthropic": {
					Enabled:      getEnvAsBool("ANTHROPIC_AI_ENABLED", getDefaultAnthropicEnabled(environment)),
					APIKey:       getEnv("ANTHROPIC_API_KEY", ""),
					ModelName:    getEnv("ANTHROPIC_MODEL_NAME", "claude-3-5-sonnet-20241022"),
					EmbedderName: getEnv("ANTHROPIC_EMBEDDER_NAME", "text-embedding-3-small"),
					Temperature:  getEnvAsFloat32("ANTHROPIC_TEMPERATURE", getDefaultTemperature(environment)),
					MaxTokens:    int32(getEnvAsInt("ANTHROPIC_MAX_TOKENS", getDefaultMaxTokens(environment))),
				},
				"openai": {
					Enabled:      getEnvAsBool("OPENAI_AI_ENABLED", getDefaultOpenAIEnabled(environment)),
					APIKey:       getEnv("OPENAI_API_KEY", ""),
					ModelName:    getEnv("OPENAI_MODEL_NAME", "gpt-4o-mini"),
					EmbedderName: getEnv("OPENAI_EMBEDDER_NAME", "text-embedding-3-small"),
					Temperature:  getEnvAsFloat32("OPENAI_TEMPERATURE", getDefaultTemperature(environment)),
					MaxTokens:    int32(getEnvAsInt("OPENAI_MAX_TOKENS", getDefaultMaxTokens(environment))),
				},
			},
			// Legacy fields for backward compatibility
			ModelName:    getEnv("AI_MODEL_NAME", getDefaultGoogleModel(environment)),
			EmbedderName: getEnv("AI_EMBEDDER_NAME", "text-embedding-004"),
			APIKey:       getEnv("GEMINI_API_KEY", ""),
			Temperature:  getEnvAsFloat32("AI_TEMPERATURE", getDefaultTemperature(environment)),
			MaxTokens:    int32(getEnvAsInt("AI_MAX_TOKENS", getDefaultMaxTokens(environment))),
		},
		Authentication: AuthenticationConfig{
			Method:         getEnv("AUTH_METHOD", getDefaultAuthMethod(environment)),
			BearerPriority: getEnvAsBool("AUTH_BEARER_PRIORITY", getDefaultBearerPriority(environment)),
			RequireAuth:    getEnvAsBool("AUTH_REQUIRE_AUTH", getDefaultRequireAuth(environment)),
			SkipPaths:      getDefaultSkipPaths(environment),
		},
	}
}

// Helper functions for environment variable parsing
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getEnvAsFloat32(key string, defaultValue float32) float32 {
	if value := os.Getenv(key); value != "" {
		if floatValue, err := strconv.ParseFloat(value, 32); err == nil {
			return float32(floatValue)
		}
	}
	return defaultValue
}

// Environment-specific default functions

// Server defaults
func getDefaultPort(env string) string {
	switch env {
	case "dev":
		return "9005"
	case "staging":
		return "9006"
	case "production":
		return "8080"
	default:
		return "9005"
	}
}

func getDefaultHost(env string) string {
	switch env {
	case "dev":
		return "localhost"
	case "staging":
		return "0.0.0.0"
	case "production":
		return "0.0.0.0"
	default:
		return "localhost"
	}
}

func getDefaultReadTimeout(env string) int {
	switch env {
	case "dev":
		return 30
	case "staging":
		return 60
	case "production":
		return 120
	default:
		return 30
	}
}

func getDefaultWriteTimeout(env string) int {
	switch env {
	case "dev":
		return 30
	case "staging":
		return 60
	case "production":
		return 120
	default:
		return 30
	}
}

// Genkit defaults
func getDefaultTelemetry(env string) bool {
	switch env {
	case "dev":
		return true
	case "staging":
		return true
	case "production":
		return false
	default:
		return true
	}
}

func getDefaultDeveloperUI(env string) bool {
	switch env {
	case "dev":
		return true
	case "staging":
		return false
	case "production":
		return false
	default:
		return true
	}
}

// Database defaults
func getDefaultVectorStorePath(env string) string {
	switch env {
	case "dev":
		return "./data/vector"
	case "staging":
		return "/app/data/vector"
	case "production":
		return "/app/data/vector"
	default:
		return "./data/vector"
	}
}

func getDefaultChatHistoryPath(env string) string {
	switch env {
	case "dev":
		return "./data/chat"
	case "staging":
		return "/app/data/chat"
	case "production":
		return "/app/data/chat"
	default:
		return "./data/chat"
	}
}

func getDefaultDatabaseURL(env string) string {
	switch env {
	case "dev":
		return "postgres://localhost/qmaw?sslmode=disable"
	case "staging":
		return "postgres://staging_user:staging_pass@staging-db:5432/qmaw_staging?sslmode=require"
	case "production":
		return "postgres://prod_user:prod_pass@prod-db:5432/qmaw_prod?sslmode=require"
	default:
		return "postgres://localhost/qmaw?sslmode=disable"
	}
}

func getDefaultMaxResults(env string) int {
	switch env {
	case "dev":
		return 10
	case "staging":
		return 20
	case "production":
		return 50
	default:
		return 10
	}
}

func getDefaultAutoIndex(env string) bool {
	switch env {
	case "dev":
		return false
	case "staging":
		return true
	case "production":
		return true
	default:
		return false
	}
}

// AI defaults
func getDefaultProvider(env string) string {
	switch env {
	case "dev":
		return "google"
	case "staging":
		return "google"
	case "production":
		return "google"
	default:
		return "google"
	}
}

func getDefaultGoogleEnabled(env string) bool {
	switch env {
	case "dev":
		return true
	case "staging":
		return true
	case "production":
		return true
	default:
		return true
	}
}

func getDefaultGoogleModel(env string) string {
	switch env {
	case "dev":
		return "gemini-1.5-flash"
	case "staging":
		return "gemini-1.5-flash"
	case "production":
		return "gemini-1.5-pro"
	default:
		return "gemini-1.5-flash"
	}
}

func getDefaultAnthropicEnabled(env string) bool {
	switch env {
	case "dev":
		return false
	case "staging":
		return true
	case "production":
		return true
	default:
		return false
	}
}

func getDefaultOpenAIEnabled(env string) bool {
	switch env {
	case "dev":
		return false
	case "staging":
		return true
	case "production":
		return true
	default:
		return false
	}
}

func getDefaultTemperature(env string) float32 {
	switch env {
	case "dev":
		return 0.7
	case "staging":
		return 0.5
	case "production":
		return 0.3
	default:
		return 0.7
	}
}

func getDefaultMaxTokens(env string) int {
	switch env {
	case "dev":
		return 1000
	case "staging":
		return 2000
	case "production":
		return 4000
	default:
		return 1000
	}
}

// Authentication defaults
func getDefaultAuthMethod(env string) string {
	switch env {
	case "dev":
		return "both" // Both methods in dev for testing
	case "staging":
		return "bearer" // Bearer priority in staging
	case "production":
		return "bearer" // Bearer priority in production
	default:
		return "both"
	}
}

func getDefaultBearerPriority(env string) bool {
	switch env {
	case "dev":
		return true // Bearer first in dev
	case "staging":
		return true // Bearer first in staging
	case "production":
		return true // Bearer first in production
	default:
		return true
	}
}

func getDefaultRequireAuth(env string) bool {
	switch env {
	case "dev":
		return false // Optional auth in dev
	case "staging":
		return true // Required auth in staging
	case "production":
		return true // Required auth in production
	default:
		return false
	}
}

func getDefaultSkipPaths(env string) []string {
	basePaths := []string{"/health", "/api", "/sse/stats"}

	switch env {
	case "dev":
		// Add more paths to skip in dev
		return append(basePaths, "/")
	case "staging":
		return basePaths
	case "production":
		return basePaths
	default:
		return basePaths
	}
}
