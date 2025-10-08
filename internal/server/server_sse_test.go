package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"q-maw/internal/config"
	"q-maw/internal/database"
	"q-maw/internal/streaming"

	"github.com/firebase/genkit/go/genkit"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestServerSSEIntegration(t *testing.T) {
	gin.SetMode(gin.TestMode)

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
		},
	}

	// Create mock Genkit instance
	g := genkit.Init(context.Background())

	t.Run("Server Creation with SSE", func(t *testing.T) {
		db := &database.Database{}
		server := New(cfg, g, db)
		assert.NotNil(t, server)
		assert.NotNil(t, server.sseManager)
		assert.NotNil(t, server.Router)
	})

	t.Run("SSE Endpoint Registration", func(t *testing.T) {
		db := &database.Database{}
		server := New(cfg, g, db)

		// Test that SSE endpoint is registered (without actually calling it)
		routes := server.Router.Routes()
		sseRouteFound := false
		for _, route := range routes {
			if route.Path == "/sse" && route.Method == "GET" {
				sseRouteFound = true
				break
			}
		}
		assert.True(t, sseRouteFound, "SSE endpoint should be registered")
	})

	t.Run("SSE Stats Endpoint", func(t *testing.T) {
		db := &database.Database{}
		server := New(cfg, g, db)

		// Test stats endpoint without creating SSE connections
		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/sse/stats", nil)

		server.Router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "ok", response["status"])
		assert.NotNil(t, response["stats"])

		// Check that stats shows 0 clients initially
		stats := response["stats"].(map[string]interface{})
		assert.Equal(t, float64(0), stats["total_clients"])
	})

	t.Run("API Documentation with SSE", func(t *testing.T) {
		db := &database.Database{}
		server := New(cfg, g, db)

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/api", nil)

		server.Router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "Q-MAW API", response["name"])
		assert.True(t, response["architecture"].(map[string]interface{})["sse_enabled"].(bool))

		// Check SSE endpoints are documented
		endpoints := response["endpoints"].(map[string]interface{})
		assert.Contains(t, endpoints, "sse")
		assert.Contains(t, endpoints, "sse_stats")

		// Check SSE events are documented
		sseEvents := response["sse_events"].(map[string]interface{})
		assert.Contains(t, sseEvents, "menu_update")
		assert.Contains(t, sseEvents, "order_status")
		assert.Contains(t, sseEvents, "generation_progress")
	})

	t.Run("Root Endpoint with SSE", func(t *testing.T) {
		db := &database.Database{}
		server := New(cfg, g, db)

		w := httptest.NewRecorder()
		req := httptest.NewRequest("GET", "/", nil)

		server.Router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)

		var response map[string]interface{}
		err := json.Unmarshal(w.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.Equal(t, "Q-MAW API Server", response["message"])
		assert.Contains(t, response, "sse")
	})

	t.Run("SSE Manager Access", func(t *testing.T) {
		db := &database.Database{}
		server := New(cfg, g, db)

		sseManager := server.GetSSEManager()
		assert.NotNil(t, sseManager)

		// Test that we can broadcast events
		menuUpdate := &streaming.MenuUpdate{
			MenuID:    "test-menu",
			Type:      "add",
			Items:     []streaming.MenuItem{{ID: "item-1", Name: "Test Item", Price: 9.99}},
			Timestamp: time.Now(),
		}

		sseManager.BroadcastMenuUpdate(context.Background(), menuUpdate)
	})

	t.Run("Server Shutdown", func(t *testing.T) {
		db := &database.Database{}
		server := New(cfg, g, db)

		ctx := context.Background()
		server.Shutdown(ctx)

		// Should not panic and complete gracefully
	})
}

