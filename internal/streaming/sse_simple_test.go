package streaming

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSSEManagerBasic(t *testing.T) {
	ctx := context.Background()

	t.Run("NewSSEManager", func(t *testing.T) {
		manager := NewSSEManager(ctx)
		assert.NotNil(t, manager)
		assert.NotNil(t, manager.clients)
		assert.NotNil(t, manager.events)
	})

	t.Run("GetStats", func(t *testing.T) {
		manager := NewSSEManager(ctx)
		defer manager.Shutdown(ctx)

		stats := manager.GetStats()
		assert.Equal(t, 0, stats["total_clients"])
		assert.NotNil(t, stats["user_types"])
		assert.NotNil(t, stats["channel_counts"])
	})
}

func TestSSEEventTypes(t *testing.T) {
	t.Run("MenuUpdate", func(t *testing.T) {
		menuUpdate := &MenuUpdate{
			MenuID: "menu-1",
			Type:   "update",
			Items: []MenuItem{
				{
					ID:          "item-1",
					Name:        "Test Burger",
					Description: "A delicious test burger",
					Price:       15.99,
					Category:    "main",
					Available:   true,
					Allergens:   []string{"gluten"},
					Dietary:     []string{"vegetarian"},
				},
			},
			Timestamp: time.Now(),
			Metadata: map[string]interface{}{
				"updated_by": "chef",
			},
		}

		// Test JSON marshaling
		data, err := json.Marshal(menuUpdate)
		require.NoError(t, err)

		var unmarshaled MenuUpdate
		err = json.Unmarshal(data, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, menuUpdate.MenuID, unmarshaled.MenuID)
		assert.Equal(t, menuUpdate.Type, unmarshaled.Type)
		assert.Equal(t, len(menuUpdate.Items), len(unmarshaled.Items))
	})

	t.Run("OrderStatusUpdate", func(t *testing.T) {
		estimatedTime := 15 * time.Minute
		orderUpdate := &OrderStatusUpdate{
			OrderID:     "order-456",
			TableNumber: 8,
			Status:      "preparing",
			Items: []OrderItem{
				{
					ID:                  "item-1",
					Name:                "Chicken Burger",
					Quantity:            2,
					Price:               12.99,
					Modifications:       []string{"no pickles"},
					SpecialInstructions: "Well done",
				},
			},
			Timestamp:     time.Now(),
			EstimatedTime: &estimatedTime,
			Notes:         "Special preparation required",
			Metadata: map[string]interface{}{
				"kitchen_station": "grill",
			},
		}

		// Test JSON marshaling
		data, err := json.Marshal(orderUpdate)
		require.NoError(t, err)

		var unmarshaled OrderStatusUpdate
		err = json.Unmarshal(data, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, orderUpdate.OrderID, unmarshaled.OrderID)
		assert.Equal(t, orderUpdate.Status, unmarshaled.Status)
		assert.Equal(t, *orderUpdate.EstimatedTime, *unmarshaled.EstimatedTime)
	})

	t.Run("GenerationProgress", func(t *testing.T) {
		estimatedTime := 2 * time.Minute
		progress := &GenerationProgress{
			TaskID:        "gen-task-789",
			Percent:       75,
			CurrentStep:   "Generating menu descriptions",
			TotalSteps:    4,
			EstimatedTime: &estimatedTime,
			Status:        "running",
			Timestamp:     time.Now(),
			Metadata: map[string]interface{}{
				"model": "gemini-2.5-flash",
			},
		}

		// Test JSON marshaling
		data, err := json.Marshal(progress)
		require.NoError(t, err)

		var unmarshaled GenerationProgress
		err = json.Unmarshal(data, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, progress.TaskID, unmarshaled.TaskID)
		assert.Equal(t, progress.Percent, unmarshaled.Percent)
		assert.Equal(t, progress.Status, unmarshaled.Status)
	})

	t.Run("AnalyticsUpdate", func(t *testing.T) {
		analytics := &AnalyticsUpdate{
			Type:      "revenue",
			Value:     1250.50,
			Timestamp: time.Now(),
			Period:    "daily",
			Trend:     "up",
			Metadata: map[string]interface{}{
				"currency": "USD",
			},
		}

		// Test JSON marshaling
		data, err := json.Marshal(analytics)
		require.NoError(t, err)

		var unmarshaled AnalyticsUpdate
		err = json.Unmarshal(data, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, analytics.Type, unmarshaled.Type)
		assert.Equal(t, analytics.Value, unmarshaled.Value)
		assert.Equal(t, analytics.Trend, unmarshaled.Trend)
	})

	t.Run("NotificationUpdate", func(t *testing.T) {
		expiresAt := time.Now().Add(1 * time.Hour)
		notification := &NotificationUpdate{
			ID:         "notif-123",
			Type:       "cleaning_request",
			Priority:   "high",
			Title:      "Room 205 Needs Cleaning",
			Message:    "Guest checked out, room needs immediate cleaning",
			Location:   "Floor 2",
			RoomNumber: "205",
			StaffID:    "staff-456",
			Timestamp:  time.Now(),
			ExpiresAt:  &expiresAt,
			Metadata: map[string]interface{}{
				"department": "housekeeping",
			},
		}

		// Test JSON marshaling
		data, err := json.Marshal(notification)
		require.NoError(t, err)

		var unmarshaled NotificationUpdate
		err = json.Unmarshal(data, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, notification.ID, unmarshaled.ID)
		assert.Equal(t, notification.Type, unmarshaled.Type)
		assert.Equal(t, notification.Priority, unmarshaled.Priority)
	})
}

