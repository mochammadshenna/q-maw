package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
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

// SecurityTestSuite provides security testing for the Q-MAW API
type SecurityTestSuite struct {
	suite.Suite
	server *httptest.Server
	client *http.Client
}

func (suite *SecurityTestSuite) SetupSuite() {
	// Set up test environment
	os.Setenv("GEMINI_API_KEY", "test-key")
	os.Setenv("GENKIT_ENV", "test")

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

func (suite *SecurityTestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
}

func (suite *SecurityTestSuite) TestSQLInjectionPrevention() {
	testCases := []struct {
		name     string
		payload  string
		endpoint string
	}{
		{
			name:     "Basic SQL injection in vanilla endpoint",
			payload:  "'; DROP TABLE users; --",
			endpoint: "/vanilla",
		},
		{
			name:     "Union-based SQL injection",
			payload:  "' UNION SELECT * FROM users --",
			endpoint: "/vanilla",
		},
		{
			name:     "SQL injection in chat endpoint",
			payload:  "'; INSERT INTO users VALUES ('hacker', 'password'); --",
			endpoint: "/chat",
		},
		{
			name:     "SQL injection in generate endpoint",
			payload:  "'; UPDATE users SET password='hacked'; --",
			endpoint: "/generate",
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			requestBody := map[string]interface{}{}

			switch tc.endpoint {
			case "/vanilla":
				requestBody["question"] = tc.payload
			case "/chat":
				requestBody["message"] = tc.payload
				requestBody["session_id"] = "test_session"
			case "/generate":
				requestBody["prompt"] = tc.payload
			}

			jsonBody, _ := json.Marshal(requestBody)

			resp, err := suite.client.Post(
				suite.server.URL+tc.endpoint,
				"application/json",
				bytes.NewBuffer(jsonBody),
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Should not crash and should return a response
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var response map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&response)
			require.NoError(t, err)
			assert.NotNil(t, response)
		})
	}
}

func (suite *SecurityTestSuite) TestXSSPrevention() {
	testCases := []struct {
		name     string
		payload  string
		endpoint string
	}{
		{
			name:     "Basic XSS in vanilla endpoint",
			payload:  "<script>alert('xss')</script>",
			endpoint: "/vanilla",
		},
		{
			name:     "XSS with event handlers",
			payload:  "<img src=x onerror=alert('xss')>",
			endpoint: "/vanilla",
		},
		{
			name:     "XSS in chat endpoint",
			payload:  "javascript:alert('xss')",
			endpoint: "/chat",
		},
		{
			name:     "XSS with encoded characters",
			payload:  "&#60;script&#62;alert('xss')&#60;/script&#62;",
			endpoint: "/generate",
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			requestBody := map[string]interface{}{}

			switch tc.endpoint {
			case "/vanilla":
				requestBody["question"] = tc.payload
			case "/chat":
				requestBody["message"] = tc.payload
				requestBody["session_id"] = "test_session"
			case "/generate":
				requestBody["prompt"] = tc.payload
			}

			jsonBody, _ := json.Marshal(requestBody)

			resp, err := suite.client.Post(
				suite.server.URL+tc.endpoint,
				"application/json",
				bytes.NewBuffer(jsonBody),
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var response map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&response)
			require.NoError(t, err)
			assert.NotNil(t, response)
		})
	}
}

