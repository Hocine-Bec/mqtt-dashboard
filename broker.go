package main

import (
	"log"
	"sync"
)

// Broker manages active Server-Sent Event (SSE) clients
// and broadcasts messages to all connected clients.
type Broker struct {
	clients map[chan string]bool
	mu      sync.Mutex
}

// NewBroker creates and returns a new Broker instance.
func NewBroker() *Broker {
	return &Broker{
		clients: make(map[chan string]bool),
	}
}

// AddClient registers a new client channel to receive broadcast messages.
func (b *Broker) AddClient(ch chan string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.clients[ch] = true
	log.Printf("Client connected. Total clients: %d", len(b.clients))
}

// RemoveClient removes a client channel from the Broker and closes it.
func (b *Broker) RemoveClient(ch chan string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	delete(b.clients, ch)
	close(ch)
	log.Printf("Client disconnected. Total clients: %d", len(b.clients))
}

// Broadcast sends the given message to all connected clients.
// If a client channel is full, that client is skipped to prevent blocking.
func (b *Broker) Broadcast(msg string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	log.Printf("Broadcasting to %d clients: %s", len(b.clients), msg)
	for clientCh := range b.clients {
		select {
		case clientCh <- msg:
		default:
			log.Println("Clents channel is full")
		}
	}
}
