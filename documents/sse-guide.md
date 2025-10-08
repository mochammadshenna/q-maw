# SSE (Server-Sent Events) Guide for Q-MAW

## 🌍 **What is SSE and Real-World Use Cases**

Server-Sent Events (SSE) is a web standard that enables real-time, one-way communication from server to client. In Q-MAW, SSE provides live updates for hotel management operations.

### **Real-World SSE Use Cases for Q-MAW:**

1. **Real-Time Menu Updates** - When kitchen adds/removes dishes, all connected devices update instantly
2. **Order Status Tracking** - Guests and staff see order progress in real-time
3. **Live Analytics Dashboard** - Managers see revenue, orders, guest counts updating live
4. **Staff Notifications** - Instant alerts for urgent requests, maintenance issues
5. **AI Progress Streaming** - Show guests AI generation progress (like menu recommendations)

## 🏗️ **SSE Architecture in Q-MAW**

### **Current Architecture:**
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   PostgreSQL    │    │   Vector DB     │    │   SSE Manager   │
│   (Guest Data)  │    │   (Menu Items)  │    │   (Real-time)   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
         │                       │                       │
         └───────────────────────┼───────────────────────┘
                                 │
                    ┌─────────────────┐
                    │   Q-MAW Server  │
                    │   (Business     │
                    │    Logic)       │
                    └─────────────────┘
```

### **How SSE Works with Your Data:**
1. **API calls** (like `/rag-menu`) query your PostgreSQL + Vector DB
2. **Business logic** processes the data
3. **SSE Manager** broadcasts events to connected clients
4. **Real-time updates** are sent to browsers/mobile apps

**Important:** SSE is NOT directly integrated with PostgreSQL or Vector DB, but works through your business logic layer.

## 🎯 **Available APIs in Q-MAW**

### **REST API Endpoints:**
- `POST /chat` - AI chat
- `POST /code-review` - Code review tool
- `POST /rag-menu` - Menu recommendations with RAG
- `POST /generate` - AI text generation
- `POST /vanilla` - Basic AI flow
- `GET /health` - Health check
- `GET /api` - API documentation

### **SSE Endpoints:**
- `GET /sse` - Real-time event stream
- `GET /sse/stats` - SSE connection statistics

## 🚀 **How to Use SSE - Step by Step**

### **Step 1: Basic SSE Connection**

**JavaScript Client (Browser):**
```javascript
// Connect to SSE endpoint
const eventSource = new EventSource('http://localhost:9005/sse?user_type=guest&channels=menu_updates,order_status');

// Listen for events
eventSource.onmessage = function(event) {
    const data = JSON.parse(event.data);
    console.log('Received event:', data);
};

// Listen for specific event types
eventSource.addEventListener('menu_update', function(event) {
    const menuData = JSON.parse(event.data);
    updateMenuDisplay(menuData);
});

eventSource.addEventListener('order_status', function(event) {
    const orderData = JSON.parse(event.data);
    updateOrderStatus(orderData);
});

// Handle connection errors
eventSource.onerror = function(event) {
    console.error('SSE connection error:', event);
};
```

### **Step 2: Connection Parameters**

**Query Parameters for `/sse`:**
- `user_type`: `guest|staff|manager|admin`
- `channels`: Comma-separated list of channels to subscribe to
  - `menu_updates` - Menu changes
  - `order_status` - Order updates
  - `generation_progress` - AI progress
  - `analytics` - Real-time analytics
  - `notifications` - System notifications

**Example:**
```
GET /sse?user_type=staff&channels=order_status,notifications
```

### **Step 3: SSE Event Types**

Your Q-MAW implementation supports these event types:

```javascript
// Menu updates
{
    "type": "menu_update",
    "data": {
        "menu_id": "menu-123",
        "type": "add|update|remove",
        "items": [
            {
                "id": "item1",
                "name": "Caesar Salad",
                "price": 12.99,
                "available": true
            }
        ],
        "timestamp": "2025-10-06T11:42:29Z"
    }
}

// Order status updates
{
    "type": "order_status",
    "data": {
        "order_id": "order-456",
        "table_number": 5,
        "status": "preparing|ready|delivered",
        "timestamp": "2025-10-06T11:42:29Z"
    }
}

