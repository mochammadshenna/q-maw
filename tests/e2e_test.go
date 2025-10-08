package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/stretchr/testify/suite"
)

// E2ETestSuite provides end-to-end tests for complete user workflows
type E2ETestSuite struct {
	suite.Suite
	serverURL string
	client    *http.Client
	serverCmd *exec.Cmd
}

func (suite *E2ETestSuite) SetupSuite() {
	// Set up test environment
	os.Setenv("GEMINI_API_KEY", "AIzaSyCgrCRB5lY4prg50rnZKiGSNOfmk71kNoU")
	os.Setenv("GENKIT_ENV", "test")

	suite.serverURL = "http://localhost:9005"
	suite.client = &http.Client{
		Timeout: 60 * time.Second,
	}

	// Start the actual server
	suite.startServer()

	// Wait for server to be ready
	suite.waitForServer()
}

func (suite *E2ETestSuite) TearDownSuite() {
	if suite.serverCmd != nil && suite.serverCmd.Process != nil {
		suite.serverCmd.Process.Kill()
	}
}

func (suite *E2ETestSuite) startServer() {
	// Start the server in background
	suite.serverCmd = exec.Command("go", "run", "./cmd")
	suite.serverCmd.Env = append(os.Environ(),
		"GEMINI_API_KEY=AIzaSyCgrCRB5lY4prg50rnZKiGSNOfmk71kNoU",
		"GENKIT_ENV=test",
	)

	err := suite.serverCmd.Start()
	require.NoError(suite.T(), err)
}

func (suite *E2ETestSuite) waitForServer() {
	maxRetries := 30
	for i := 0; i < maxRetries; i++ {
		resp, err := suite.client.Get(suite.serverURL + "/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return
		}
		time.Sleep(1 * time.Second)
	}
	suite.T().Fatal("Server failed to start within 30 seconds")
}

func (suite *E2ETestSuite) TestCompleteMenuRecommendationWorkflow() {
	// Step 1: Health check
	resp, err := suite.client.Get(suite.serverURL + "/health")
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	// Step 2: Get API documentation
	resp, err = suite.client.Get(suite.serverURL + "/api")
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	// Step 3: Basic menu question
	requestBody := map[string]interface{}{
		"question": "What is a good appetizer for a Mexican restaurant?",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/vanilla",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var vanillaResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&vanillaResponse)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), vanillaResponse["text"])

	// Step 4: Structured menu generation
	requestBody = map[string]interface{}{
		"theme":   "Mexican",
		"course":  "appetizer",
		"dietary": "vegetarian",
	}
	jsonBody, _ = json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/generate-structured",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var structuredResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&structuredResponse)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), structuredResponse["name"])
	assert.NotNil(suite.T(), structuredResponse["description"])

	// Step 5: Chat interaction with session
	sessionID := "e2e_test_session"
	requestBody = map[string]interface{}{
		"message":    "I have a gluten allergy. What can you recommend?",
		"session_id": sessionID,
	}
	jsonBody, _ = json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/chat",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var chatResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&chatResponse)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), chatResponse["response"])
	assert.Equal(suite.T(), sessionID, chatResponse["session_id"])

	// Step 6: Follow-up chat message
	requestBody = map[string]interface{}{
		"message":    "What about desserts?",
		"session_id": sessionID,
	}
	jsonBody, _ = json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/chat",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var followUpResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&followUpResponse)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), followUpResponse["response"])
	assert.Equal(suite.T(), sessionID, followUpResponse["session_id"])
}

func (suite *E2ETestSuite) TestMenuGenerationWorkflow() {
	// Step 1: Generate streaming menu
	requestBody := map[string]interface{}{
		"prompt": "Create a lunch menu for a healthy cafe",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.serverURL+"/generate-streaming",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var streamingResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&streamingResponse)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), streamingResponse["stream"])

	// Step 2: RAG menu query
	requestBody = map[string]interface{}{
		"query":       "Find spicy Asian dishes",
		"max_results": 3,
	}
	jsonBody, _ = json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/rag-menu",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var ragResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&ragResponse)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), ragResponse["results"])
	assert.NotNil(suite.T(), ragResponse["query"])

	// Step 3: Vision menu analysis
	requestBody = map[string]interface{}{
		"image_url": "https://example.com/restaurant.jpg",
		"context":   "Analyze this restaurant menu board",
	}
	jsonBody, _ = json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/vision-menu",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var visionResponse map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&visionResponse)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), visionResponse["analysis"])
	assert.NotNil(suite.T(), visionResponse["menu_items"])
}

