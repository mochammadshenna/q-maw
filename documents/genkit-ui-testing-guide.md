# Genkit UI Testing Guide for Q-MAW

## 🎉 CURRENT STATUS: FULLY FUNCTIONAL ✅

**Genkit UI is working perfectly** with all 30 flows loaded and operational!

## Overview

This comprehensive guide covers testing methodologies, tools, and best practices for the Q-MAW (AI-Powered Menu Management System) using the Genkit Developer UI and automated testing frameworks. All testing procedures include proper logging with `github.com/firebase/genkit/go/core/logger`.

## Genkit Developer UI Setup

### 1. Accessing the Developer UI

The Genkit Developer UI provides a web-based interface for testing and debugging AI flows, prompts, and tools.

**Starting the Developer UI:**
```bash
# Start the main application (includes Developer UI)
make run

# Or start directly with Go
go run cmd/main.go

# Access the UI at: http://localhost:4000
```

**Configuration:**
```go
// In cmd/main.go
g := genkit.Init(ctx,
    genkit.WithPlugins(&googlegenai.GoogleAI{}),
    genkit.WithPromptDir(cfg.Genkit.PromptDir),
)

logger.FromContext(ctx).Info("Genkit Developer UI available",
    "url", "http://localhost:4000",
    "environment", cfg.Genkit.Environment,
)
```

### 2. Developer UI Features

#### Flow Testing Interface
- Interactive flow execution
- Input parameter configuration
- Real-time response monitoring
- Execution history tracking
- Performance metrics visualization

#### Prompt Management
- Prompt template editing
- Variable substitution testing
- Output preview
- Version comparison
- Performance analysis

#### Tool Execution
- Individual tool testing
- Parameter validation
- Response inspection
- Error debugging
- Execution timing

## Testing Methodologies

### 1. Unit Testing for AI Flows

#### Flow Unit Test Structure

```go
package flows_test

import (
    "context"
    "testing"
    "time"
    
    "github.com/firebase/genkit/go/core/logger"
    "github.com/firebase/genkit/go/genkit"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    
    "q-maw/internal/flows"
    "q-maw/internal/config"
)

func TestMenuAssistantFlow(t *testing.T) {
    ctx := context.Background()
    
    // Setup test environment
    cfg := &config.Config{
        Genkit: config.GenkitConfig{
            Environment: "test",
            PromptDir:   "./testdata/prompts",
        },
    }
    
    // Initialize Genkit for testing
    g := genkit.Init(ctx,
        genkit.WithPlugins(&mockGoogleAI{}), // Use mock for testing
        genkit.WithPromptDir(cfg.Genkit.PromptDir),
    )
    
    // Setup flow manager
    flowManager := flows.NewPromptBasedFlowManager(g)
    flowManager.SetupPromptBasedFlows()
    
    logger.FromContext(ctx).Info("Test setup completed",
        "test_name", "TestMenuAssistantFlow",
        "environment", "test",
    )
    
    tests := []struct {
        name           string
        input          flows.MenuAssistantInput
        expectedContains []string
        expectError    bool
        timeout        time.Duration
    }{
        {
            name: "valid_menu_question",
            input: flows.MenuAssistantInput{
                Question: "What are your best appetizers?",
                Context:  "Italian restaurant",
            },
            expectedContains: []string{"appetizer", "recommend"},
            expectError:      false,
            timeout:          30 * time.Second,
        },
        {
            name: "empty_question",
            input: flows.MenuAssistantInput{
                Question: "",
                Context:  "Italian restaurant",
            },
            expectedContains: []string{},
            expectError:      true,
            timeout:          5 * time.Second,
        },
        {
            name: "complex_dietary_question",
            input: flows.MenuAssistantInput{
                Question: "What vegetarian options do you have that are also gluten-free?",
                Context:  "Fine dining hotel restaurant",
            },
            expectedContains: []string{"vegetarian", "gluten-free"},
            expectError:      false,
            timeout:          45 * time.Second,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            ctx := context.Background()
            
            logger.FromContext(ctx).Info("Starting flow test",
                "test_case", tt.name,
                "question_length", len(tt.input.Question),
                "has_context", tt.input.Context != "",
            )
            
            // Create timeout context
            ctxTimeout, cancel := context.WithTimeout(ctx, tt.timeout)
            defer cancel()
            
            // Look up the flow
            flow := genkit.LookupFlow(g, "menu-assistant")
            require.NotNil(t, flow, "menu-assistant flow should be registered")
            
            // Execute flow
            start := time.Now()
            result, err := flow.Execute(ctxTimeout, tt.input)
            duration := time.Since(start)
            
            logger.FromContext(ctx).Info("Flow execution completed",
                "test_case", tt.name,
                "duration_ms", duration.Milliseconds(),
                "has_error", err != nil,
            )
            
            if tt.expectError {
                assert.Error(t, err, "Expected error for test case: %s", tt.name)
                logger.FromContext(ctx).Info("Expected error occurred",
                    "test_case", tt.name,
                    "error", err.Error(),
                )
                return
            }
            
            require.NoError(t, err, "Unexpected error for test case: %s", tt.name)
            
            // Validate result type
            output, ok := result.(*flows.MenuAssistantOutput)
            require.True(t, ok, "Result should be MenuAssistantOutput")
            require.NotEmpty(t, output.Answer, "Answer should not be empty")
            
            // Check expected content
            for _, expected := range tt.expectedContains {
                assert.Contains(t, strings.ToLower(output.Answer), strings.ToLower(expected),
                    "Answer should contain '%s'", expected)
            }
            
            logger.FromContext(ctx).Info("Test case passed",
                "test_case", tt.name,
                "answer_length", len(output.Answer),
                "source", output.Source,
            )
        })
    }
}
```