func (suite *SecurityTestSuite) TestInputValidation() {
	testCases := []struct {
		name        string
		requestBody map[string]interface{}
		endpoint    string
		expectError bool
	}{
		{
			name: "Valid input",
			requestBody: map[string]interface{}{
				"question": "What is a good appetizer?",
			},
			endpoint:    "/vanilla",
			expectError: false,
		},
		{
			name: "Empty input",
			requestBody: map[string]interface{}{
				"question": "",
			},
			endpoint:    "/vanilla",
			expectError: false, // Should handle gracefully
		},
		{
			name: "Missing required field",
			requestBody: map[string]interface{}{
				"wrong_field": "value",
			},
			endpoint:    "/vanilla",
			expectError: true,
		},
		{
			name: "Invalid data type",
			requestBody: map[string]interface{}{
				"question": 123,
			},
			endpoint:    "/vanilla",
			expectError: true,
		},
		{
			name: "Very long input",
			requestBody: map[string]interface{}{
				"question": strings.Repeat("This is a very long question. ", 1000),
			},
			endpoint:    "/vanilla",
			expectError: false, // Should handle gracefully
		},
		{
			name: "Special characters",
			requestBody: map[string]interface{}{
				"question": "Special chars: @#$%^&*()_+-=[]{}|;':\",./<>?",
			},
			endpoint:    "/vanilla",
			expectError: false,
		},
		{
			name: "Unicode characters",
			requestBody: map[string]interface{}{
				"question": "Unicode: 🍕 🍔 🍟 🌮 🌯 🥗 🍜 🍝 🍛 🍣",
			},
			endpoint:    "/vanilla",
			expectError: false,
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			jsonBody, _ := json.Marshal(tc.requestBody)

			resp, err := suite.client.Post(
				suite.server.URL+tc.endpoint,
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

func (suite *SecurityTestSuite) TestCORSConfiguration() {
	testCases := []struct {
		name           string
		origin         string
		method         string
		headers        string
		expectedOrigin string
	}{
		{
			name:           "Valid origin",
			origin:         "http://localhost:3000",
			method:         "POST",
			headers:        "Content-Type",
			expectedOrigin: "*",
		},
		{
			name:           "Different origin",
			origin:         "https://example.com",
			method:         "GET",
			headers:        "Authorization",
			expectedOrigin: "*",
		},
		{
			name:           "No origin",
			origin:         "",
			method:         "OPTIONS",
			headers:        "Content-Type, Authorization",
			expectedOrigin: "*",
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest("OPTIONS", suite.server.URL+"/vanilla", nil)
			require.NoError(t, err)

			if tc.origin != "" {
				req.Header.Set("Origin", tc.origin)
			}
			req.Header.Set("Access-Control-Request-Method", tc.method)
			req.Header.Set("Access-Control-Request-Headers", tc.headers)

			resp, err := suite.client.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusNoContent, resp.StatusCode)
			assert.Equal(t, tc.expectedOrigin, resp.Header.Get("Access-Control-Allow-Origin"))
			assert.Equal(t, "GET, POST, PUT, DELETE, OPTIONS", resp.Header.Get("Access-Control-Allow-Methods"))
			assert.Equal(t, "Content-Type, Authorization", resp.Header.Get("Access-Control-Allow-Headers"))
		})
	}
}

func (suite *SecurityTestSuite) TestRateLimiting() {
	// Test multiple rapid requests to check for rate limiting
	const numRequests = 20
	results := make(chan int, numRequests)

	for i := 0; i < numRequests; i++ {
		go func(requestID int) {
			requestBody := map[string]interface{}{
				"question": "Rate limit test",
			}
			jsonBody, _ := json.Marshal(requestBody)

			resp, err := suite.client.Post(
				suite.server.URL+"/vanilla",
				"application/json",
				bytes.NewBuffer(jsonBody),
			)
			if err != nil {
				results <- 0
				return
			}
			defer resp.Body.Close()

			results <- resp.StatusCode
		}(i)
	}

	// Collect results
	statusCodes := make(map[int]int)
	for i := 0; i < numRequests; i++ {
		statusCode := <-results
		statusCodes[statusCode]++
	}

	// All requests should succeed (no rate limiting implemented yet)
	assert.Equal(suite.T(), numRequests, statusCodes[200])
}

func (suite *SecurityTestSuite) TestHTTPMethods() {
	testCases := []struct {
		name           string
		method         string
		endpoint       string
		expectedStatus int
	}{
		{
			name:           "GET health endpoint",
			method:         "GET",
			endpoint:       "/health",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "GET API documentation",
			method:         "GET",
			endpoint:       "/api",
			expectedStatus: http.StatusOK,
		},
		{
			name:           "POST vanilla endpoint",
			method:         "POST",
			endpoint:       "/vanilla",
			expectedStatus: http.StatusBadRequest, // No body
		},
		{
			name:           "PUT vanilla endpoint",
			method:         "PUT",
			endpoint:       "/vanilla",
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "DELETE vanilla endpoint",
			method:         "DELETE",
			endpoint:       "/vanilla",
			expectedStatus: http.StatusMethodNotAllowed,
		},
		{
			name:           "PATCH vanilla endpoint",
			method:         "PATCH",
			endpoint:       "/vanilla",
			expectedStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest(tc.method, suite.server.URL+tc.endpoint, nil)
			require.NoError(t, err)

			resp, err := suite.client.Do(req)
			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, tc.expectedStatus, resp.StatusCode)
		})
	}
}

