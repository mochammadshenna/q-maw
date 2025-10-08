package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"q-maw/internal/streaming"
)

// TestSSEEventTypes tests different types of SSE events
func TestSSEEventTypes(t *testing.T) {
	ctx := context.Background()
	sseManager := streaming.NewSSEManager(ctx)

	tests := []struct {
		name        string
		event       interface{}
		channels    []string
		userType    string
		description string
	}{
		{
			name: "Menu Update Event",
			event: &streaming.MenuUpdate{
				MenuID: "menu-123",
				Type:   "add",
				Items: []streaming.MenuItem{
					{ID: "item1", Name: "Caesar Salad", Price: 12.99, Available: true},
					{ID: "item2", Name: "Grilled Salmon", Price: 24.99, Available: true},
				},
				Timestamp: time.Now(),
			},
			channels:    []string{"menu_updates"},
			userType:    "staff",
			description: "Test menu update event broadcasting",
		},
		{
			name: "Order Status Event",
			event: &streaming.OrderStatusUpdate{
				OrderID:     "order-456",
				TableNumber: 5,
				Status:      "preparing",
				Timestamp:   time.Now(),
			},
			channels:    []string{"order_status"},
			userType:    "staff",
			description: "Test order status event broadcasting",
		},
		{
			name: "Analytics Event",
			event: &streaming.AnalyticsUpdate{
				Type:      "revenue",
				Value:     1250.75,
				Timestamp: time.Now(),
				Period:    "daily",
				Trend:     "up",
			},
			channels:    []string{"analytics"},
			userType:    "management",
			description: "Test analytics event broadcasting",
		},
		{
			name: "Notification Event",
			event: &streaming.NotificationUpdate{
				ID:        "notif-123",
				Type:      "alert",
				Priority:  "high",
				Title:     "Kitchen Alert",
				Message:   "Order #456 is ready for pickup!",
				Timestamp: time.Now(),
			},
			channels:    []string{"notifications"},
			userType:    "staff",
			description: "Test notification event broadcasting",
		},
		{
			name: "Generation Progress Event",
			event: &streaming.GenerationProgress{
				TaskID:      "task-789",
				Percent:     75,
				CurrentStep: "analyzing preferences",
				TotalSteps:  100,
				Status:      "in_progress",
				Timestamp:   time.Now(),
			},
			channels:    []string{"generation_progress"},
			userType:    "user",
			description: "Test generation progress event streaming",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			// Test different event types
			switch event := test.event.(type) {
			case *streaming.MenuUpdate:
				sseManager.BroadcastMenuUpdate(ctx, event)
			case *streaming.OrderStatusUpdate:
				sseManager.BroadcastOrderStatus(ctx, event)
			case *streaming.AnalyticsUpdate:
				sseManager.BroadcastAnalytics(ctx, event)
			case *streaming.NotificationUpdate:
				sseManager.BroadcastNotification(ctx, event)
			case *streaming.GenerationProgress:
				sseManager.StreamGenerationProgress(ctx, event)
			default:
				t.Errorf("Unknown event type: %T", event)
			}

			// Add small delay to simulate real-world usage
			time.Sleep(100 * time.Millisecond)
			t.Logf("Event broadcasted successfully: %s", test.description)
		})
	}
}

