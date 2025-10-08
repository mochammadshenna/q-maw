package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"q-maw/internal/config"
	"q-maw/internal/server"

	"github.com/firebase/genkit/go/genkit"
	"github.com/firebase/genkit/go/plugins/googlegenai"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// IntegrationTestSuite provides integration tests for the Q-MAW API
type IntegrationTestSuite struct {
	suite.Suite
	server *httptest.Server
	client *http.Client
}

func (suite *IntegrationTestSuite) SetupSuite() {
	// Set up test environment
	os.Setenv("GEMINI_API_KEY", "test-key")
	os.Setenv("GENKIT_ENV", "test")

	// Initialize Genkit
	ctx := context.Background()
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Create test configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         "localhost",
			Port:         "9005",
			ReadTimeout:  30,
			WriteTimeout: 30,
		},
		Genkit: config.GenkitConfig{
			Environment: "test",
			PromptDir:   "prompts",
		},
		AI: config.AIConfig{
			ModelName:    "googleai/gemini-2.5-flash",
			EmbedderName: "text-embedding-004",
		},
	}

	// Create server
	srv := server.New(cfg, g, nil)

	// Create test server
	suite.server = httptest.NewServer(srv.Router)
	suite.client = &http.Client{
		Timeout: 30 * time.Second,
	}
}

func (suite *IntegrationTestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
}

func (suite *IntegrationTestSuite) TestHealthEndpoint() {
	resp, err := suite.client.Get(suite.server.URL + "/health")
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), "healthy", response["status"])
	assert.NotNil(suite.T(), response["timestamp"])
	assert.Equal(suite.T(), "1.0.0", response["version"])
}

func (suite *IntegrationTestSuite) TestAPIDocumentationEndpoint() {
	resp, err := suite.client.Get(suite.server.URL + "/api")
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.Equal(suite.T(), "Q-MAW API", response["name"])
	assert.Equal(suite.T(), "1.0.0", response["version"])
	assert.Equal(suite.T(), "AI-powered menu management system", response["description"])
	assert.NotNil(suite.T(), response["flows"])
	assert.NotNil(suite.T(), response["endpoints"])
}

