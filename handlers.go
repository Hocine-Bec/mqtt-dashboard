package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// handleHome serves the main HTML dashboard (index.html) to the client.
func HandleHome(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

// handleSSE establishes a Server-Sent Events (SSE) connection with the client.
// It streams messages from the Broker to the browser in real time.
func HandleSSE(w http.ResponseWriter, r *http.Request, b *Broker) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	clientCh := make(chan string, 10)
	b.AddClient(clientCh)
	defer b.RemoveClient(clientCh)

	w.(http.Flusher).Flush()

	for {
		select {
		case msg := <-clientCh:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			w.(http.Flusher).Flush()
		case <-r.Context().Done():
			log.Println("Client disconnected")
			return
		}
	}
}

// launchServer starts the HTTP server on the given port.
// It gracefully shuts down the server when an interrupt or SIGTERM signal is received.
func LaunchServer(port string) {
	srv := &http.Server{Addr: port, Handler: nil}
	log.Printf("Http server starting on http://localhost%s", port)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start the server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}
	log.Printf("Server exited cleanly")
}