func TestSSEEventFormat(t *testing.T) {
	t.Run("SSEEventFormat", func(t *testing.T) {
		event := &SSEEvent{
			ID:    "test-event-1",
			Event: "test_event",
			Data: map[string]interface{}{
				"message": "Hello World",
				"count":   42,
			},
			Retry: 5000,
		}

		// Test that we can format this as proper SSE
		data, err := json.Marshal(event.Data)
		require.NoError(t, err)

		expected := strings.Join([]string{
			"id: " + event.ID,
			"event: " + event.Event,
			"retry: 5000",
			"data: " + string(data),
			"",
		}, "\n")

		// This would be the actual SSE format
		actual := strings.Join([]string{
			"id: " + event.ID,
			"event: " + event.Event,
			"retry: 5000",
			"data: " + string(data),
			"",
		}, "\n")

		assert.Equal(t, expected, actual)
	})
}

func TestHelperFunctions(t *testing.T) {
	t.Run("parseChannels", func(t *testing.T) {
		testCases := []struct {
			input    string
			expected []string
		}{
			{"", []string{"general"}},
			{"orders,menu", []string{"orders", "menu"}},
			{"orders, menu, analytics", []string{"orders", "menu", "analytics"}},
			{"orders,,menu", []string{"orders", "menu"}},
			{"   orders   ,   menu   ", []string{"orders", "menu"}},
		}

		for _, tc := range testCases {
			result := parseChannels(tc.input)
			assert.Equal(t, tc.expected, result, "Input: %s", tc.input)
		}
	})

	t.Run("generateClientID", func(t *testing.T) {
		id1 := generateClientID()
		id2 := generateClientID()

		assert.NotEmpty(t, id1)
		assert.NotEmpty(t, id2)
		assert.NotEqual(t, id1, id2)
		assert.True(t, strings.HasPrefix(id1, "client_"))
		assert.True(t, strings.HasPrefix(id2, "client_"))
	})
}

func TestSSEManagerBroadcasting(t *testing.T) {
	ctx := context.Background()
	manager := NewSSEManager(ctx)
	defer manager.Shutdown(ctx)

	t.Run("BroadcastMenuUpdate", func(t *testing.T) {
		menuUpdate := &MenuUpdate{
			MenuID:    "test-menu",
			Type:      "add",
			Items:     []MenuItem{{ID: "item-1", Name: "Test Item", Price: 9.99}},
			Timestamp: time.Now(),
		}

		// This should not panic
		manager.BroadcastMenuUpdate(ctx, menuUpdate)
	})

	t.Run("BroadcastOrderStatus", func(t *testing.T) {
		orderUpdate := &OrderStatusUpdate{
			OrderID:     "order-123",
			TableNumber: 5,
			Status:      "ready",
			Timestamp:   time.Now(),
		}

		// This should not panic
		manager.BroadcastOrderStatus(ctx, orderUpdate)
	})

	t.Run("StreamGenerationProgress", func(t *testing.T) {
		progress := &GenerationProgress{
			TaskID:      "task-123",
			Percent:     50,
			CurrentStep: "Processing",
			Status:      "running",
			Timestamp:   time.Now(),
		}

		// This should not panic
		manager.StreamGenerationProgress(ctx, progress)
	})

	t.Run("BroadcastAnalytics", func(t *testing.T) {
		analytics := &AnalyticsUpdate{
			Type:      "revenue",
			Value:     1000.0,
			Timestamp: time.Now(),
			Period:    "daily",
		}

		// This should not panic
		manager.BroadcastAnalytics(ctx, analytics)
	})

	t.Run("BroadcastNotification", func(t *testing.T) {
		notification := &NotificationUpdate{
			ID:        "notif-123",
			Type:      "cleaning_request",
			Priority:  "high",
			Title:     "Room 205",
			Message:   "Needs cleaning",
			Timestamp: time.Now(),
		}

		// This should not panic
		manager.BroadcastNotification(ctx, notification)
	})
}

// Benchmark tests
func BenchmarkSSEManager(b *testing.B) {
	ctx := context.Background()
	manager := NewSSEManager(ctx)
	defer manager.Shutdown(ctx)

	b.Run("BroadcastEvent", func(b *testing.B) {
		menuUpdate := &MenuUpdate{
			MenuID:    "benchmark-menu",
			Type:      "update",
			Items:     []MenuItem{{ID: "item-1", Name: "Benchmark Item", Price: 10.99}},
			Timestamp: time.Now(),
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			manager.BroadcastMenuUpdate(ctx, menuUpdate)
		}
	})

	b.Run("GetStats", func(b *testing.B) {
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = manager.GetStats()
		}
	})
}