#### Mock AI Service for Testing

```go
type mockGoogleAI struct {
    responses map[string]string
    latency   time.Duration
}

func (m *mockGoogleAI) Generate(ctx context.Context, req *ai.GenerateRequest) (*ai.GenerateResponse, error) {
    logger.FromContext(ctx).Debug("Mock AI generate called",
        "message_count", len(req.Messages),
        "mock_latency_ms", m.latency.Milliseconds(),
    )
    
    // Simulate processing time
    time.Sleep(m.latency)
    
    // Extract prompt text from messages
    var promptText string
    for _, msg := range req.Messages {
        for _, part := range msg.Content {
            if part.IsText() {
                promptText += part.Text()
            }
        }
    }
    
    // Generate mock response based on prompt content
    var responseText string
    switch {
    case strings.Contains(strings.ToLower(promptText), "appetizer"):
        responseText = "I recommend our bruschetta and calamari as excellent appetizer options."
    case strings.Contains(strings.ToLower(promptText), "vegetarian"):
        responseText = "Our vegetarian options include pasta primavera and grilled vegetable stack."
    case strings.Contains(strings.ToLower(promptText), "gluten-free"):
        responseText = "We offer several gluten-free dishes including grilled salmon and quinoa salad."
    default:
        responseText = "I'd be happy to help you with menu recommendations."
    }
    
    logger.FromContext(ctx).Debug("Mock response generated",
        "response_length", len(responseText),
        "prompt_keywords", extractKeywords(promptText),
    )
    
    return &ai.GenerateResponse{
        Text:      responseText,
        LatencyMs: int(m.latency.Milliseconds()),
    }, nil
}
```

### 2. Integration Testing

#### API Endpoint Testing