// AI generation progress
{
    "type": "generation_progress",
    "data": {
        "task_id": "task-1",
        "percent": 50,
        "current_step": "processing",
        "total_steps": 100,
        "status": "in_progress|completed|failed",
        "timestamp": "2025-10-06T11:42:29Z"
    }
}

// Analytics updates
{
    "type": "analytics",
    "data": {
        "type": "revenue|orders|guests",
        "value": 1000.0,
        "period": "daily|weekly|monthly",
        "trend": "up|down|stable",
        "timestamp": "2025-10-06T11:42:29Z"
    }
}

// Notifications
{
    "type": "notification",
    "data": {
        "id": "notif-123",
        "type": "alert|info|warning",
        "priority": "low|medium|high",
        "title": "Urgent",
        "message": "Something happened",
        "timestamp": "2025-10-06T11:42:29Z"
    }
}
```

## 🧪 **Testing SSE**

### **Method 1: HTML Test Dashboard**

1. **Open the test page:**
   ```bash
   open test-sse.html
   # OR manually open: file:///Users/msw/Desktop/q-maw/test-sse.html
   ```

2. **Connect to SSE:**
   - Click "Connect to SSE"
   - Select user type and channels
   - Watch real-time events appear

3. **Test APIs:**
   - Use the test buttons in the dashboard
   - See API responses in the event log

### **Method 2: Browser Console**

```javascript
// Connect to SSE for staff monitoring
const eventSource = new EventSource('http://localhost:9005/sse?user_type=staff&channels=order_status,notifications,analytics');

eventSource.onmessage = function(event) {
    console.log('📨 Received SSE Event:', JSON.parse(event.data));
};

eventSource.addEventListener('order_status', function(event) {
    const data = JSON.parse(event.data);
    console.log('🍽️ Order Update:', data);
});

eventSource.addEventListener('analytics', function(event) {
    const data = JSON.parse(event.data);
    console.log('📊 Analytics Update:', data);
});

eventSource.addEventListener('notification', function(event) {
    const data = JSON.parse(event.data);
    console.log('🔔 Notification:', data);
});

eventSource.onerror = function(event) {
    console.error('❌ SSE Error:', event);
};

console.log('✅ Connected to SSE! Now test with API calls...');
```

### **Method 3: Command Line Testing**

**Check SSE Statistics:**
```bash
curl http://localhost:9005/sse/stats
```

**Response:**
```json
{
    "status": "ok",
    "stats": {
        "total_clients": 2,
        "user_types": {
            "guest": 1,
            "staff": 1
        },
        "channel_counts": {
            "menu_updates": 2,
            "order_status": 1
        },
        "uptime_seconds": 0
    }
}
```

**Test API Endpoints:**
```bash
# Test chat API
curl -X POST http://localhost:9005/chat \
  -H "Content-Type: application/json" \
  -d '{"message": "Hello, can you help with menu recommendations?"}'

# Test RAG menu API
curl -X POST http://localhost:9005/rag-menu \
  -H "Content-Type: application/json" \
  -d '{"guest_id": "test-guest", "preferences": {"dietary_restrictions": ["vegetarian"]}}'

# Test health endpoint
curl http://localhost:9005/health
```

## 🌐 **Real-World Integration Examples**

### **1. Hotel Staff Dashboard**
```javascript
// Staff monitoring dashboard
const staffEventSource = new EventSource('/sse?user_type=staff&channels=order_status,notifications,analytics');

staffEventSource.addEventListener('order_status', function(event) {
    const order = JSON.parse(event.data);
    if (order.status === 'ready') {
        showNotification(`Order ${order.order_id} ready for table ${order.table_number}`);
        updateOrderQueue(order);
    }
});

staffEventSource.addEventListener('analytics', function(event) {
    const analytics = JSON.parse(event.data);
    updateDashboardMetrics(analytics);
});
```

### **2. Guest Mobile App**
```javascript
// Guest mobile app for order tracking
const guestEventSource = new EventSource('/sse?user_type=guest&channels=order_status,menu_updates');