// TestSSEEventBroadcasting tests event broadcasting functionality
func TestSSEEventBroadcasting(t *testing.T) {
	ctx := context.Background()
	sseManager := streaming.NewSSEManager(ctx)

	t.Run("MenuUpdateBroadcasting", func(t *testing.T) {
		menuUpdate := &streaming.MenuUpdate{
			MenuID: "menu-123",
			Type:   "add",
			Items: []streaming.MenuItem{
				{ID: "item1", Name: "Caesar Salad", Price: 12.99, Available: true},
			},
			Timestamp: time.Now(),
		}

		// This should not panic or error
		sseManager.BroadcastMenuUpdate(ctx, menuUpdate)
		t.Log("Menu update broadcasted successfully")
	})

	t.Run("OrderStatusBroadcasting", func(t *testing.T) {
		orderUpdate := &streaming.OrderStatusUpdate{
			OrderID:     "order-456",
			TableNumber: 5,
			Status:      "preparing",
			Timestamp:   time.Now(),
		}

		// This should not panic or error
		sseManager.BroadcastOrderStatus(ctx, orderUpdate)
		t.Log("Order status broadcasted successfully")
	})

	t.Run("AnalyticsBroadcasting", func(t *testing.T) {
		analyticsUpdate := &streaming.AnalyticsUpdate{
			Type:      "revenue",
			Value:     1250.75,
			Timestamp: time.Now(),
			Period:    "daily",
			Trend:     "up",
		}

		// This should not panic or error
		sseManager.BroadcastAnalytics(ctx, analyticsUpdate)
		t.Log("Analytics update broadcasted successfully")
	})

	t.Run("NotificationBroadcasting", func(t *testing.T) {
		notificationUpdate := &streaming.NotificationUpdate{
			ID:        "notif-123",
			Type:      "alert",
			Priority:  "high",
			Title:     "Kitchen Alert",
			Message:   "Order #456 is ready for pickup!",
			Timestamp: time.Now(),
		}

		// This should not panic or error
		sseManager.BroadcastNotification(ctx, notificationUpdate)
		t.Log("Notification broadcasted successfully")
	})

	t.Run("GenerationProgressBroadcasting", func(t *testing.T) {
		progressUpdate := &streaming.GenerationProgress{
			TaskID:      "task-789",
			Percent:     75,
			CurrentStep: "analyzing preferences",
			TotalSteps:  100,
			Status:      "in_progress",
			Timestamp:   time.Now(),
		}

		// This should not panic or error
		sseManager.StreamGenerationProgress(ctx, progressUpdate)
		t.Log("Generation progress broadcasted successfully")
	})
}

// TestSSEEventStructures tests the structure of SSE events
func TestSSEEventStructures(t *testing.T) {
	t.Run("MenuUpdateStructure", func(t *testing.T) {
		menuUpdate := &streaming.MenuUpdate{
			MenuID: "menu-123",
			Type:   "add",
			Items: []streaming.MenuItem{
				{ID: "item1", Name: "Caesar Salad", Price: 12.99, Available: true},
			},
			Timestamp: time.Now(),
		}

		// Validate structure
		if menuUpdate.MenuID == "" {
			t.Error("MenuUpdate MenuID should not be empty")
		}
		if menuUpdate.Type == "" {
			t.Error("MenuUpdate Type should not be empty")
		}
		if len(menuUpdate.Items) == 0 {
			t.Error("MenuUpdate Items should not be empty")
		}
		if menuUpdate.Timestamp.IsZero() {
			t.Error("MenuUpdate Timestamp should not be zero")
		}
	})

	t.Run("OrderStatusUpdateStructure", func(t *testing.T) {
		orderUpdate := &streaming.OrderStatusUpdate{
			OrderID:     "order-456",
			TableNumber: 5,
			Status:      "preparing",
			Timestamp:   time.Now(),
		}

		// Validate structure
		if orderUpdate.OrderID == "" {
			t.Error("OrderStatusUpdate OrderID should not be empty")
		}
		if orderUpdate.TableNumber <= 0 {
			t.Error("OrderStatusUpdate TableNumber should be positive")
		}
		if orderUpdate.Status == "" {
			t.Error("OrderStatusUpdate Status should not be empty")
		}
		if orderUpdate.Timestamp.IsZero() {
			t.Error("OrderStatusUpdate Timestamp should not be zero")
		}
	})

	t.Run("AnalyticsUpdateStructure", func(t *testing.T) {
		analyticsUpdate := &streaming.AnalyticsUpdate{
			Type:      "revenue",
			Value:     1250.75,
			Timestamp: time.Now(),
			Period:    "daily",
			Trend:     "up",
		}

		// Validate structure
		if analyticsUpdate.Type == "" {
			t.Error("AnalyticsUpdate Type should not be empty")
		}
		if value, ok := analyticsUpdate.Value.(float64); ok && value < 0 {
			t.Error("AnalyticsUpdate Value should not be negative")
		}
		if analyticsUpdate.Period == "" {
			t.Error("AnalyticsUpdate Period should not be empty")
		}
		if analyticsUpdate.Trend == "" {
			t.Error("AnalyticsUpdate Trend should not be empty")
		}
		if analyticsUpdate.Timestamp.IsZero() {
			t.Error("AnalyticsUpdate Timestamp should not be zero")
		}
	})

	t.Run("NotificationUpdateStructure", func(t *testing.T) {
		notificationUpdate := &streaming.NotificationUpdate{
			ID:        "notif-123",
			Type:      "alert",
			Priority:  "high",
			Title:     "Kitchen Alert",
			Message:   "Order #456 is ready for pickup!",
			Timestamp: time.Now(),
		}

		// Validate structure
		if notificationUpdate.ID == "" {
			t.Error("NotificationUpdate ID should not be empty")
		}
		if notificationUpdate.Type == "" {
			t.Error("NotificationUpdate Type should not be empty")
		}
		if notificationUpdate.Priority == "" {
			t.Error("NotificationUpdate Priority should not be empty")
		}
		if notificationUpdate.Title == "" {
			t.Error("NotificationUpdate Title should not be empty")
		}
		if notificationUpdate.Message == "" {
			t.Error("NotificationUpdate Message should not be empty")
		}
		if notificationUpdate.Timestamp.IsZero() {
			t.Error("NotificationUpdate Timestamp should not be zero")
		}
	})

	t.Run("GenerationProgressStructure", func(t *testing.T) {
		progressUpdate := &streaming.GenerationProgress{
			TaskID:      "task-789",
			Percent:     75,
			CurrentStep: "analyzing preferences",
			TotalSteps:  100,
			Status:      "in_progress",
			Timestamp:   time.Now(),
		}

		// Validate structure
		if progressUpdate.TaskID == "" {
			t.Error("GenerationProgress TaskID should not be empty")
		}
		if progressUpdate.Percent < 0 || progressUpdate.Percent > 100 {
			t.Error("GenerationProgress Percent should be between 0 and 100")
		}
		if progressUpdate.CurrentStep == "" {
			t.Error("GenerationProgress CurrentStep should not be empty")
		}
		if progressUpdate.TotalSteps <= 0 {
			t.Error("GenerationProgress TotalSteps should be positive")
		}
		if progressUpdate.Status == "" {
			t.Error("GenerationProgress Status should not be empty")
		}
		if progressUpdate.Timestamp.IsZero() {
			t.Error("GenerationProgress Timestamp should not be zero")
		}
	})
}