```go
package integration_test

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "context"
    
    "github.com/firebase/genkit/go/core/logger"
    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
    
    "q-maw/internal/server"
    "q-maw/internal/config"
)

func TestFlowExecutionEndpoints(t *testing.T) {
    // Setup test server
    ctx := context.Background()
    cfg := config.LoadTestConfig()
    
    logger.FromContext(ctx).Info("Setting up integration test server",
        "environment", "test",
    )
    
    srv := server.NewTestServer(cfg)
    router := srv.SetupRoutes()
    
    tests := []struct {
        name           string
        method         string
        endpoint       string
        payload        interface{}
        expectedStatus int
        expectedFields []string
    }{
        {
            name:     "menu_assistant_flow",
            method:   "POST",
            endpoint: "/flow/menu-assistant",
            payload: map[string]interface{}{
                "input": map[string]interface{}{
                    "question": "What are your signature dishes?",
                    "context":  "Fine dining restaurant",
                },
            },
            expectedStatus: 200,
            expectedFields: []string{"result", "execution_time_ms", "flow_name"},
        },
        {
            name:     "vision_menu_reader_flow",
            method:   "POST",
            endpoint: "/flow/vision-menu-reader",
            payload: map[string]interface{}{
                "input": map[string]interface{}{
                    "imageUrl": "https://example.com/menu.jpg",
                    "question": "Extract menu items",
                },
            },
            expectedStatus: 200,
            expectedFields: []string{"result", "execution_time_ms"},
        },
        {
            name:           "invalid_flow_name",
            method:         "POST",
            endpoint:       "/flow/nonexistent-flow",
            payload:        map[string]interface{}{"input": map[string]interface{}{}},
            expectedStatus: 404,
            expectedFields: []string{"error"},
        },
        {
            name:           "invalid_json_payload",
            method:         "POST",
            endpoint:       "/flow/menu-assistant",
            payload:        "invalid json",
            expectedStatus: 400,
            expectedFields: []string{"error"},
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            logger.FromContext(ctx).Info("Starting integration test",
                "test_case", tt.name,
                "endpoint", tt.endpoint,
                "method", tt.method,
            )
            
            // Prepare request
            var reqBody bytes.Buffer
            if tt.payload != nil {
                if str, ok := tt.payload.(string); ok {
                    reqBody.WriteString(str)
                } else {
                    json.NewEncoder(&reqBody).Encode(tt.payload)
                }
            }
            
            // Create request
            req := httptest.NewRequest(tt.method, tt.endpoint, &reqBody)
            req.Header.Set("Content-Type", "application/json")
            
            // Execute request
            w := httptest.NewRecorder()
            router.ServeHTTP(w, req)
            
            // Validate response
            assert.Equal(t, tt.expectedStatus, w.Code,
                "Unexpected status code for %s", tt.name)
            
            var response map[string]interface{}
            err := json.Unmarshal(w.Body.Bytes(), &response)
            require.NoError(t, err, "Response should be valid JSON")
            
            // Check expected fields
            for _, field := range tt.expectedFields {
                assert.Contains(t, response, field,
                    "Response should contain field '%s'", field)
            }
            
            logger.FromContext(ctx).Info("Integration test completed",
                "test_case", tt.name,
                "status_code", w.Code,
                "response_fields", len(response),
            )
        })
    }
}
```

### 3. MCP Tool Testing

#### MCP Tool Unit Tests

