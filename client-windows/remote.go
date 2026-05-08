package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/kbinani/screenshot"
)

type ScreenCapture struct {
	displayIndex int
	frameRate    int
	quality      int
	mu           sync.Mutex
	running      bool
	stopChan     chan struct{}
	onFrame      func([]byte)
}

func NewScreenCapture() *ScreenCapture {
	return &ScreenCapture{
		displayIndex: 0,
		frameRate:    15,
		quality:      70,
		stopChan:     make(chan struct{}),
	}
}

func (s *ScreenCapture) StartCapture() {
	if s.running {
		return
	}

	s.running = true
	frameDelay := time.Second / time.Duration(s.frameRate)

	go func() {
		ticker := time.NewTicker(frameDelay)
		defer ticker.Stop()

		for {
			select {
			case <-s.stopChan:
				return
			case <-ticker.C:
				frame := s.captureFrame()
				if frame != nil && s.onFrame != nil {
					s.onFrame(frame)
				}
			}
		}
	}()

	log.Printf("Screen capture started (%d FPS)", s.frameRate)
}

func (s *ScreenCapture) StopCapture() {
	if !s.running {
		return
	}
	close(s.stopChan)
	s.running = false
	log.Println("Screen capture stopped")
}

func (s *ScreenCapture) captureFrame() []byte {
	s.mu.Lock()
	defer s.mu.Unlock()

	n := screenshot.NumActiveDisplays()
	if n == 0 {
		return nil
	}

	bounds := screenshot.GetDisplayBounds(s.displayIndex)
	img, err := screenshot.CaptureRect(bounds)
	if err != nil {
		log.Printf("Screen capture failed: %v", err)
		return nil
	}

	return s.encodeToPNG(img)
}

func (s *ScreenCapture) encodeToPNG(img *image.RGBA) []byte {
	buf := new(bytes.Buffer)
	if err := png.Encode(buf, img); err != nil {
		return nil
	}
	return buf.Bytes()
}

type InputSimulator struct{}

func (i *InputSimulator) MouseMove(x, y float64) {
	log.Printf("mouse_move: %.0f, %.0f", x, y)
}

func (i *InputSimulator) MouseClick(button string) {
	log.Printf("mouse_click: %s", button)
}

func (i *InputSimulator) MouseScroll(delta int) {
	log.Printf("mouse_scroll: %d", delta)
}

func (i *InputSimulator) KeyPress(key string) {
	log.Printf("key_press: %s", key)
}

func (i *InputSimulator) KeyType(text string) {
	log.Printf("key_type: %s", text)
}

type RemoteDesktopManager struct {
	capture    *ScreenCapture
	simulator  *InputSimulator
	sessionID  string
	viewerConn *websocket.Conn
}

func NewRemoteDesktopManager() *RemoteDesktopManager {
	mgr := &RemoteDesktopManager{
		capture:   NewScreenCapture(),
		simulator: &InputSimulator{},
	}

	mgr.capture.onFrame = func(frame []byte) {
		mgr.sendFrame(frame)
	}

	return mgr
}

func (r *RemoteDesktopManager) StartRemoteSession(sessionID string) {
	r.sessionID = sessionID
	go r.connectWebRTC()
	r.capture.StartCapture()
	log.Printf("Remote desktop session started: %s", sessionID)
}

func (r *RemoteDesktopManager) StopRemoteSession() {
	r.capture.StopCapture()
	log.Println("Remote desktop session stopped")
}

func (r *RemoteDesktopManager) connectWebRTC() {
	signalURL := "wss://YOUR_VPS_IP:443/ws/remote?role=host&id=" + r.sessionID

	conn, _, err := websocket.DefaultDialer.Dial(signalURL, nil)
	if err != nil {
		log.Printf("RTC signaling failed: %v", err)
		return
	}
	r.viewerConn = conn

	log.Println("RTC signaling connected")
	go r.handleRTCSignals()
}

func (r *RemoteDesktopManager) handleRTCSignals() {
	for {
		_, message, err := r.viewerConn.ReadMessage()
		if err != nil {
			log.Printf("RTC signal error: %v", err)
			return
		}

		var msg map[string]interface{}
		_ = json.Unmarshal(message, &msg)

		msgType, _ := msg["type"].(string)
		switch msgType {
		case "mouse_move":
			x, _ := msg["x"].(float64)
			y, _ := msg["y"].(float64)
			r.simulator.MouseMove(x, y)
		case "mouse_click":
			button, _ := msg["button"].(string)
			r.simulator.MouseClick(button)
		case "mouse_scroll":
			delta, _ := msg["delta"].(float64)
			r.simulator.MouseScroll(int(delta))
		case "key_press":
			key, _ := msg["key"].(string)
			r.simulator.KeyPress(key)
		case "key_type":
			text, _ := msg["text"].(string)
			r.simulator.KeyType(text)
		}
	}
}

func (r *RemoteDesktopManager) sendFrame(frame []byte) {
	if r.viewerConn == nil {
		return
	}

	encoded := base64.StdEncoding.EncodeToString(frame)
	msg := map[string]interface{}{
		"type":    "frame",
		"data":    encoded,
		"session": r.sessionID,
	}

	msgJSON, _ := json.Marshal(msg)
	_ = r.viewerConn.WriteMessage(websocket.TextMessage, msgJSON)
}
