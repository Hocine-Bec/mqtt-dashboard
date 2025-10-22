package main

import (
	"net/http"
)

// main initializes the MQTT dashboard server.
// It connects to HiveMQ, subscribes to the topic, starts the publisher,
// and launches the HTTP + SSE server.
func main() {
	config := LoadConfig()
	broker := NewBroker()
	mqttClient := ConnectMQTT(config)
	SubscribeToTopic(mqttClient, config.MQTTTopic, broker)
	go PublishTemp(mqttClient, config.MQTTTopic)

	http.HandleFunc("/", HandleHome)
	http.HandleFunc("/events", func(w http.ResponseWriter, r *http.Request) {
		HandleSSE(w, r, broker)
	})

	port := ":3000"
	LaunchServer(port)
}