```go
func TestMCPTools(t *testing.T) {
    ctx := context.Background()
    
    // Setup MCP server for testing
    cfg := config.LoadTestConfig()
    g := genkit.Init(ctx, genkit.WithPlugins(&mockGoogleAI{}))
    
    // Setup MCP tools
    setupMCPTools(g, nil) // nil database for unit tests
    
    logger.FromContext(ctx).Info("MCP tools test setup completed")
    
    tests := []struct {
        name        string
        toolName    string
        input       interface{}
        expectError bool
        validate    func(t *testing.T, result interface{})
    }{
        {
            name:     "code_review_tool",
            toolName: "code-review",
            input: map[string]interface{}{
                "code":      "function hello() { console.log('hello'); }",
                "language":  "javascript",
                "framework": "node",
                "standards": "clean code",
            },
            expectError: false,
            validate: func(t *testing.T, result interface{}) {
                output, ok := result.(map[string]interface{})
                require.True(t, ok, "Result should be a map")
                
                assert.Contains(t, output, "output", "Should contain output field")
                
                if outputData, exists := output["output"].(map[string]interface{}); exists {
                    assert.Contains(t, outputData, "score", "Should contain score")
                    assert.Contains(t, outputData, "issues", "Should contain issues")
                    assert.Contains(t, outputData, "suggestions", "Should contain suggestions")
                }
            },
        },
        {
            name:     "menu_generate_tool",
            toolName: "menu-generate",
            input: map[string]interface{}{
                "theme":    "Mediterranean",
                "category": "appetizer",
                "dietary":  []string{"vegetarian"},
            },
            expectError: false,
            validate: func(t *testing.T, result interface{}) {
                output, ok := result.(map[string]interface{})
                require.True(t, ok, "Result should be a map")
                
                assert.Contains(t, output, "title", "Should contain title")
                assert.Contains(t, output, "description", "Should contain description")
            },
        },
        {
            name:     "invalid_tool_input",
            toolName: "code-review",
            input: map[string]interface{}{
                "invalid_field": "invalid_value",
            },
            expectError: true,
            validate: func(t *testing.T, result interface{}) {
                // Error case - result should be nil or error structure
            },
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            logger.FromContext(ctx).Info("Starting MCP tool test",
                "test_case", tt.name,
                "tool_name", tt.toolName,
            )
            
            // Look up the tool
            tool := genkit.LookupTool(g, tt.toolName)
            require.NotNil(t, tool, "Tool %s should be registered", tt.toolName)
            
            // Execute tool
            toolCtx := &ai.ToolContext{Context: ctx}
            result, err := tool.Execute(toolCtx, tt.input)
            
            if tt.expectError {
                assert.Error(t, err, "Expected error for test case: %s", tt.name)
                logger.FromContext(ctx).Info("Expected error occurred",
                    "test_case", tt.name,
                    "error", err.Error(),
                )
                return
            }
            
            require.NoError(t, err, "Unexpected error for test case: %s", tt.name)
            require.NotNil(t, result, "Result should not be nil")
            
            // Run custom validation
            if tt.validate != nil {
                tt.validate(t, result)
            }
            
            logger.FromContext(ctx).Info("MCP tool test completed",
                "test_case", tt.name,
                "tool_name", tt.toolName,
                "result_type", reflect.TypeOf(result).String(),
            )
        })
    }
}
```

### 4. Performance Testing

#### Load Testing Framework

