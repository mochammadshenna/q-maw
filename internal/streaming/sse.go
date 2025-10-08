package streaming

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/firebase/genkit/go/core/logger"
	"github.com/gin-gonic/gin"
)

// SSEManager manages Server-Sent Events connections and broadcasting
type SSEManager struct {
	clients     map[string]*SSEClient
	events      chan *SSEEvent
	newClient   chan *SSEClient
	closeClient chan *SSEClient
	mutex       sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
}

// SSEClient represents a connected SSE client
type SSEClient struct {
	ID        string
	Channel   chan *SSEEvent
	Writer    gin.ResponseWriter
	Context   context.Context
	Cancel    context.CancelFunc
	UserType  string
	Channels  []string
	LastPing  time.Time
	Connected time.Time
}

// SSEEvent represents a server-sent event
type SSEEvent struct {
	ID    string      `json:"id,omitempty"`
	Event string      `json:"event,omitempty"`
	Data  interface{} `json:"data"`
	Retry int         `json:"retry,omitempty"`
}

// Event types for hospitality use cases
type MenuUpdate struct {
	MenuID    string                 `json:"menu_id"`
	Type      string                 `json:"type"` // "add", "update", "remove", "out_of_stock"
	Items     []MenuItem             `json:"items"`
	Timestamp time.Time              `json:"timestamp"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

type MenuItem struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price"`
	Category    string   `json:"category"`
	Available   bool     `json:"available"`
	Allergens   []string `json:"allergens"`
	Dietary     []string `json:"dietary"`
}

type OrderStatusUpdate struct {
	OrderID       string                 `json:"order_id"`
	TableNumber   int                    `json:"table_number"`
	Status        string                 `json:"status"` // "new", "preparing", "ready", "delivered", "cancelled"
	Items         []OrderItem            `json:"items"`
	Timestamp     time.Time              `json:"timestamp"`
	EstimatedTime *time.Duration         `json:"estimated_time,omitempty"`
	Notes         string                 `json:"notes,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type OrderItem struct {
	ID                  string   `json:"id"`
	Name                string   `json:"name"`
	Quantity            int      `json:"quantity"`
	Price               float64  `json:"price"`
	Modifications       []string `json:"modifications,omitempty"`
	SpecialInstructions string   `json:"special_instructions,omitempty"`
}

type GenerationProgress struct {
	TaskID        string                 `json:"task_id"`
	Percent       int                    `json:"percent"`
	CurrentStep   string                 `json:"current_step"`
	TotalSteps    int                    `json:"total_steps"`
	EstimatedTime *time.Duration         `json:"estimated_time,omitempty"`
	Status        string                 `json:"status"` // "running", "completed", "failed"
	Result        interface{}            `json:"result,omitempty"`
	Error         string                 `json:"error,omitempty"`
	Timestamp     time.Time              `json:"timestamp"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

type AnalyticsUpdate struct {
	Type      string                 `json:"type"` // "revenue", "occupancy", "satisfaction", "performance"
	Value     interface{}            `json:"value"`
	Timestamp time.Time              `json:"timestamp"`
	Period    string                 `json:"period"`          // "hourly", "daily", "weekly", "monthly"
	Trend     string                 `json:"trend,omitempty"` // "up", "down", "stable"
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

type NotificationUpdate struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`     // "cleaning_request", "maintenance_request", "guest_request"
	Priority   string                 `json:"priority"` // "low", "medium", "high", "urgent"
	Title      string                 `json:"title"`
	Message    string                 `json:"message"`
	Location   string                 `json:"location,omitempty"`
	RoomNumber string                 `json:"room_number,omitempty"`
	StaffID    string                 `json:"staff_id,omitempty"`
	Timestamp  time.Time              `json:"timestamp"`
	ExpiresAt  *time.Time             `json:"expires_at,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// NewSSEManager creates a new SSE manager instance
func NewSSEManager(ctx context.Context) *SSEManager {
	logger.FromContext(ctx).Info("Initializing SSE manager")

	managerCtx, cancel := context.WithCancel(ctx)

	manager := &SSEManager{
		clients:     make(map[string]*SSEClient),
		events:      make(chan *SSEEvent, 1000),
		newClient:   make(chan *SSEClient),
		closeClient: make(chan *SSEClient),
		ctx:         managerCtx,
		cancel:      cancel,
	}

	// Start the event loop
	go manager.run()

	logger.FromContext(ctx).Info("SSE manager started successfully")
	return manager
}

// HandleSSE handles incoming SSE connection requests
func (sm *SSEManager) HandleSSE(c *gin.Context) {
	ctx := c.Request.Context()

	logger.FromContext(ctx).Info("SSE connection request",
		"remote_addr", c.Request.RemoteAddr,
		"user_agent", c.Request.UserAgent(),
		"user_type", c.Query("user_type"),
		"channels", c.Query("channels"),
	)

	// Set SSE headers
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Headers", "Cache-Control")

	clientCtx, cancel := context.WithCancel(ctx)

	client := &SSEClient{
		ID:        generateClientID(),
		Channel:   make(chan *SSEEvent, 10),
		Writer:    c.Writer,
		Context:   clientCtx,
		Cancel:    cancel,
		UserType:  c.Query("user_type"),
		Channels:  parseChannels(c.Query("channels")),
		LastPing:  time.Now(),
		Connected: time.Now(),
	}

	sm.newClient <- client

	defer func() {
		sm.closeClient <- client
		cancel()
		logger.FromContext(ctx).Info("SSE client disconnected",
			"client_id", client.ID,
			"user_type", client.UserType,
			"duration", time.Since(client.Connected),
		)
	}()

	// Keep connection alive and send events
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case event := <-client.Channel:
			if err := sm.writeEvent(client, event); err != nil {
				logger.FromContext(ctx).Error("Failed to write SSE event",
					"client_id", client.ID,
					"error", err,
				)
				return
			}

		case <-clientCtx.Done():
			logger.FromContext(ctx).Info("SSE client context cancelled",
				"client_id", client.ID,
			)
			return

		case <-ticker.C:
			// Send keep-alive ping
			if err := sm.writeKeepAlive(client); err != nil {
				logger.FromContext(ctx).Error("Failed to send keep-alive",
					"client_id", client.ID,
					"error", err,
				)
				return
			}
			client.LastPing = time.Now()
		}
	}
}

