package main

import (
	"bytes"
	"encoding/json"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"time"
)

type Event struct {
	UserID    string `json:"user_id"`
	EventType string `json:"event_type"`
	Timestamp int64  `json:"timestamp"`
}

func main() {
	targetURL := getEnv("TARGET_URL", "http://processor:8080/event")
	eventsPerSecond := getEnvInt("EVENTS_PER_SECOND", 80)
	if eventsPerSecond <= 0 {
		eventsPerSecond = 10
	}

	randomizer := rand.New(rand.NewSource(time.Now().UnixNano()))
	client := &http.Client{Timeout: 2 * time.Second}
	userIDs := []string{"user_1", "user_2", "user_3", "user_4", "user_5"}
	eventTypes := []string{"action", "click", "view"}

	interval := time.Second / time.Duration(eventsPerSecond)
	if interval <= 0 {
		interval = time.Millisecond
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("generator started target=%s eps=%d", targetURL, eventsPerSecond)

	for range ticker.C {
		sendEvent(client, targetURL, userIDs, eventTypes, randomizer)
		if randomizer.Intn(100) < 5 {
			sendBurst(client, targetURL, userIDs, eventTypes, randomizer)
		}
	}
}

func sendBurst(
	client *http.Client,
	targetURL string,
	userIDs []string,
	eventTypes []string,
	randomizer *rand.Rand,
) {
	burstCount := 50 + randomizer.Intn(100)
	for i := 0; i < burstCount; i++ {
		sendEvent(client, targetURL, userIDs, eventTypes, randomizer)
	}
}

func sendEvent(
	client *http.Client,
	targetURL string,
	userIDs []string,
	eventTypes []string,
	randomizer *rand.Rand,
) {
	event := Event{
		UserID:    userIDs[randomizer.Intn(len(userIDs))],
		EventType: eventTypes[randomizer.Intn(len(eventTypes))],
		Timestamp: time.Now().Unix(),
	}

	payload, err := json.Marshal(event)
	if err != nil {
		log.Printf("marshal event error: %v", err)
		return
	}

	request, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(payload))
	if err != nil {
		log.Printf("build request error: %v", err)
		return
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := client.Do(request)
	if err != nil {
		log.Printf("send event error: %v", err)
		return
	}
	defer response.Body.Close()
}

func getEnv(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
