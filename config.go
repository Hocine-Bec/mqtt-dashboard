package main

import (
	"log"
	"os"
)

// Config holds all application configuration values.
// Values can be set via environment variables or use defaults.
type Config struct {
	MQTTBroker   string
	MQTTUsername string
	MQTTPassword string
	MQTTTopic    string
	ServerPort   string
}

// LoadConfig reads configuration from environment variables.
// If a variable is not set, it falls back to a default value.
func LoadConfig() *Config {
	config := &Config{
		MQTTBroker:   getEnv("MQTT_BROKER", "ssl://6ace6ea356904db693cc08e8d7aa3b79.s1.eu.hivemq.cloud:8883"),
		MQTTUsername: getEnv("MQTT_USERNAME", "hocine"),
		MQTTPassword: getEnv("MQTT_PASSWORD", "Testing123"),
		MQTTTopic:    getEnv("MQTT_TOPIC", "rmbtech/interview/rug/hocine/temperature"),
		ServerPort:   getEnv("SERVER_PORT", ":3000"),
	}

	log.Println("Configuration loaded successfully")
	return config
}

// getEnv retrieves an environment variable or returns a default value if not set.
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}