func (suite *SecurityTestSuite) TestErrorInformationDisclosure() {
	testCases := []struct {
		name     string
		endpoint string
		payload  string
	}{
		{
			name:     "Invalid JSON",
			endpoint: "/vanilla",
			payload:  "invalid json",
		},
		{
			name:     "Missing required field",
			endpoint: "/vanilla",
			payload:  `{"wrong_field": "value"}`,
		},
		{
			name:     "Invalid endpoint",
			endpoint: "/invalid-endpoint",
			payload:  `{"test": "data"}`,
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			resp, err := suite.client.Post(
				suite.server.URL+tc.endpoint,
				"application/json",
				bytes.NewBufferString(tc.payload),
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			var response map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&response)
			require.NoError(t, err)

			// Error messages should not contain sensitive information
			if errorMsg, ok := response["error"].(string); ok {
				assert.NotContains(t, errorMsg, "database")
				assert.NotContains(t, errorMsg, "password")
				assert.NotContains(t, errorMsg, "secret")
				assert.NotContains(t, errorMsg, "key")
				assert.NotContains(t, errorMsg, "token")
			}
		})
	}
}

func (suite *SecurityTestSuite) TestContentTypeValidation() {
	testCases := []struct {
		name        string
		contentType string
		payload     string
		expectError bool
	}{
		{
			name:        "Valid JSON content type",
			contentType: "application/json",
			payload:     `{"question": "test"}`,
			expectError: false,
		},
		{
			name:        "Invalid content type",
			contentType: "text/plain",
			payload:     `{"question": "test"}`,
			expectError: true,
		},
		{
			name:        "No content type",
			contentType: "",
			payload:     `{"question": "test"}`,
			expectError: true,
		},
		{
			name:        "Wrong content type",
			contentType: "application/xml",
			payload:     `{"question": "test"}`,
			expectError: true,
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			req, err := http.NewRequest("POST", suite.server.URL+"/vanilla", bytes.NewBufferString(tc.payload))
			require.NoError(t, err)

			if tc.contentType != "" {
				req.Header.Set("Content-Type", tc.contentType)
			}

			resp, err := suite.client.Do(req)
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

func (suite *SecurityTestSuite) TestPathTraversal() {
	testCases := []struct {
		name     string
		payload  string
		endpoint string
	}{
		{
			name:     "Path traversal attempt",
			payload:  "../../../etc/passwd",
			endpoint: "/vanilla",
		},
		{
			name:     "Null byte injection",
			payload:  "test\x00.txt",
			endpoint: "/vanilla",
		},
		{
			name:     "Directory traversal",
			payload:  "..\\..\\..\\windows\\system32\\config\\sam",
			endpoint: "/vanilla",
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			requestBody := map[string]interface{}{
				"question": tc.payload,
			}
			jsonBody, _ := json.Marshal(requestBody)

			resp, err := suite.client.Post(
				suite.server.URL+tc.endpoint,
				"application/json",
				bytes.NewBuffer(jsonBody),
			)
			require.NoError(t, err)
			defer resp.Body.Close()

			// Should not crash and should return a response
			assert.Equal(t, http.StatusOK, resp.StatusCode)

			var response map[string]interface{}
			err = json.NewDecoder(resp.Body).Decode(&response)
			require.NoError(t, err)
			assert.NotNil(t, response)
		})
	}
}

// Run the security test suite
func TestSecurityTestSuite(t *testing.T) {
	suite.Run(t, new(SecurityTestSuite))
}
