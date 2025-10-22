# MQTT Temperature Dashboard Documentation
## Overview

The MQTT Temperature Dashboard is a real-time temperature monitoring application built with Go, MQTT, and Server-Sent Events (SSE). The application demonstrates IoT-style data streaming by publishing simulated temperature readings to an MQTT broker and displaying them in a web browser dashboard.

### Key Features
- Real-time data streaming using Server-Sent Events (SSE)
- MQTT integration with HiveMQ Cloud
- Concurrent architecture handling multiple browser clients
- Simulated temperature sensor publishing data every 5 seconds
- Graceful shutdown handling
- Environment variable configuration
- Modern, responsive UI with live animations

## 🏗️ Architecture

![daigram](./assets/flow-diagram.png)

**Data Flow:**
1. Go server generates simulated temperature data
2. Data is published to HiveMQ Cloud MQTT broker
3. Same Go server subscribes to the MQTT topic
4. Received messages are broadcast to all connected web clients via SSE
5. Browsers display live temperature updates

## How It Works

The application operates in a continuous loop with the following data flow:

1. **Temperature Simulation**: The application generates simulated temperature readings (between 20°C and 30°C)
2. **MQTT Publishing**: These readings are published to an MQTT topic every 5 seconds
3. **MQTT Subscription**: The same application subscribes to the same topic to receive its own published messages
4. **SSE Broadcasting**: Received messages are broadcast to all connected web clients via Server-Sent Events
5. **Browser Display**: Connected browsers display the live temperature updates in real-time

This creates a complete IoT-like system where data flows from the "sensor" (simulated in Go) through the MQTT broker back to the application and then to the dashboard users.

## How It's Made

### Technologies Used
- **Go (Golang)**: Backend server implementation
- **MQTT Protocol**: Message broker communication
- **Server-Sent Events (SSE)**: Real-time data streaming to browsers
- **HTML/CSS/JavaScript**: Frontend dashboard
- **HiveMQ Cloud**: MQTT broker service
- **Paho MQTT Go Client**: MQTT library

### Technical Implementation

The application is structured into 5 main Go files plus an HTML dashboard:
- `main.go`: Application entry point that orchestrates all components
- `config.go`: Configuration loading with environment variable support
- `broker.go`: Client connection management for SSE
- `mqtt.go`: MQTT operations including publish/subscribe
- `handlers.go`: HTTP request handling and SSE endpoint
- `index.html`: Modern dashboard UI

### Concurrency Features
- Each SSE client connection runs in its own goroutine
- Temperature publisher runs in a background goroutine
- Mutex protection for thread-safe access to shared resources
- Channel-based communication between goroutines

## How to Use

### Prerequisites
- Go version 1.19 or higher
- HiveMQ Cloud account (free tier available)
- Internet connection

### Setup Instructions

1. **Download the project directory:**
   ```bash
   cd mqtt-dashboard
   ```

2. **Copy all project files:**
   Ensure you have these files in your project directory:
   - `main.go`
   - `config.go`
   - `broker.go`
   - `mqtt.go`
   - `handlers.go`
   - `index.html`
   - `.env.example`
   - `go.mod`
   - `go.sum`

3. **Initialize Go module (if not already done):**
   ```bash
   go mod init mqtt-dashboard
   ```

4. **Install dependencies:**
   ```bash
   go get github.com/eclipse/paho.mqtt.golang
   ```

### Configuration

The application comes with default configs. Create a `.env` file from the example if you want to use custom configs:

```bash
cp .env.example .env
```

Edit `.env` with your HiveMQ Cloud credentials:

```bash
MQTT_BROKER=ssl://your-broker-url.s1.eu.hivemq.cloud:8883
MQTT_USERNAME=your_username
MQTT_PASSWORD=your_password
MQTT_TOPIC=rmbtech/interview/rug/yourname/temperature
SERVER_PORT=:3000
```

### Running the Application

**Development Mode:**
```bash
go run .
```

**Compiled code**
```bash
go build -o mqtt-dashboard
./mqtt-dashboard
```

### Accessing the Dashboard

1. Open your web browser
2. Navigate to: `http://localhost:3000`
3. You should see temperature updates every 5 seconds

### Testing Multiple Clients

Open multiple browser tabs or windows to `http://localhost:3000`. All clients will receive the same real-time temperature data simultaneously.

### Stopping the Server

Press `Ctrl+C` in the terminal. The server will gracefully shut down, closing all connections cleanly.

## Components Breakdown

### 1. Configuration Management (`config.go`)
- Loads settings from environment variables
- Provides sensible defaults
- Centralizes all configurable values
- Handles fallback behavior when environment variables are not set

### 2. SSE Broker (`broker.go`)
- Manages active Server-Sent Event clients
- Maintains a map of client channels for broadcasting
- Uses mutex to prevent race conditions during concurrent access
- Handles adding/removing clients and broadcasting messages

### 3. MQTT Operations (`mqtt.go`)
- `ConnectMQTT`: Establishes secure TLS connection to HiveMQ
- `SubscribeToTopic`: Listens for incoming messages and forwards them to the SSE broker
- `PublishTemp`: Generates and publishes simulated temperature data every 5 seconds
- Handles connection lifecycle and error management

### 4. HTTP Handlers (`handlers.go`)
- `HandleHome`: Serves the HTML dashboard (index.html)
- `HandleSSE`: Manages Server-Sent Events connections
- `LaunchServer`: Starts HTTP server with graceful shutdown support
- Includes signal handling for clean shutdown

### 5. Main Application (`main.go`)
- Orchestrates all components at startup
- Initializes services in correct order
- Manages application lifecycle
- Sets up HTTP routes and starts the server

### 6. Dashboard UI (`index.html`)
- Modern, responsive design with gradient backgrounds
- Real-time temperature display with animation
- Connection status indicator
- Message log with timestamps
- Server-Sent Events client implementation

## Troubleshooting

### Connection Refused Error
- Verify HiveMQ credentials in `.env` or `config.go`
- Check internet connection
- Ensure HiveMQ cluster is active in your console
- Verify broker URL format: `ssl://xxx.s1.eu.hivemq.cloud:8883`

### Port Already in Use
- Change `SERVER_PORT` in `.env` to a different port (e.g., `:8080`)
- Check the process using port 3000:
```bash
  sudo lsof -i :3000
  sudo kill -9 <PID>
```

## Resources Used

- [A tour of Go](https://go.dev/tour/concurrency/1)
- [MQTT Protocol](https://mqtt.org/): 
- [By HiveMQ youtube channel](https://www.youtube.com/playlist?list=PLRkdoPznE1EMXLW6XoYLGd4uUaB6wB0wd)

**LLM usage**:
**Claude AI**: Used for:
   - Learning Go programming language fundamentals
   - Understanding MQTT protocol implementation
   - Comparing direct MQTT-to-client connections with SSE and WebSockets
**Qwen CLI**: Used to draft and refine project documentation