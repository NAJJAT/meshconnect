//go:build legacy

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type FileTransferRequest struct {
	DeviceID  string `json:"device_id"`
	FilePath  string `json:"file_path"`
	Direction string `json:"direction"`
	FileSize  int64  `json:"file_size,omitempty"`
}

type FileTransferProgress struct {
	DeviceID        string  `json:"device_id"`
	FileName        string  `json:"file_name"`
	Progress        float64 `json:"progress"`
	Speed           int64   `json:"speed"`
	Status          string  `json:"status"`
	TotalSize       int64   `json:"total_size"`
	TransferedSize  int64   `json:"transfered_size"`
	TransferredSize int64   `json:"transferred_size"`
}

type TransferTracker struct {
	transfers map[string]*FileTransferProgress
	mu        sync.RWMutex
}

var transferTracker = &TransferTracker{
	transfers: make(map[string]*FileTransferProgress),
}

func (t *TransferTracker) UpdateProgress(deviceID, fileName string, transferred, total int64) {
	t.mu.Lock()
	defer t.mu.Unlock()

	key := deviceID + "_" + fileName
	if _, exists := t.transfers[key]; !exists {
		t.transfers[key] = &FileTransferProgress{
			DeviceID:  deviceID,
			FileName:  fileName,
			TotalSize: total,
			Status:    "transferring",
		}
	}

	transfer := t.transfers[key]
	transfer.TransferedSize = transferred
	transfer.TransferredSize = transferred
	if total > 0 {
		transfer.Progress = float64(transferred) / float64(total) * 100
	}
	if transferred >= total {
		transfer.Status = "completed"
		transfer.Progress = 100
	}
}

func (t *TransferTracker) GetProgress(deviceID string) []*FileTransferProgress {
	t.mu.RLock()
	defer t.mu.RUnlock()

	var result []*FileTransferProgress
	for _, transfer := range t.transfers {
		if deviceID == "" || transfer.DeviceID == deviceID {
			result = append(result, transfer)
		}
	}
	return result
}

func (a *app) uploadFileToDevice(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(128 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_multipart")
		return
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing_file")
		return
	}
	defer file.Close()

	deviceID := r.FormValue("device_id")
	if deviceID == "" {
		writeError(w, http.StatusBadRequest, "missing_device_id")
		return
	}

	destinationPath := r.FormValue("destination_path")
	if destinationPath == "" {
		destinationPath = "Desktop"
	}

	uploadDir := filepath.Join(env("MESHCONNECT_FILES_PATH", "data/files"), deviceID, "outgoing")
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		writeError(w, http.StatusInternalServerError, "storage_error")
		return
	}

	savePath := filepath.Join(uploadDir, filepath.Base(header.Filename))
	out, err := os.Create(savePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "storage_error")
		return
	}
	defer out.Close()

	written, err := io.Copy(out, file)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "write_error")
		return
	}

	transferTracker.UpdateProgress(deviceID, header.Filename, written, written)
	a.addNotification("file", "File staged", header.Filename+" staged for "+deviceID, deviceID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":           "stored",
		"file_name":        header.Filename,
		"file_size":        written,
		"device_id":        deviceID,
		"destination_path": destinationPath,
	})
}

func (a *app) downloadFileFromDevice(w http.ResponseWriter, r *http.Request) {
	var req FileTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DeviceID == "" || req.FilePath == "" {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	transferTracker.UpdateProgress(req.DeviceID, filepath.Base(req.FilePath), 0, req.FileSize)
	a.addNotification("file", "Download requested", req.FilePath+" requested from "+req.DeviceID, req.DeviceID)

	writeJSON(w, http.StatusAccepted, map[string]string{
		"status":    "requested",
		"file_path": req.FilePath,
		"device_id": req.DeviceID,
	})
}

func (a *app) getTransferProgress(w http.ResponseWriter, r *http.Request) {
	deviceID := r.URL.Query().Get("device_id")
	transfers := transferTracker.GetProgress(deviceID)
	writeJSON(w, http.StatusOK, map[string]any{
		"transfers": transfers,
		"total":     len(transfers),
	})
}

func (a *app) browseDeviceFiles(w http.ResponseWriter, r *http.Request) {
	var req struct {
		DeviceID string `json:"device_id"`
		Path     string `json:"path"`
		Sort     string `json:"sort"`
		Filter   string `json:"filter"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.DeviceID == "" {
		writeError(w, http.StatusBadRequest, "invalid_json")
		return
	}

	files := a.getStoredFiles(req.DeviceID)
	writeJSON(w, http.StatusOK, map[string]any{
		"files":  files,
		"path":   req.Path,
		"source": "cache",
	})
}

func (a *app) getStoredFiles(deviceID string) []map[string]any {
	baseDir := filepath.Join(env("MESHCONNECT_FILES_PATH", "data/files"), deviceID)
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return []map[string]any{}
	}

	files := make([]map[string]any, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		files = append(files, map[string]any{
			"name":     entry.Name(),
			"path":     filepath.Join(baseDir, entry.Name()),
			"size":     info.Size(),
			"is_dir":   entry.IsDir(),
			"mod_time": info.ModTime().Format(time.DateTime),
		})
	}
	return files
}
