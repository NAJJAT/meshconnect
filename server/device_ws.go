//go:build legacy

package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/websocket"
)

var deviceUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func (a *app) handleDeviceWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := deviceUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	deviceID := generateID()
	device := device{
		ID:         deviceID,
		Name:       "Android Device",
		OS:         "android",
		IP:         r.RemoteAddr,
		DeviceType: "android",
		Status:     "online",
		LastSeen:   time.Now().Format(time.RFC3339),
	}

	a.devices = append(a.devices, device)
	a.addNotification("connect", "Device connected", device.Name+" connected", deviceID)

	welcome, _ := json.Marshal(map[string]string{
		"type":      "welcome",
		"device_id": deviceID,
	})
	_ = conn.WriteMessage(websocket.TextMessage, welcome)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var data map[string]any
		if err := json.Unmarshal(msg, &data); err != nil {
			continue
		}

		for i := range a.devices {
			if a.devices[i].ID != deviceID {
				continue
			}
			if name, ok := data["device_name"].(string); ok && name != "" {
				a.devices[i].Name = name
			}
			if osName, ok := data["device_os"].(string); ok && osName != "" {
				a.devices[i].OS = osName
			}
			if deviceType, ok := data["device_type"].(string); ok && deviceType != "" {
				a.devices[i].DeviceType = deviceType
			}
			a.devices[i].LastSeen = time.Now().Format(time.RFC3339)
			a.devices[i].Status = "online"
			break
		}
	}

	for i := range a.devices {
		if a.devices[i].ID == deviceID {
			a.devices[i].Status = "offline"
			a.devices[i].LastSeen = time.Now().Format(time.RFC3339)
			break
		}
	}
	a.addNotification("disconnect", "Device disconnected", device.Name+" disconnected", deviceID)
}