```go
package performance_test

import (
    "context"
    "sync"
    "testing"
    "time"
    
    "github.com/firebase/genkit/go/core/logger"
    "github.com/stretchr/testify/assert"
)

func TestFlowPerformance(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping performance test in short mode")
    }
    
    ctx := context.Background()
    
    // Setup performance test environment
    cfg := config.LoadPerformanceTestConfig()
    srv := server.NewTestServer(cfg)
    
    logger.FromContext(ctx).Info("Starting performance test",
        "concurrent_users", 10,
        "requests_per_user", 50,
        "test_duration", "5m",
    )
    
    tests := []struct {
        name           string
        endpoint       string
        payload        interface{}
        concurrency    int
        requestsPerUser int
        maxLatency     time.Duration
        minThroughput  int // requests per second
    }{
        {
            name:     "menu_assistant_load",
            endpoint: "/flow/menu-assistant",
            payload: map[string]interface{}{
                "input": map[string]interface{}{
                    "question": "What are your best dishes?",
                    "context":  "Restaurant",
                },
            },
            concurrency:    10,
            requestsPerUser: 50,
            maxLatency:     5 * time.Second,
            minThroughput:  5, // 5 RPS minimum
        },
        {
            name:     "code_review_load",
            endpoint: "/flow/code-review",
            payload: map[string]interface{}{
                "input": map[string]interface{}{
                    "code":     "function test() { return true; }",
                    "language": "javascript",
                },
            },
            concurrency:    5,
            requestsPerUser: 20,
            maxLatency:     10 * time.Second,
            minThroughput:  2, // 2 RPS minimum
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            logger.FromContext(ctx).Info("Starting load test",
                "test_case", tt.name,
                "concurrency", tt.concurrency,
                "total_requests", tt.concurrency * tt.requestsPerUser,
            )
            
            results := runLoadTest(ctx, srv, tt.endpoint, tt.payload, 
                tt.concurrency, tt.requestsPerUser)
            
            // Analyze results
            assert.True(t, results.AverageLatency <= tt.maxLatency,
                "Average latency should be <= %v, got %v", 
                tt.maxLatency, results.AverageLatency)
            
            assert.True(t, results.Throughput >= float64(tt.minThroughput),
                "Throughput should be >= %d RPS, got %.2f", 
                tt.minThroughput, results.Throughput)
            
            assert.True(t, results.ErrorRate <= 0.05,
                "Error rate should be <= 5%%, got %.2f%%", 
                results.ErrorRate*100)
            
            logger.FromContext(ctx).Info("Load test completed",
                "test_case", tt.name,
                "total_requests", results.TotalRequests,
                "successful_requests", results.SuccessfulRequests,
                "avg_latency_ms", results.AverageLatency.Milliseconds(),
                "throughput_rps", results.Throughput,
                "error_rate_percent", results.ErrorRate*100,
            )
        })
    }
}

type LoadTestResults struct {
    TotalRequests      int
    SuccessfulRequests int
    FailedRequests     int
    AverageLatency     time.Duration
    MinLatency         time.Duration
    MaxLatency         time.Duration
    Throughput         float64 // requests per second
    ErrorRate          float64 // percentage
    Duration           time.Duration
}

func runLoadTest(ctx context.Context, srv *server.TestServer, endpoint string, 
    payload interface{}, concurrency, requestsPerUser int) *LoadTestResults {
    
    var wg sync.WaitGroup
    results := make(chan *RequestResult, concurrency*requestsPerUser)
    
    startTime := time.Now()
    
    // Launch concurrent users
    for i := 0; i < concurrency; i++ {
        wg.Add(1)
        go func(userID int) {
            defer wg.Done()
            
            logger.FromContext(ctx).Debug("Starting user load",
                "user_id", userID,
                "requests", requestsPerUser,
            )
            
            for j := 0; j < requestsPerUser; j++ {
                requestStart := time.Now()
                
                // Make HTTP request
                resp, err := makeTestRequest(srv, endpoint, payload)
                requestDuration := time.Since(requestStart)
                
                results <- &RequestResult{
                    Success:  err == nil && resp.StatusCode == 200,
                    Latency:  requestDuration,
                    Error:    err,
                    UserID:   userID,
                    RequestID: j,
                }
            }
        }(i)
    }
    
    // Wait for all users to complete
    wg.Wait()
    close(results)
    
    totalDuration := time.Since(startTime)
    
    // Aggregate results
    var totalRequests, successfulRequests int
    var totalLatency, minLatency, maxLatency time.Duration
    minLatency = time.Hour // Initialize to large value
    
    for result := range results {
        totalRequests++
        if result.Success {
            successfulRequests++
        }
        
        totalLatency += result.Latency
        if result.Latency < minLatency {
            minLatency = result.Latency
        }
        if result.Latency > maxLatency {
            maxLatency = result.Latency
        }
    }
    
    return &LoadTestResults{
        TotalRequests:      totalRequests,
        SuccessfulRequests: successfulRequests,
        FailedRequests:     totalRequests - successfulRequests,
        AverageLatency:     totalLatency / time.Duration(totalRequests),
        MinLatency:         minLatency,
        MaxLatency:         maxLatency,
        Throughput:         float64(totalRequests) / totalDuration.Seconds(),
        ErrorRate:          float64(totalRequests-successfulRequests) / float64(totalRequests),
        Duration:           totalDuration,
    }
}
```

### 5. Genkit Developer UI Testing Workflows

#### Manual Testing Checklist

**Flow Testing Workflow:**
1. Access Developer UI at `http://localhost:4000`
2. Navigate to "Flows" section
3. Select flow to test (e.g., "menu-assistant")
4. Configure input parameters:
   ```json
   {
     "question": "What are your vegetarian options?",
     "context": "Italian restaurant"
   }
   ```
