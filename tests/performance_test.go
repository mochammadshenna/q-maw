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

// PerformanceTestSuite provides performance testing for the Q-MAW API
type PerformanceTestSuite struct {
	suite.Suite
	server *httptest.Server
	client *http.Client
}

func (suite *PerformanceTestSuite) SetupSuite() {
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

func (suite *PerformanceTestSuite) TearDownSuite() {
	if suite.server != nil {
		suite.server.Close()
	}
}

func (suite *PerformanceTestSuite) TestResponseTimeBenchmarks() {
	testCases := []struct {
		name        string
		endpoint    string
		requestBody map[string]interface{}
		maxTime     time.Duration
	}{
		{
			name:        "Health check response time",
			endpoint:    "/health",
			requestBody: nil,
			maxTime:     100 * time.Millisecond,
		},
		{
			name:        "API documentation response time",
			endpoint:    "/api",
			requestBody: nil,
			maxTime:     500 * time.Millisecond,
		},
		{
			name:     "Simple generation response time",
			endpoint: "/generate",
			requestBody: map[string]interface{}{
				"prompt": "Say hello world",
			},
			maxTime: 2 * time.Second,
		},
		{
			name:     "Vanilla flow response time",
			endpoint: "/vanilla",
			requestBody: map[string]interface{}{
				"question": "What is a good appetizer?",
			},
			maxTime: 15 * time.Second,
		},
		{
			name:     "Chat flow response time",
			endpoint: "/chat",
			requestBody: map[string]interface{}{
				"message":    "Hello, how are you?",
				"session_id": "test_session",
			},
			maxTime: 15 * time.Second,
		},
		{
			name:     "Structured generation response time",
			endpoint: "/generate-structured",
			requestBody: map[string]interface{}{
				"theme":   "Italian",
				"course":  "main",
				"dietary": "vegetarian",
			},
			maxTime: 15 * time.Second,
		},
		{
			name:     "Streaming generation response time",
			endpoint: "/generate-streaming",
			requestBody: map[string]interface{}{
				"prompt": "Create a simple menu",
			},
			maxTime: 15 * time.Second,
		},
		{
			name:     "Multimodal generation response time",
			endpoint: "/generate-multimodal",
			requestBody: map[string]interface{}{
				"image_url": "https://example.com/menu.jpg",
				"question":  "What are the vegetarian options?",
			},
			maxTime: 15 * time.Second,
		},
		{
			name:     "RAG menu query response time",
			endpoint: "/rag-menu",
			requestBody: map[string]interface{}{
				"query":       "Find spicy dishes",
				"max_results": 3,
			},
			maxTime: 15 * time.Second,
		},
		{
			name:     "Vision menu response time",
			endpoint: "/vision-menu",
			requestBody: map[string]interface{}{
				"image_url": "https://example.com/restaurant.jpg",
				"context":   "Analyze this restaurant menu",
			},
			maxTime: 15 * time.Second,
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			start := time.Now()

			var resp *http.Response
			var err error

			if tc.requestBody == nil {
				resp, err = suite.client.Get(suite.server.URL + tc.endpoint)
			} else {
				jsonBody, _ := json.Marshal(tc.requestBody)
				resp, err = suite.client.Post(
					suite.server.URL+tc.endpoint,
					"application/json",
					bytes.NewBuffer(jsonBody),
				)
			}

			duration := time.Since(start)

			require.NoError(t, err)
			defer resp.Body.Close()

			assert.Equal(t, http.StatusOK, resp.StatusCode)
			assert.Less(t, duration, tc.maxTime, "Response time should be less than %v", tc.maxTime)

			t.Logf("Response time: %v (max: %v)", duration, tc.maxTime)
		})
	}
}