func (suite *E2ETestSuite) TestErrorHandlingWorkflow() {
	// Step 1: Test invalid JSON
	resp, err := suite.client.Post(
		suite.serverURL+"/vanilla",
		"application/json",
		bytes.NewBufferString("invalid json"),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusBadRequest, resp.StatusCode)

	// Step 2: Test missing required fields
	requestBody := map[string]interface{}{
		"wrong_field": "value",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/vanilla",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusInternalServerError, resp.StatusCode)

	// Step 3: Test invalid endpoint
	requestBody = map[string]interface{}{
		"test": "data",
	}
	jsonBody, _ = json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/invalid-endpoint",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()
	assert.Equal(suite.T(), http.StatusNotFound, resp.StatusCode)
}

func (suite *E2ETestSuite) TestPerformanceWorkflow() {
	// Test multiple concurrent requests
	const numRequests = 3
	results := make(chan error, numRequests)

	for i := 0; i < numRequests; i++ {
		go func(requestID int) {
			requestBody := map[string]interface{}{
				"question": fmt.Sprintf("Request %d: What is a good appetizer?", requestID),
			}
			jsonBody, _ := json.Marshal(requestBody)

			start := time.Now()
			resp, err := suite.client.Post(
				suite.serverURL+"/vanilla",
				"application/json",
				bytes.NewBuffer(jsonBody),
			)
			duration := time.Since(start)

			if err != nil {
				results <- err
				return
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				results <- fmt.Errorf("unexpected status code: %d", resp.StatusCode)
				return
			}

			// Check response time (increased timeout)
			if duration > 45*time.Second {
				results <- fmt.Errorf("response time too slow: %v", duration)
				return
			}

			results <- nil
		}(i)
	}

	// Collect results
	for i := 0; i < numRequests; i++ {
		err := <-results
		assert.NoError(suite.T(), err)
	}
}

func (suite *E2ETestSuite) TestCORSWorkflow() {
	// Test OPTIONS request
	req, err := http.NewRequest("OPTIONS", suite.serverURL+"/vanilla", nil)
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

func (suite *E2ETestSuite) TestSecurityWorkflow() {
	// Test SQL injection attempt
	requestBody := map[string]interface{}{
		"question": "'; DROP TABLE users; --",
	}
	jsonBody, _ := json.Marshal(requestBody)

	resp, err := suite.client.Post(
		suite.serverURL+"/vanilla",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	// Should not crash and should return a response
	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	var response map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response["text"])

	// Test XSS attempt
	requestBody = map[string]interface{}{
		"question": "<script>alert('xss')</script>",
	}
	jsonBody, _ = json.Marshal(requestBody)

	resp, err = suite.client.Post(
		suite.serverURL+"/vanilla",
		"application/json",
		bytes.NewBuffer(jsonBody),
	)
	require.NoError(suite.T(), err)
	defer resp.Body.Close()

	assert.Equal(suite.T(), http.StatusOK, resp.StatusCode)

	err = json.NewDecoder(resp.Body).Decode(&response)
	require.NoError(suite.T(), err)
	assert.NotNil(suite.T(), response["text"])
}

func (suite *E2ETestSuite) TestDataValidationWorkflow() {
	// Test various input types and edge cases
	testCases := []struct {
		name        string
		endpoint    string
		requestBody map[string]interface{}
		expectError bool
	}{
		{
			name:     "Empty question",
			endpoint: "/vanilla",
			requestBody: map[string]interface{}{
				"question": "",
			},
			expectError: false, // Should handle empty input gracefully
		},
		{
			name:     "Very long question",
			endpoint: "/vanilla",
			requestBody: map[string]interface{}{
				"question": strings.Repeat("This is a very long question. ", 100),
			},
			expectError: false,
		},
		{
			name:     "Special characters",
			endpoint: "/vanilla",
			requestBody: map[string]interface{}{
				"question": "What about émojis 🍕 and special chars: @#$%^&*()",
			},
			expectError: false,
		},
		{
			name:     "Missing session ID",
			endpoint: "/chat",
			requestBody: map[string]interface{}{
				"message": "Hello",
			},
			expectError: false, // Should use default session ID
		},
		{
			name:     "Invalid dietary restriction",
			endpoint: "/generate-structured",
			requestBody: map[string]interface{}{
				"theme":   "Italian",
				"course":  "main",
				"dietary": "invalid-dietary-type",
			},
			expectError: false, // Should handle gracefully
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tc.requestBody)

			resp, err := suite.client.Post(
				suite.serverURL+tc.endpoint,
				"application/json",
				bytes.NewBuffer(jsonBody),
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			if tc.expectError {
				assert.NotEqual(t, http.StatusOK, resp.StatusCode)
			} else {
				assert.Equal(t, http.StatusOK, resp.StatusCode)
			}
		})
	}
}

// Run the E2E test suite
func TestE2ETestSuite(t *testing.T) {
	suite.Run(t, new(E2ETestSuite))
}

// Benchmark tests for E2E
func BenchmarkE2E_CompleteWorkflow(b *testing.B) {
	// Set up test environment
	os.Setenv("GEMINI_API_KEY", "AIzaSyCgrCRB5lY4prg50rnZKiGSNOfmk71kNoU")
	os.Setenv("GENKIT_ENV", "test")

	client := &http.Client{Timeout: 30 * time.Second}
	serverURL := "http://localhost:9005"

	// Wait for server to be ready
	for i := 0; i < 30; i++ {
		resp, err := client.Get(serverURL + "/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			break
		}
		time.Sleep(1 * time.Second)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		// Complete workflow: health -> vanilla -> chat
		resp, err := client.Get(serverURL + "/health")
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()

		requestBody := map[string]interface{}{
			"question": "What is a good appetizer?",
		}
		jsonBody, _ := json.Marshal(requestBody)

		resp, err = client.Post(
			serverURL+"/vanilla",
			"application/json",
			bytes.NewBuffer(jsonBody),
		)
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()

		requestBody = map[string]interface{}{
			"message":    "Hello",
			"session_id": "benchmark_session",
		}
		jsonBody, _ = json.Marshal(requestBody)

		resp, err = client.Post(
			serverURL+"/chat",
			"application/json",
			bytes.NewBuffer(jsonBody),
		)
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}