5. Execute flow and verify:
   - Response contains relevant information
   - Execution time is reasonable (< 30 seconds)
   - No errors in logs
   - Proper logging output in console

**Prompt Testing Workflow:**
1. Navigate to "Prompts" section
2. Select prompt template (e.g., "menu-assistant")
3. Review template structure and variables
4. Test with different input combinations:
   - Valid inputs with all parameters
   - Missing optional parameters
   - Edge case inputs (empty strings, special characters)
5. Verify rendered prompt quality
6. Check variable substitution accuracy

**Tool Testing Workflow:**
1. Navigate to "Tools" section
2. Select MCP tool (e.g., "code-review")
3. Configure tool parameters:
   ```json
   {
     "code": "function calculateTotal(price, tax) { return price + tax; }",
     "language": "javascript",
     "framework": "node",
     "standards": "clean code"
   }
   ```
4. Execute tool and validate:
   - Structured output format
   - Reasonable analysis quality
   - Appropriate timeout handling
   - Error handling for invalid inputs

#### Automated UI Testing

```go
// Selenium-based UI testing for Genkit Developer UI
package ui_test

import (
    "context"
    "testing"
    "time"
    
    "github.com/firebase/genkit/go/core/logger"
    "github.com/tebeka/selenium"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestGenkitDeveloperUI(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping UI test in short mode")
    }
    
    ctx := context.Background()
    
    // Setup Selenium WebDriver
    opts := []selenium.ServiceOption{}
    selenium.SetDebug(false)
    service, err := selenium.NewChromeDriverService("./chromedriver", 9515, opts...)
    require.NoError(t, err, "Failed to start ChromeDriver service")
    defer service.Stop()
    
    caps := selenium.Capabilities{"browserName": "chrome"}
    wd, err := selenium.NewRemote(caps, "http://localhost:9515")
    require.NoError(t, err, "Failed to create WebDriver")
    defer wd.Quit()
    
    logger.FromContext(ctx).Info("Starting UI test",
        "browser", "chrome",
        "genkit_ui_url", "http://localhost:4000",
    )
    
    // Navigate to Genkit Developer UI
    err = wd.Get("http://localhost:4000")
    require.NoError(t, err, "Failed to navigate to Genkit UI")
    
    // Wait for page to load
    time.Sleep(2 * time.Second)
    
    // Test flow execution
    t.Run("flow_execution_ui", func(t *testing.T) {
        // Navigate to flows section
        flowsLink, err := wd.FindElement(selenium.ByLinkText, "Flows")
        require.NoError(t, err, "Flows link should be present")
        flowsLink.Click()
        
        // Select menu-assistant flow
        flowSelect, err := wd.FindElement(selenium.ByID, "flow-select")
        require.NoError(t, err, "Flow select should be present")
        
        flowSelect.SendKeys("menu-assistant")
        
        // Configure input
        inputArea, err := wd.FindElement(selenium.ByID, "flow-input")
        require.NoError(t, err, "Input area should be present")
        
        inputJSON := `{
            "question": "What are your signature dishes?",
            "context": "Fine dining restaurant"
        }`
        inputArea.Clear()
        inputArea.SendKeys(inputJSON)
        
        // Execute flow
        executeBtn, err := wd.FindElement(selenium.ByID, "execute-flow")
        require.NoError(t, err, "Execute button should be present")
        executeBtn.Click()
        
        // Wait for execution to complete (max 30 seconds)
        var output selenium.WebElement
        for i := 0; i < 30; i++ {
            time.Sleep(1 * time.Second)
            output, err = wd.FindElement(selenium.ByID, "flow-output")
            if err == nil {
                text, _ := output.Text()
                if text != "" && text != "Executing..." {
                    break
                }
            }
        }
        
        require.NoError(t, err, "Output should be present after execution")
        
        outputText, err := output.Text()
        require.NoError(t, err, "Should be able to read output text")
        assert.NotEmpty(t, outputText, "Output should not be empty")
        
        logger.FromContext(ctx).Info("Flow UI test completed",
            "flow", "menu-assistant",
            "output_length", len(outputText),
        )
    })
    
    // Test prompt management
    t.Run("prompt_management_ui", func(t *testing.T) {
        // Navigate to prompts section
        promptsLink, err := wd.FindElement(selenium.ByLinkText, "Prompts")
        require.NoError(t, err, "Prompts link should be present")
        promptsLink.Click()
        
        // Select a prompt
        promptSelect, err := wd.FindElement(selenium.ByID, "prompt-select")
        require.NoError(t, err, "Prompt select should be present")
        
        promptSelect.SendKeys("menu-assistant")
        
        // Verify prompt template is displayed
        templateDisplay, err := wd.FindElement(selenium.ByID, "prompt-template")
        require.NoError(t, err, "Template display should be present")
        
        templateText, err := templateDisplay.Text()
        require.NoError(t, err, "Should be able to read template")
        assert.Contains(t, templateText, "{{", "Template should contain variables")
        
        logger.FromContext(ctx).Info("Prompt UI test completed",
            "prompt", "menu-assistant",
            "template_length", len(templateText),
        )
    })
}
```

