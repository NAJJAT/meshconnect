//go:build legacy

package main

import (
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type notificationItem struct {
	ID        int64  `json:"id"`
	Type      string `json:"type"`
	Title     string `json:"title"`
	Message   string `json:"message"`
	DeviceID  string `json:"device_id,omitempty"`
	Timestamp string `json:"timestamp"`
}

type notificationHub struct {
	items   []notificationItem
	clients map[*websocket.Conn]bool
	mu      sync.Mutex
}

var notifications = &notificationHub{
	items:   []notificationItem{},
	clients: map[*websocket.Conn]bool{},
}

var notificationUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (a *app) addNotification(notifType, title, message, deviceID string) {
	item := notificationItem{
		ID:        time.Now().UnixNano(),
		Type:      notifType,
		Title:     title,
		Message:   message,
		DeviceID:  deviceID,
		Timestamp: time.Now().Format(time.RFC3339),
	}

	notifications.mu.Lock()
	notifications.items = append([]notificationItem{item}, notifications.items...)
	if len(notifications.items) > 50 {
		notifications.items = notifications.items[:50]
	}
	payload, _ := json.Marshal(item)
	for conn := range notifications.clients {
		if err := conn.WriteMessage(websocket.TextMessage, payload); err != nil {
			delete(notifications.clients, conn)
			_ = conn.Close()
		}
	}
	notifications.mu.Unlock()
}

func (a *app) getNotifications(w http.ResponseWriter, _ *http.Request) {
	notifications.mu.Lock()
	defer notifications.mu.Unlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"notifications": notifications.items,
		"total":         len(notifications.items),
	})
}

func handleNotificationsWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := notificationUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	notifications.mu.Lock()
	notifications.clients[conn] = true
	notifications.mu.Unlock()

	for {
		if _, _, err := conn.ReadMessage(); err != nil {
			break
		}
	}

	notifications.mu.Lock()
	delete(notifications.clients, conn)
	notifications.mu.Unlock()
}