// writeEvent writes an SSE event to the client
func (sm *SSEManager) writeEvent(client *SSEClient, event *SSEEvent) error {
	// Write SSE format
	if event.ID != "" {
		fmt.Fprintf(client.Writer, "id: %s\n", event.ID)
	}
	if event.Event != "" {
		fmt.Fprintf(client.Writer, "event: %s\n", event.Event)
	}
	if event.Retry > 0 {
		fmt.Fprintf(client.Writer, "retry: %d\n", event.Retry)
	}

	data, err := json.Marshal(event.Data)
	if err != nil {
		return fmt.Errorf("failed to marshal event data: %w", err)
	}

	fmt.Fprintf(client.Writer, "data: %s\n\n", data)

	if flusher, ok := client.Writer.(http.Flusher); ok {
		flusher.Flush()
	}

	return nil
}

// writeKeepAlive sends a keep-alive ping to prevent connection timeout
func (sm *SSEManager) writeKeepAlive(client *SSEClient) error {
	fmt.Fprintf(client.Writer, ": keep-alive %s\n\n", time.Now().Format(time.RFC3339))

	if flusher, ok := client.Writer.(http.Flusher); ok {
		flusher.Flush()
	}

	return nil
}

// run is the main event loop for the SSE manager
func (sm *SSEManager) run() {
	logger.FromContext(sm.ctx).Info("SSE manager event loop started")

	for {
		select {
		case client := <-sm.newClient:
			sm.mutex.Lock()
			sm.clients[client.ID] = client
			sm.mutex.Unlock()

			logger.FromContext(sm.ctx).Info("SSE client registered",
				"client_id", client.ID,
				"user_type", client.UserType,
				"channels", client.Channels,
				"total_clients", len(sm.clients),
			)

			// Send welcome message
			welcomeEvent := &SSEEvent{
				ID:    fmt.Sprintf("welcome_%d", time.Now().UnixNano()),
				Event: "connected",
				Data: map[string]interface{}{
					"client_id": client.ID,
					"user_type": client.UserType,
					"channels":  client.Channels,
					"timestamp": time.Now(),
					"message":   "Connected to Q-MAW SSE",
				},
			}
			client.Channel <- welcomeEvent

		case client := <-sm.closeClient:
			sm.mutex.Lock()
			delete(sm.clients, client.ID)
			close(client.Channel)
			sm.mutex.Unlock()

			logger.FromContext(sm.ctx).Info("SSE client unregistered",
				"client_id", client.ID,
				"total_clients", len(sm.clients),
			)

		case event := <-sm.events:
			sm.broadcastEvent(event)

		case <-sm.ctx.Done():
			logger.FromContext(sm.ctx).Info("SSE manager shutting down")
			return
		}
	}
}

// broadcastEvent broadcasts an event to all connected clients
func (sm *SSEManager) broadcastEvent(event *SSEEvent) {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	logger.FromContext(sm.ctx).Debug("Broadcasting SSE event",
		"event_type", event.Event,
		"clients_count", len(sm.clients),
	)

	for _, client := range sm.clients {
		select {
		case client.Channel <- event:
		default:
			// Client channel is full, skip
			logger.FromContext(sm.ctx).Warn("SSE client channel full, skipping",
				"client_id", client.ID,
			)
		}
	}
}