func TestSSEEventBroadcasting(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         "localhost",
			Port:         "9005",
			ReadTimeout:  30,
			WriteTimeout: 30,
		},
		Genkit: config.GenkitConfig{
			Environment: "test",
		},
	}

	g := genkit.Init(context.Background())
	db := &database.Database{}
	server := New(cfg, g, db)

	t.Run("SSE Manager Broadcasting Methods", func(t *testing.T) {
		sseManager := server.GetSSEManager()
		assert.NotNil(t, sseManager)

		// Test that broadcasting methods don't panic (without actual connections)
		menuUpdate := &streaming.MenuUpdate{
			MenuID: "menu-123",
			Type:   "update",
			Items: []streaming.MenuItem{
				{
					ID:          "item-1",
					Name:        "Updated Burger",
					Description: "A delicious updated burger",
					Price:       13.99,
					Category:    "main",
					Available:   true,
				},
			},
			Timestamp: time.Now(),
		}
		sseManager.BroadcastMenuUpdate(context.Background(), menuUpdate)

		estimatedTime := 10 * time.Minute
		orderUpdate := &streaming.OrderStatusUpdate{
			OrderID:     "order-456",
			TableNumber: 5,
			Status:      "preparing",
			Items: []streaming.OrderItem{
				{
					ID:       "item-1",
					Name:     "Chicken Burger",
					Quantity: 2,
					Price:    12.99,
				},
			},
			Timestamp:     time.Now(),
			EstimatedTime: &estimatedTime,
			Notes:         "Special preparation",
		}
		sseManager.BroadcastOrderStatus(context.Background(), orderUpdate)

		progress := &streaming.GenerationProgress{
			TaskID:      "gen-task-789",
			Percent:     50,
			CurrentStep: "Generating menu items",
			TotalSteps:  4,
			Status:      "running",
			Timestamp:   time.Now(),
		}
		sseManager.StreamGenerationProgress(context.Background(), progress)

		analytics := &streaming.AnalyticsUpdate{
			Type:      "revenue",
			Value:     1250.50,
			Timestamp: time.Now(),
			Period:    "daily",
			Trend:     "up",
		}
		sseManager.BroadcastAnalytics(context.Background(), analytics)

		expiresAt := time.Now().Add(1 * time.Hour)
		notification := &streaming.NotificationUpdate{
			ID:         "notif-123",
			Type:       "cleaning_request",
			Priority:   "high",
			Title:      "Room 205 Needs Cleaning",
			Message:    "Guest checked out, immediate cleaning required",
			Location:   "Floor 2",
			RoomNumber: "205",
			StaffID:    "staff-456",
			Timestamp:  time.Now(),
			ExpiresAt:  &expiresAt,
		}
		sseManager.BroadcastNotification(context.Background(), notification)

		// All broadcasting methods should complete without errors
	})
}

func TestSSEMultipleClients(t *testing.T) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         "localhost",
			Port:         "9005",
			ReadTimeout:  30,
			WriteTimeout: 30,
		},
		Genkit: config.GenkitConfig{
			Environment: "test",
		},
	}

	g := genkit.Init(context.Background())
	db := &database.Database{}
	server := New(cfg, g, db)

	t.Run("SSE Manager Stats", func(t *testing.T) {
		// Test that SSE manager stats work without actual connections
		stats := server.GetSSEManager().GetStats()
		assert.NotNil(t, stats)
		assert.Equal(t, 0, stats["total_clients"])

		userTypes := stats["user_types"].(map[string]int)
		assert.NotNil(t, userTypes)

		channelCounts := stats["channel_counts"].(map[string]int)
		assert.NotNil(t, channelCounts)
	})
}

// Benchmark tests for server SSE integration
func BenchmarkServerSSE(b *testing.B) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		Server: config.ServerConfig{
			Host:         "localhost",
			Port:         "9005",
			ReadTimeout:  30,
			WriteTimeout: 30,
		},
		Genkit: config.GenkitConfig{
			Environment: "test",
		},
	}

	g := genkit.Init(context.Background())
	db := &database.Database{}
	server := New(cfg, g, db)
	defer server.Shutdown(context.Background())

	b.Run("SSEStatsEndpoint", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/sse/stats", nil)
			server.Router.ServeHTTP(w, req)
		}
	})

	b.Run("APIEndpoint", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			w := httptest.NewRecorder()
			req := httptest.NewRequest("GET", "/api", nil)
			server.Router.ServeHTTP(w, req)
		}
	})

	b.Run("EventBroadcasting", func(b *testing.B) {
		menuUpdate := &streaming.MenuUpdate{
			MenuID:    "benchmark-menu",
			Type:      "update",
			Items:     []streaming.MenuItem{{ID: "item-1", Name: "Benchmark Item", Price: 10.99}},
			Timestamp: time.Now(),
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			server.GetSSEManager().BroadcastMenuUpdate(context.Background(), menuUpdate)
		}
	})
}