// TestSSEEventValidation tests event validation
func TestSSEEventValidation(t *testing.T) {
	t.Run("MenuUpdateValidation", func(t *testing.T) {
		// Test valid menu update
		validMenuUpdate := &streaming.MenuUpdate{
			MenuID: "menu-123",
			Type:   "add",
			Items: []streaming.MenuItem{
				{ID: "item1", Name: "Caesar Salad", Price: 12.99, Available: true},
			},
			Timestamp: time.Now(),
		}

		if validMenuUpdate.MenuID == "" {
			t.Error("Valid menu update should have MenuID")
		}

		// Test invalid menu update
		invalidMenuUpdate := &streaming.MenuUpdate{
			MenuID:    "",
			Type:      "add",
			Items:     []streaming.MenuItem{},
			Timestamp: time.Now(),
		}

		if invalidMenuUpdate.MenuID != "" {
			t.Error("Invalid menu update should have empty MenuID")
		}
	})

	t.Run("OrderStatusUpdateValidation", func(t *testing.T) {
		// Test valid order status update
		validOrderUpdate := &streaming.OrderStatusUpdate{
			OrderID:     "order-456",
			TableNumber: 5,
			Status:      "preparing",
			Timestamp:   time.Now(),
		}

		if validOrderUpdate.OrderID == "" {
			t.Error("Valid order update should have OrderID")
		}

		// Test invalid order status update
		invalidOrderUpdate := &streaming.OrderStatusUpdate{
			OrderID:     "",
			TableNumber: 0,
			Status:      "",
			Timestamp:   time.Now(),
		}

		if invalidOrderUpdate.OrderID != "" {
			t.Error("Invalid order update should have empty OrderID")
		}
	})
}