// Public methods for broadcasting specific event types

// BroadcastMenuUpdate broadcasts menu updates to all connected clients
func (sm *SSEManager) BroadcastMenuUpdate(ctx context.Context, menuUpdate *MenuUpdate) {
	event := &SSEEvent{
		ID:    fmt.Sprintf("menu_%d", time.Now().UnixNano()),
		Event: "menu_update",
		Data:  menuUpdate,
	}

	logger.FromContext(ctx).Info("Broadcasting menu update",
		"menu_id", menuUpdate.MenuID,
		"type", menuUpdate.Type,
		"items_count", len(menuUpdate.Items),
	)

	sm.events <- event
}

// BroadcastOrderStatus broadcasts order status updates
func (sm *SSEManager) BroadcastOrderStatus(ctx context.Context, orderUpdate *OrderStatusUpdate) {
	event := &SSEEvent{
		ID:    fmt.Sprintf("order_%d", time.Now().UnixNano()),
		Event: "order_status",
		Data:  orderUpdate,
	}

	logger.FromContext(ctx).Info("Broadcasting order status update",
		"order_id", orderUpdate.OrderID,
		"status", orderUpdate.Status,
		"table_number", orderUpdate.TableNumber,
	)

	sm.events <- event
}

// StreamGenerationProgress broadcasts AI generation progress
func (sm *SSEManager) StreamGenerationProgress(ctx context.Context, progress *GenerationProgress) {
	event := &SSEEvent{
		ID:    fmt.Sprintf("gen_%d", time.Now().UnixNano()),
		Event: "generation_progress",
		Data:  progress,
	}

	logger.FromContext(ctx).Debug("Streaming generation progress",
		"task_id", progress.TaskID,
		"percent", progress.Percent,
		"current_step", progress.CurrentStep,
	)

	sm.events <- event
}

// BroadcastAnalytics broadcasts analytics updates
func (sm *SSEManager) BroadcastAnalytics(ctx context.Context, analytics *AnalyticsUpdate) {
	event := &SSEEvent{
		ID:    fmt.Sprintf("analytics_%d", time.Now().UnixNano()),
		Event: "analytics_update",
		Data:  analytics,
	}

	logger.FromContext(ctx).Info("Broadcasting analytics update",
		"type", analytics.Type,
		"period", analytics.Period,
		"trend", analytics.Trend,
	)

	sm.events <- event
}

// BroadcastNotification broadcasts notifications to specific user types
func (sm *SSEManager) BroadcastNotification(ctx context.Context, notification *NotificationUpdate) {
	event := &SSEEvent{
		ID:    fmt.Sprintf("notification_%d", time.Now().UnixNano()),
		Event: "notification",
		Data:  notification,
	}

	logger.FromContext(ctx).Info("Broadcasting notification",
		"id", notification.ID,
		"type", notification.Type,
		"priority", notification.Priority,
	)

	sm.events <- event
}

// GetStats returns current SSE manager statistics
func (sm *SSEManager) GetStats() map[string]interface{} {
	sm.mutex.RLock()
	defer sm.mutex.RUnlock()

	userTypes := make(map[string]int)
	channelCounts := make(map[string]int)

	for _, client := range sm.clients {
		userTypes[client.UserType]++
		for _, channel := range client.Channels {
			channelCounts[channel]++
		}
	}

	return map[string]interface{}{
		"total_clients":  len(sm.clients),
		"user_types":     userTypes,
		"channel_counts": channelCounts,
		"uptime_seconds": 0, // TODO: Track actual uptime
	}
}

// Shutdown gracefully shuts down the SSE manager
func (sm *SSEManager) Shutdown(ctx context.Context) {
	logger.FromContext(ctx).Info("Shutting down SSE manager")
	sm.cancel()

	// Wait for all clients to disconnect
	sm.mutex.RLock()
	clients := make([]*SSEClient, 0, len(sm.clients))
	for _, client := range sm.clients {
		clients = append(clients, client)
	}
	sm.mutex.RUnlock()

	for _, client := range clients {
		client.Cancel()
	}

	logger.FromContext(ctx).Info("SSE manager shutdown complete")
}

// Helper functions

// generateClientID generates a unique client ID
func generateClientID() string {
	return fmt.Sprintf("client_%d", time.Now().UnixNano())
}

// parseChannels parses comma-separated channel list
func parseChannels(channelsStr string) []string {
	if channelsStr == "" {
		return []string{"general"}
	}

	channels := strings.Split(channelsStr, ",")
	result := make([]string, 0, len(channels))
	for _, ch := range channels {
		if ch = strings.TrimSpace(ch); ch != "" {
			result = append(result, ch)
		}
	}

	if len(result) == 0 {
		return []string{"general"}
	}

	return result
}
