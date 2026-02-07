package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

type EventPayload struct {
	UserID    string `json:"user_id"`
	EventType string `json:"event_type"`
	Timestamp int64  `json:"timestamp"`
}

type AggregatePayload struct {
	UserID        string `json:"user_id"`
	WindowSeconds int64  `json:"window_seconds"`
	EventsCount   int    `json:"events_count"`
	DetectedAt    int64  `json:"detected_at"`
}

type EventStore struct {
	mu            sync.Mutex
	events        map[string][]int64
	windowSeconds int64
	threshold     int
}

func main() {
	port := getEnv("PORT", "8080")
	analyzerURL := getEnv("ANALYZER_URL", "http://analyzer:8000/analyze")

	store := &EventStore{
		events:        make(map[string][]int64),
		windowSeconds: 2,
		threshold:     400,
	}

	eventChannel := make(chan EventPayload, 10000)
	aggregateChannel := make(chan AggregatePayload, 1000)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var workerGroup sync.WaitGroup
	workerGroup.Add(1)
	go startEventWorker(eventChannel, aggregateChannel, store, &workerGroup)

	workerGroup.Add(1)
	go startAggregateSender(aggregateChannel, analyzerURL, &workerGroup)

	mux := http.NewServeMux()
	mux.HandleFunc("/event", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			writer.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var payload EventPayload
		if err := json.NewDecoder(request.Body).Decode(&payload); err != nil {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}

		if payload.UserID == "" {
			writer.WriteHeader(http.StatusBadRequest)
			return
		}

		if payload.Timestamp == 0 {
			payload.Timestamp = time.Now().Unix()
		}

		select {
		case eventChannel <- payload:
			writer.WriteHeader(http.StatusOK)
		default:
			log.Printf("event channel full, dropping user_id=%s", payload.UserID)
			writer.WriteHeader(http.StatusOK)
		}
	})

	server := &http.Server{
		Addr:    ":" + port,
		Handler: mux,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown error: %v", err)
		}

		close(eventChannel)
	}()

	log.Printf("processor started port=%s analyzer=%s", port, analyzerURL)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}

	workerGroup.Wait()
}

func startEventWorker(
	eventChannel <-chan EventPayload,
	aggregateChannel chan<- AggregatePayload,
	store *EventStore,
	workerGroup *sync.WaitGroup,
) {
	defer workerGroup.Done()
	for event := range eventChannel {
		eventCount := store.AddEvent(event)
		if eventCount <= store.threshold {
			continue
		}

		aggregate := AggregatePayload{
			UserID:        event.UserID,
			WindowSeconds: store.windowSeconds,
			EventsCount:   eventCount,
			DetectedAt:    event.Timestamp,
		}

		select {
		case aggregateChannel <- aggregate:
		default:
			log.Printf("aggregate channel full, dropping user_id=%s", aggregate.UserID)
		}
	}

	close(aggregateChannel)
}

func startAggregateSender(
	aggregateChannel <-chan AggregatePayload,
	analyzerURL string,
	workerGroup *sync.WaitGroup,
) {
	defer workerGroup.Done()
	client := &http.Client{Timeout: 3 * time.Second}

	for aggregate := range aggregateChannel {
		if err := sendAggregate(client, analyzerURL, aggregate); err != nil {
			log.Printf("send aggregate error: %v", err)
		}
	}
}

func sendAggregate(client *http.Client, analyzerURL string, aggregate AggregatePayload) error {
	payload, err := json.Marshal(aggregate)
	if err != nil {
		return err
	}

	request, err := http.NewRequest(http.MethodPost, analyzerURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	return nil
}

func (store *EventStore) AddEvent(event EventPayload) int {
	store.mu.Lock()
	defer store.mu.Unlock()

	timestamps := store.events[event.UserID]
	timestamps = append(timestamps, event.Timestamp)

	cutoff := event.Timestamp - store.windowSeconds
	pruned := timestamps[:0]
	for _, timestamp := range timestamps {
		if timestamp >= cutoff {
			pruned = append(pruned, timestamp)
		}
	}

	store.events[event.UserID] = pruned
	return len(pruned)
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}
