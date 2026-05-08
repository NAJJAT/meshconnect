//go:build legacy

package main

import (
	"encoding/json"
	"log"
	"sync"

	"github.com/gorilla/websocket"
)

type RTCPeer struct {
	ID       string
	Conn     *websocket.Conn
	DeviceID string
	Role     string
}

type RTCSignal struct {
	Type      string `json:"type"`
	From      string `json:"from"`
	To        string `json:"to"`
	SDP       string `json:"sdp,omitempty"`
	Candidate string `json:"candidate,omitempty"`
}

type WebRTCManager struct {
	peers map[string]*RTCPeer
	pairs map[string]string
	mu    sync.RWMutex
}

func NewWebRTCManager() *WebRTCManager {
	return &WebRTCManager{
		peers: make(map[string]*RTCPeer),
		pairs: make(map[string]string),
	}
}

func (w *WebRTCManager) AddPeer(peer *RTCPeer) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.peers[peer.ID] = peer
	log.Printf("WebRTC peer joined: %s (%s)", peer.ID, peer.Role)
}

func (w *WebRTCManager) RemovePeer(peerID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.peers, peerID)
	delete(w.pairs, peerID)
	for viewerID, hostID := range w.pairs {
		if hostID == peerID {
			delete(w.pairs, viewerID)
		}
	}
}

func (w *WebRTCManager) PairViewerWithHost(viewerID, hostID string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.pairs[viewerID] = hostID
	log.Printf("WebRTC pair: viewer %s <-> host %s", viewerID, hostID)
}

func (w *WebRTCManager) FindHostForDevice(deviceID string) string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	for _, peer := range w.peers {
		if peer.DeviceID == deviceID && peer.Role == "host" {
			return peer.ID
		}
	}
	return ""
}

func (w *WebRTCManager) HandleSignal(signal RTCSignal) {
	w.mu.RLock()
	defer w.mu.RUnlock()

	if signal.To != "" {
		if peer, exists := w.peers[signal.To]; exists {
			signalJSON, _ := json.Marshal(signal)
			_ = peer.Conn.WriteMessage(websocket.TextMessage, signalJSON)
		}
		return
	}

	if signal.Type == "offer" {
		for viewerID, hostID := range w.pairs {
			if hostID == signal.From {
				if viewer, exists := w.peers[viewerID]; exists {
					signal.To = viewerID
					signalJSON, _ := json.Marshal(signal)
					_ = viewer.Conn.WriteMessage(websocket.TextMessage, signalJSON)
				}
			}
		}
		return
	}

	if signal.Type == "answer" || signal.Type == "ice-candidate" {
		if hostID, exists := w.pairs[signal.From]; exists {
			if host, ok := w.peers[hostID]; ok {
				signal.To = hostID
				signalJSON, _ := json.Marshal(signal)
				_ = host.Conn.WriteMessage(websocket.TextMessage, signalJSON)
			}
		}
	}
}