func (suite *IntegrationTestSuite) TestVanillaEndpoint() {
	requestBody := map[string]interface{}{
		"question": "What is a good appetizer for a Mexican restaurant?",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/vanilla",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.NotNil(suite.T(), response["text"])
	assert.IsType(suite.T(), "", response["text"])
}

func (suite *IntegrationTestSuite) TestGenerateEndpoint() {
	requestBody := map[string]interface{}{
		"prompt": "Create a simple lunch menu",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/generate",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response string
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.NotEmpty(suite.T(), response)
}

func (suite *IntegrationTestSuite) TestChatEndpoint() {
	requestBody := map[string]interface{}{
		"message":    "I have a gluten allergy. What can you recommend?",
		"session_id": "test_session_123",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/chat",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.NotNil(suite.T(), response["response"])
	assert.Equal(suite.T(), "test_session_123", response["session_id"])
	assert.NotNil(suite.T(), response["timestamp"])
}

func (suite *IntegrationTestSuite) TestGenerateStructuredEndpoint() {
	requestBody := map[string]interface{}{
		"theme":   "French",
		"course":  "dessert",
		"dietary": "vegetarian",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/generate-structured",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.NotNil(suite.T(), response["name"])
	assert.NotNil(suite.T(), response["description"])
	assert.NotNil(suite.T(), response["price"])
	assert.NotNil(suite.T(), response["ingredients"])
	assert.NotNil(suite.T(), response["allergens"])
	assert.NotNil(suite.T(), response["dietary"])
}

func (suite *IntegrationTestSuite) TestGenerateStreamingEndpoint() {
	requestBody := map[string]interface{}{
		"prompt": "Create a breakfast menu for a healthy cafe",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/generate-streaming",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.NotNil(suite.T(), response["stream"])
	assert.IsType(suite.T(), "", response["stream"])
}

func (suite *IntegrationTestSuite) TestGenerateMultimodalEndpoint() {
	requestBody := map[string]interface{}{
		"image_url": "https://example.com/menu.jpg",
		"question":  "What are the vegetarian options?",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/generate-multimodal",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.NotNil(suite.T(), response["analysis"])
	assert.NotNil(suite.T(), response["items"])
}

func (suite *IntegrationTestSuite) TestRAGMenuEndpoint() {
	requestBody := map[string]interface{}{
		"query":       "Find spicy Asian dishes",
		"max_results": 3,
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/rag-menu",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.NotNil(suite.T(), response["results"])
	assert.NotNil(suite.T(), response["query"])
	assert.NotNil(suite.T(), response["total_results"])
}

func (suite *IntegrationTestSuite) TestVisionMenuEndpoint() {
	requestBody := map[string]interface{}{
		"image_url": "https://example.com/restaurant.jpg",
		"context":   "Analyze this restaurant menu board",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/vision-menu",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.NotNil(suite.T(), response["analysis"])
	assert.NotNil(suite.T(), response["menu_items"])
}

func (suite *IntegrationTestSuite) TestInvalidJSONRequest() {
	resp, err := suite.client.Post(
		suite.server.URL+"/vanilla",
		"application/json",
		bytes.NewBufferString("invalid json"),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusBadRequest, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.Contains(suite.T(), response["error"], "invalid JSON input")
}

func (suite *IntegrationTestSuite) TestMissingRequiredFields() {
	requestBody := map[string]interface{}{
		"wrong_field": "value",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/vanilla",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusInternalServerError, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)

	assert.Contains(suite.T(), response["error"], "question field is required")
}

func (suite *IntegrationTestSuite) TestInvalidEndpoint() {
	requestBody := map[string]interface{}{
		"test": "data",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.server.URL+"/invalid-endpoint",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusNotFound, resp.StatusCode)
}

func (suite *IntegrationTestSuite) TestCORSHeaders() {
	req, err := http.NewRequest("OPTIONS", suite.server.URL+"/vanilla", nil)
	require.NoError(suite.T(), err)
	req.Header.Set("Origin", "http://localhost:3000")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "Content-Type")

	resp, err := suite.client.Do(req)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusNoContent, resp.StatusCode)
	assert.Equal(suite.T(), "*", resp.Header.Get("Access-Control-Allow-Origin"))
	assert.Equal(suite.T(), "GET, POST, PUT, DELETE, OPTIONS", resp.Header.Get("Access-Control-Allow-Methods"))
	assert.Equal(suite.T(), "Content-Type, Authorization", resp.Header.Get("Access-Control-Allow-Headers"))
}

func (suite *IntegrationTestSuite) TestConcurrentRequests() {
	const numRequests = 10
	const numWorkers = 5

	results := make(chan error, numRequests)

	for i := 0; i < numWorkers; i++ {
		go func(workerID int) {
			for j := 0; j < numRequests/numWorkers; j++ {
				requestBody := map[string]interface{}{
					"question": fmt.Sprintf("Worker %d request %d", workerID, j),
				}
				jsonBody, _ := json.Marshal(requestBody)

				resp, err := suite.client.Post(
					suite.server.URL+"/vanilla",
					"application/json",
					bytes.NewBuffer(jsonBody),
				)
				if err != nil {
					results <- err
					return
				}
				resp.Body.Close()

				if resp.StatusCode != http.StatusOK {
					results <- fmt.Errorf("unexpected status code: %d", resp.StatusCode)
					return
				}

				results <- nil
			}
		}(i)
	}

	// Collect results
	for i := 0; i < numRequests; i++ {
		err := <-results
		assert.NoError(suite.T(), err)
	}
}

func (suite *IntegrationTestSuite) TestResponseTimePerformance() {
	requestBody := map[string]interface{}{
		"prompt": "Create a simple menu",
	}
	jsonBody, _ := json.Marshal(requestBody)

	start := time.Now()
	resp, err := suite.client.Post(
		suite.server.URL+"/generate",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	duration := time.Since(start)

	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	// Response should be reasonably fast for simple generation
	assert.Less(suite.T(), duration, 5*time.Second, "Response time should be less than 5 seconds")
}

// Run the integration test suite
func TestIntegrationTestSuite(t *testing.T) {
	suite.Run(t, new(IntegrationTestSuite))
}

// Benchmark tests for integration
func BenchmarkIntegration_VanillaEndpoint(b *testing.B) {
	// Set up test environment
	os.Setenv("GEMINI_API_KEY", "test-key")
	os.Setenv("GENKIT_ENV", "test")

	// Initialize Genkit
	ctx := context.Background()
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

	// Create test configuration
	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         "localhost",
			Port:         "9005",
			ReadTimeout:  30,
			WriteTimeout: 30,
		},
		Genkit: config.GenkitConfig{
			Environment: "test",
			PromptDir:   "prompts",
		},
		AI: config.AIConfig{
			ModelName:    "googleai/gemini-2.5-flash",
			EmbedderName: "text-embedding-004",
		},
	}

	// Create server
	srv := server.New(cfg, g, nil)
	testServer := httptest.NewServer(srv.Router)
	defer testServer.Close()

	client := &http.Client{Timeout: 30 * time.Second}

	requestBody := map[string]interface{}{
		"question": "What is a good appetizer?",
	}
	jsonBody, _ := json.Marshal(requestBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := client.Post(
			testServer.URL+"/vanilla",
			"application/json",
			bytes.NewBuffer(jsonBody),
		)
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}
