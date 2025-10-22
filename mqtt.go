package main

import (
	"crypto/tls"
	"fmt"
	"log"
	"math/rand"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// connectMQTT connects to the HiveMQ Cloud MQTT broker using TLS
// and returns an initialized mqtt.Client instance.
func ConnectMQTT(config *Config) mqtt.Client {
	opts := mqtt.NewClientOptions()
	opts.AddBroker(config.MQTTBroker)
	opts.SetUsername(config.MQTTUsername)
	opts.SetPassword(config.MQTTPassword)
	opts.SetClientID("go-mqtt-dashboard" + fmt.Sprint(time.Now().Unix()))

	tlsConfig := &tls.Config{InsecureSkipVerify: false}
	opts.SetTLSConfig(tlsConfig)

	opts.OnConnect = func(c mqtt.Client) {
		log.Println("✓ Connected to HiveMQ")
	}
	opts.OnConnectionLost = func(c mqtt.Client, err error) {
		log.Printf("✗ Connection lost: %v", err)
	}

	client := mqtt.NewClient(opts)
	token := client.Connect()
	token.Wait()

	if token.Error() != nil {
		log.Fatalf("Failed to connect: %v", token.Error())
	}

	return client
}

// subscribeToTopic subscribes the MQTT client to the given topic
// and sets up a message handler that broadcasts messages to all SSE clients.
func SubscribeToTopic(client mqtt.Client, topic string, b *Broker) {
	messageHandler := func(client mqtt.Client, msg mqtt.Message) {
		payload := string(msg.Payload())
		b.Broadcast(payload)
	}

	token := client.Subscribe(topic, 0, messageHandler)
	token.Wait()

	if token.Error() != nil {
		log.Fatalf("Failed to subs: %v", token.Error())
	}

	log.Printf("Subs successfully to topic: %s", topic)
}

// publishTemperature periodically publishes simulated temperature readings
// (between 20°C and 30°C) to the specified MQTT topic every 5 seconds.
func PublishTemp(client mqtt.Client, topic string) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		temp := 20.0 + rand.Float64()*10.0
		message := fmt.Sprintf("Temperature: %.1f°C", temp)

		token := client.Publish(topic, 0, false, message)
		token.Wait()

		if token.Error() != nil {
			log.Fatalf("Failed to pub: %v", token.Error())
		}

		log.Printf("Published successfully to topic: %s", topic)
	}
}
