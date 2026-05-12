package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {
	http.HandleFunc("/events", eventsHandler)

	fmt.Println("Server running on :8080")
	http.ListenAndServe(":8080", nil)
}

func eventsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Delay BEFORE first event
	time.Sleep(5 * time.Second)

	for i := 0; i < 10; i++ {
		fmt.Fprintf(w, "data: Event %d\n\n", i)
		flusher.Flush()

		time.Sleep(2 * time.Second)
	}
}