### 6. Test Data Management

#### Test Data Setup

```go
// Test data management for consistent testing
package testdata

import (
    "context"
    "os"
    "path/filepath"
    
    "github.com/firebase/genkit/go/core/logger"
)

type TestDataManager struct {
    dataDir string
    prompts map[string]string
    inputs  map[string]interface{}
}

func NewTestDataManager(dataDir string) *TestDataManager {
    return &TestDataManager{
        dataDir: dataDir,
        prompts: make(map[string]string),
        inputs:  make(map[string]interface{}),
    }
}

func (tdm *TestDataManager) LoadTestData(ctx context.Context) error {
    logger.FromContext(ctx).Info("Loading test data",
        "data_dir", tdm.dataDir,
    )
    
    // Load test prompts
    promptsDir := filepath.Join(tdm.dataDir, "prompts")
    err := filepath.Walk(promptsDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        
        if filepath.Ext(path) == ".prompt" {
            content, err := os.ReadFile(path)
            if err != nil {
                return err
            }
            
            promptName := filepath.Base(path)
            promptName = promptName[:len(promptName)-7] // Remove .prompt extension
            tdm.prompts[promptName] = string(content)
            
            logger.FromContext(ctx).Debug("Test prompt loaded",
                "prompt_name", promptName,
                "content_length", len(content),
            )
        }
        
        return nil
    })
    
    if err != nil {
        logger.FromContext(ctx).Error("Failed to load test prompts", "error", err)
        return err
    }
    
    // Load test inputs
    tdm.inputs["menu-assistant"] = map[string]interface{}{
        "question": "What are your best appetizers?",
        "context":  "Italian restaurant",
    }
    
    tdm.inputs["code-review"] = map[string]interface{}{
        "code":      "function hello() { console.log('hello world'); }",
        "language":  "javascript",
        "framework": "node",
        "standards": "clean code",
    }
    
    tdm.inputs["vision-menu-reader"] = map[string]interface{}{
        "imageUrl": "https://example.com/test-menu.jpg",
        "question": "Extract all menu items with prices",
    }
    
    logger.FromContext(ctx).Info("Test data loaded successfully",
        "prompts_count", len(tdm.prompts),
        "inputs_count", len(tdm.inputs),
    )
    
    return nil
}

func (tdm *TestDataManager) GetTestInput(name string) interface{} {
    return tdm.inputs[name]
}

func (tdm *TestDataManager) GetTestPrompt(name string) string {
    return tdm.prompts[name]
}
```

This comprehensive Genkit UI testing guide provides detailed methodologies, automated testing frameworks, and best practices for ensuring the quality and reliability of the Q-MAW system through both manual and automated testing approaches.