guestEventSource.addEventListener('order_status', function(event) {
    const order = JSON.parse(event.data);
    updateOrderProgress(order);
    
    if (order.status === 'delivered') {
        showOrderDeliveredNotification();
    }
});

guestEventSource.addEventListener('menu_update', function(event) {
    const menuUpdate = JSON.parse(event.data);
    refreshMenuDisplay(menuUpdate);
});
```

### **3. Manager Analytics Dashboard**
```javascript
// Real-time revenue and performance metrics
const managerEventSource = new EventSource('/sse?user_type=manager&channels=analytics,notifications');

managerEventSource.addEventListener('analytics', function(event) {
    const analytics = JSON.parse(event.data);
    updateDashboard(analytics);
    
    // Alert on revenue changes
    if (analytics.type === 'revenue' && analytics.trend === 'down') {
        showAlert('Revenue trend is declining');
    }
});
```

## 🔧 **Error Handling and Reconnection**

```javascript
class SSEClient {
    constructor(url) {
        this.url = url;
        this.eventSource = null;
        this.reconnectDelay = 1000;
        this.maxReconnectDelay = 30000;
    }
    
    connect() {
        this.eventSource = new EventSource(this.url);
        
        this.eventSource.onopen = () => {
            console.log('SSE connected');
            this.reconnectDelay = 1000; // Reset delay on successful connection
        };
        
        this.eventSource.onerror = (event) => {
            console.error('SSE error:', event);
            this.reconnect();
        };
        
        return this.eventSource;
    }
    
    reconnect() {
        if (this.eventSource) {
            this.eventSource.close();
        }
        
        setTimeout(() => {
            console.log('Reconnecting to SSE...');
            this.connect();
            this.reconnectDelay = Math.min(this.reconnectDelay * 2, this.maxReconnectDelay);
        }, this.reconnectDelay);
    }
}

// Usage
const sseClient = new SSEClient('/sse?user_type=guest&channels=menu_updates,order_status');
const eventSource = sseClient.connect();
```

## 🎯 **Integration with Q-MAW Flows**

Your Q-MAW flows can trigger SSE events:

```javascript
// When calling a flow that generates menu recommendations
fetch('/rag-menu', {
    method: 'POST',
    headers: {'Content-Type': 'application/json'},
    body: JSON.stringify({
        guest_id: 'guest-123',
        preferences: {dietary_restrictions: ['vegetarian']}
    })
}).then(response => response.json())
.then(data => {
    // The server can broadcast progress updates via SSE
    console.log('Menu generation started, listen for progress updates');
});
```

## 🚀 **Quick Start Guide**

### **1. Start Q-MAW Server**
```bash
make run
```

### **2. Open Test Dashboard**
```bash
open test-sse.html
```

### **3. Connect to SSE**
- Click "Connect to SSE" in the dashboard
- Select user type and channels
- Watch for connection status

### **4. Test APIs**
- Use the test buttons in the dashboard
- Call APIs via curl or Postman
- Watch real-time events in the dashboard

### **5. Monitor Connection**
- Check SSE stats at: `http://localhost:9005/sse/stats`
- Monitor server logs for SSE activity

## 📊 **Browser Compatibility**

SSE is supported in all modern browsers:
- Chrome 6+
- Firefox 6+
- Safari 5+
- Edge 12+

For older browsers, you can use polyfills or fallback to polling.

## 🔒 **Security Considerations**

- SSE connections are subject to CORS policies
- Use HTTPS in production
- Implement proper authentication for sensitive channels
- Validate all event data on the client side
- Monitor for abuse and implement rate limiting

## 🎉 **Summary**

SSE in Q-MAW provides:
- **Real-time communication** between server and web clients
- **Live updates** for hotel management operations
- **Scalable architecture** supporting multiple client types
- **Easy integration** with existing REST APIs
- **Professional user experience** with instant notifications

Your hybrid architecture now supports both:
- **MCP tools** for AI assistants (Claude Desktop, VS Code, Cursor)
- **SSE events** for web applications and mobile apps

This gives you the best of both worlds - powerful AI tool integration and real-time web communication! 🚀
