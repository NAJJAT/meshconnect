//go:build legacy

package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

var (
	rtcManager      = NewWebRTCManager()
	remoteSessions  = make(map[string]*RemoteSession)
	remoteSessionsM sync.Mutex
	remoteUpgrader  = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}
)

type RemoteSession struct {
	ID       string
	HostID   string
	ViewerID string
	Active   bool
}

func (a *app) remoteStartHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DeviceID string `json:"device_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DeviceID == "" {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	sessionID := generateID()
	remoteSessionsM.Lock()
	remoteSessions[sessionID] = &RemoteSession{
		ID:     sessionID,
		HostID: req.DeviceID,
		Active: true,
	}
	remoteSessionsM.Unlock()

	writeJSON(w, http.StatusOK, map[string]string{
		"session_id": sessionID,
		"status":     "starting",
	})
}

func handleRemoteWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := remoteUpgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	role := r.URL.Query().Get("role")
	deviceID := r.URL.Query().Get("id")
	peerID := r.URL.Query().Get("peer_id")
	if peerID == "" {
		peerID = generateID()
	}

	peer := &RTCPeer{
		ID:       peerID,
		Conn:     conn,
		DeviceID: deviceID,
		Role:     role,
	}

	rtcManager.AddPeer(peer)
	defer rtcManager.RemovePeer(peerID)

	if role == "viewer" && deviceID != "" {
		if hostID := rtcManager.FindHostForDevice(deviceID); hostID != "" {
			rtcManager.PairViewerWithHost(peerID, hostID)
		}
	}

	confirm, _ := json.Marshal(map[string]string{
		"type":    "connected",
		"peer_id": peerID,
		"role":    role,
	})
	_ = conn.WriteMessage(websocket.TextMessage, confirm)

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			break
		}

		var signal RTCSignal
		if err := json.Unmarshal(message, &signal); err != nil {
			continue
		}

		signal.From = peerID
		rtcManager.HandleSignal(signal)
	}
}

func generateID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}