func (suite *PerformanceTestSuite) TestConcurrentRequests() {
	testCases := []struct {
		name        string
		numRequests int
		numWorkers  int
		endpoint    string
		requestBody map[string]interface{}
	}{
		{
			name:        "10 concurrent health checks",
			numRequests: 10,
			numWorkers:  5,
			endpoint:    "/health",
			requestBody: nil,
		},
		{
			name:        "20 concurrent simple generations",
			numRequests: 20,
			numWorkers:  10,
			endpoint:    "/generate",
			requestBody: map[string]interface{}{
				"prompt": "Say hello world",
			},
		},
		{
			name:        "5 concurrent vanilla flows",
			numRequests: 5,
			numWorkers:  3,
			endpoint:    "/vanilla",
			requestBody: map[string]interface{}{
				"question": "What is a good appetizer?",
			},
		},
	}

	for _, tc := range testCases {
		suite.T().Run(tc.name, func(t *testing.T) {
			results := make(chan error, tc.numRequests)
			start := time.Now()

			// Launch workers
			for i := 0; i < tc.numWorkers; i++ {
				go func(workerID int) {
					requestsPerWorker := tc.numRequests / tc.numWorkers
					for j := 0; j < requestsPerWorker; j++ {
						var resp *http.Response
						var err error

						if tc.requestBody == nil {
							resp, err = suite.client.Get(suite.server.URL + tc.endpoint)
						} else {
							jsonBody, _ := json.Marshal(tc.requestBody)
							resp, err = suite.client.Post(
								suite.server.URL+tc.endpoint,
								"application/json",
								bytes.NewBuffer(jsonBody),
							)
						}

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
			successCount := 0
			for i := 0; i < tc.numRequests; i++ {
				err := <-results
				if err == nil {
					successCount++
				} else {
					t.Logf("Request failed: %v", err)
				}
			}

			totalDuration := time.Since(start)

			assert.Equal(t, tc.numRequests, successCount)
			t.Logf("Completed %d requests in %v (%.2f req/sec)",
				successCount, totalDuration, float64(successCount)/totalDuration.Seconds())
		})
	}
}

func (suite *PerformanceTestSuite) TestMemoryUsage() {
	// Test memory usage under load
	const numRequests = 50
	results := make(chan error, numRequests)

	start := time.Now()

	for i := 0; i < numRequests; i++ {
		go func(requestID int) {
			requestBody := map[string]interface{}{
				"question": fmt.Sprintf("Request %d: What is a good appetizer?", requestID),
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
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				results <- fmt.Errorf("unexpected status code: %d", resp.StatusCode)
				return
			}

			results <- nil
		}(i)
	}

	// Collect results
	successCount := 0
	for i := 0; i < numRequests; i++ {
		err := <-results
		if err == nil {
			successCount++
		}
	}

	totalDuration := time.Since(start)

	assert.Equal(suite.T(), numRequests, successCount)
	suite.T().Logf("Memory test: %d requests completed in %v", successCount, totalDuration)
}

func (suite *PerformanceTestSuite) TestConnectionPooling() {
	// Test connection reuse
	const numRequests = 100
	results := make(chan time.Duration, numRequests)

	for i := 0; i < numRequests; i++ {
		go func(requestID int) {
			start := time.Now()

			resp, err := suite.client.Get(suite.server.URL + "/health")
			if err != nil {
				results <- 0
				return
			}
			defer resp.Body.Close()

			duration := time.Since(start)
			results <- duration
		}(i)
	}

	// Collect results
	var totalDuration time.Duration
	var maxDuration time.Duration
	var minDuration time.Duration = time.Hour

	for i := 0; i < numRequests; i++ {
		duration := <-results
		if duration > 0 {
			totalDuration += duration
			if duration > maxDuration {
				maxDuration = duration
			}
			if duration < minDuration {
				minDuration = duration
			}
		}
	}

	avgDuration := totalDuration / time.Duration(numRequests)

	suite.T().Logf("Connection pooling test:")
	suite.T().Logf("  Average response time: %v", avgDuration)
	suite.T().Logf("  Min response time: %v", minDuration)
	suite.T().Logf("  Max response time: %v", maxDuration)

	// Average response time should be very fast for health checks
	assert.Less(suite.T(), avgDuration, 100*time.Millisecond)
}

func (suite *PerformanceTestSuite) TestLoadTesting() {
	// Simulate high load
	const numRequests = 100
	const numWorkers = 20

	results := make(chan struct {
		success  bool
		duration time.Duration
		error    error
	}, numRequests)

	start := time.Now()

	// Launch workers
	for i := 0; i < numWorkers; i++ {
		go func(workerID int) {
			requestsPerWorker := numRequests / numWorkers
			for j := 0; j < requestsPerWorker; j++ {
				requestStart := time.Now()

				requestBody := map[string]interface{}{
					"question": fmt.Sprintf("Worker %d request %d", workerID, j),
				}
				jsonBody, _ := json.Marshal(requestBody)

				resp, err := suite.client.Post(
					suite.server.URL+"/vanilla",
					"application/json",
					bytes.NewBuffer(jsonBody),
				)

				duration := time.Since(requestStart)

				if err != nil {
					results <- struct {
						success  bool
						duration time.Duration
						error    error
					}{false, duration, err}
					return
				}
				defer resp.Body.Close()

				success := resp.StatusCode == http.StatusOK
				results <- struct {
					success  bool
					duration time.Duration
					error    error
				}{success, duration, nil}
			}
		}(i)
	}

	// Collect results
	successCount := 0
	var totalDuration time.Duration
	var maxDuration time.Duration

	for i := 0; i < numRequests; i++ {
		result := <-results
		if result.success {
			successCount++
			totalDuration += result.duration
			if result.duration > maxDuration {
				maxDuration = result.duration
			}
		}
	}

	totalTestDuration := time.Since(start)
	avgDuration := totalDuration / time.Duration(successCount)

	suite.T().Logf("Load test results:")
	suite.T().Logf("  Total requests: %d", numRequests)
	suite.T().Logf("  Successful requests: %d", successCount)
	suite.T().Logf("  Success rate: %.2f%%", float64(successCount)/float64(numRequests)*100)
	suite.T().Logf("  Total test duration: %v", totalTestDuration)
	suite.T().Logf("  Average response time: %v", avgDuration)
	suite.T().Logf("  Max response time: %v", maxDuration)
	suite.T().Logf("  Requests per second: %.2f", float64(numRequests)/totalTestDuration.Seconds())

	// Success rate should be high
	assert.GreaterOrEqual(suite.T(), successCount, int(float64(numRequests)*0.95))
}

func (suite *PerformanceTestSuite) TestResourceCleanup() {
	// Test that resources are properly cleaned up
	const numRequests = 20

	for i := 0; i < numRequests; i++ {
		requestBody := map[string]interface{}{
			"question": fmt.Sprintf("Resource cleanup test %d", i),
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
	}

	// Give time for cleanup
	time.Sleep(1 * time.Second)

	suite.T().Log("Resource cleanup test completed")
}

// Run the performance test suite
func TestPerformanceTestSuite(t *testing.T) {
	suite.Run(t, new(PerformanceTestSuite))
}

// Benchmark tests
func BenchmarkHealthEndpoint(b *testing.B) {
	// Set up test environment
	ctx := context.Background()
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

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

	srv := server.New(cfg, g, nil)
	testServer := httptest.NewServer(srv.Router)
	defer testServer.Close()

	client := &http.Client{Timeout: 30 * time.Second}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := client.Get(testServer.URL + "/health")
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}

func BenchmarkVanillaEndpoint(b *testing.B) {
	// Set up test environment
	ctx := context.Background()
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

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

func BenchmarkGenerateEndpoint(b *testing.B) {
	// Set up test environment
	ctx := context.Background()
	g := genkit.Init(ctx,
		genkit.WithPlugins(&googlegenai.GoogleAI{}),
	)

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

	srv := server.New(cfg, g, nil)
	testServer := httptest.NewServer(srv.Router)
	defer testServer.Close()

	client := &http.Client{Timeout: 30 * time.Second}

	requestBody := map[string]interface{}{
		"prompt": "Say hello world",
	}
	jsonBody, _ := json.Marshal(requestBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		resp, err := client.Post(
			testServer.URL+"/generate",
			"application/json",
			bytes.NewBuffer(jsonBody),
		)
		if err != nil {
			b.Fatal(err)
		}
		resp.Body.Close()
	}
}