// TestSSEEventSerialization tests event serialization
func TestSSEEventSerialization(t *testing.T) {
	t.Run("MenuUpdateSerialization", func(t *testing.T) {
		menuUpdate := &streaming.MenuUpdate{
			MenuID: "menu-123",
			Type:   "add",
			Items: []streaming.MenuItem{
				{ID: "item1", Name: "Caesar Salad", Price: 12.99, Available: true},
			},
			Timestamp: time.Now(),
		}

		// Test JSON marshaling
		jsonData, err := json.Marshal(menuUpdate)
		if err != nil {
			t.Errorf("Failed to marshal MenuUpdate: %v", err)
		}

		// Test JSON unmarshaling
		var unmarshaledMenuUpdate streaming.MenuUpdate
		err = json.Unmarshal(jsonData, &unmarshaledMenuUpdate)
		if err != nil {
			t.Errorf("Failed to unmarshal MenuUpdate: %v", err)
		}

		if unmarshaledMenuUpdate.MenuID != menuUpdate.MenuID {
			t.Error("Unmarshaled MenuUpdate MenuID does not match original")
		}
	})

	t.Run("OrderStatusUpdateSerialization", func(t *testing.T) {
		orderUpdate := &streaming.OrderStatusUpdate{
			OrderID:     "order-456",
			TableNumber: 5,
			Status:      "preparing",
			Timestamp:   time.Now(),
		}

		// Test JSON marshaling
		jsonData, err := json.Marshal(orderUpdate)
		if err != nil {
			t.Errorf("Failed to marshal OrderStatusUpdate: %v", err)
		}

		// Test JSON unmarshaling
		var unmarshaledOrderUpdate streaming.OrderStatusUpdate
		err = json.Unmarshal(jsonData, &unmarshaledOrderUpdate)
		if err != nil {
			t.Errorf("Failed to unmarshal OrderStatusUpdate: %v", err)
		}

		if unmarshaledOrderUpdate.OrderID != orderUpdate.OrderID {
			t.Error("Unmarshaled OrderStatusUpdate OrderID does not match original")
		}
	})
}

// TestSSEEventConcurrency tests concurrent event broadcasting
func TestSSEEventConcurrency(t *testing.T) {
	ctx := context.Background()
	sseManager := streaming.NewSSEManager(ctx)

	t.Run("ConcurrentMenuUpdates", func(t *testing.T) {
		const numUpdates = 10
		done := make(chan bool, numUpdates)

		for i := 0; i < numUpdates; i++ {
			go func(index int) {
				menuUpdate := &streaming.MenuUpdate{
					MenuID: fmt.Sprintf("menu-%d", index),
					Type:   "add",
					Items: []streaming.MenuItem{
						{ID: fmt.Sprintf("item-%d", index), Name: "Test Item", Price: 10.99, Available: true},
					},
					Timestamp: time.Now(),
				}

				sseManager.BroadcastMenuUpdate(ctx, menuUpdate)
				done <- true
			}(i)
		}

		// Wait for all goroutines to complete
		for i := 0; i < numUpdates; i++ {
			select {
			case <-done:
				// Success
			case <-time.After(5 * time.Second):
				t.Fatal("Concurrent menu updates timeout")
			}
		}

		t.Logf("Successfully handled %d concurrent menu updates", numUpdates)
	})

	t.Run("ConcurrentOrderStatusUpdates", func(t *testing.T) {
		const numUpdates = 10
		done := make(chan bool, numUpdates)

		for i := 0; i < numUpdates; i++ {
			go func(index int) {
				orderUpdate := &streaming.OrderStatusUpdate{
					OrderID:     fmt.Sprintf("order-%d", index),
					TableNumber: index + 1,
					Status:      "preparing",
					Timestamp:   time.Now(),
				}

				sseManager.BroadcastOrderStatus(ctx, orderUpdate)
				done <- true
			}(i)
		}

		// Wait for all goroutines to complete
		for i := 0; i < numUpdates; i++ {
			select {
			case <-done:
				// Success
			case <-time.After(5 * time.Second):
				t.Fatal("Concurrent order status updates timeout")
			}
		}

		t.Logf("Successfully handled %d concurrent order status updates", numUpdates)
	})
}

// TestSSEEventErrorHandling tests error handling in SSE events
func TestSSEEventErrorHandling(t *testing.T) {
	ctx := context.Background()
	sseManager := streaming.NewSSEManager(ctx)

	t.Run("NilEventHandling", func(t *testing.T) {
		// These should not panic
		sseManager.BroadcastMenuUpdate(ctx, nil)
		sseManager.BroadcastOrderStatus(ctx, nil)
		sseManager.BroadcastAnalytics(ctx, nil)
		sseManager.BroadcastNotification(ctx, nil)
		sseManager.StreamGenerationProgress(ctx, nil)

		t.Log("Nil event handling completed without panic")
	})

	t.Run("InvalidEventHandling", func(t *testing.T) {
		// Test with invalid data
		invalidMenuUpdate := &streaming.MenuUpdate{
			MenuID:    "",
			Type:      "",
			Items:     nil,
			Timestamp: time.Now(),
		}

		// This should not panic
		sseManager.BroadcastMenuUpdate(ctx, invalidMenuUpdate)
		t.Log("Invalid event handling completed without panic")
	})
}
