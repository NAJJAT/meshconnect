package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	db       *gorm.DB
	upgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

type Device struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	UUID         string    `json:"uuid" gorm:"uniqueIndex;not null"`
	Name         string    `json:"name"`
	OS           string    `json:"os"`
	Type         string    `json:"type"`
	OSVersion    string    `json:"os_version"`
	Manufacturer string    `json:"manufacturer"`
	LastSeen     time.Time `json:"last_seen"`
	Online       bool      `json:"online" gorm:"default:false"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type User struct {
	ID       uint   `json:"id" gorm:"primaryKey"`
	Username string `json:"username" gorm:"uniqueIndex;not null"`
	Password string `json:"password" gorm:"not null"`
}

func main() {
	var err error
	db, err = gorm.Open(sqlite.Open("meshconnect.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	db.AutoMigrate(&User{}, &Device{})
	ensureAdminUser()

	r := gin.Default()

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	r.POST("/api/login", loginHandler)
	r.GET("/api/devices", authMiddleware(), getDevicesHandler)
	r.POST("/api/command", authMiddleware(), sendCommandHandler)
	r.GET("/health", healthHandler)
	r.GET("/ws", wsHandler)

	port := os.Getenv("MESHCONNECT_SERVER_PORT")
	if port == "" {
		port = "8443"
	}

	log.Println("Server starting on :" + port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func ensureAdminUser() {
	username := os.Getenv("MESHCONNECT_ADMIN_USER")
	if username == "" {
		username = "admin"
	}
	password := os.Getenv("MESHCONNECT_ADMIN_PASSWORD")
	if password == "" {
		password = "change-me"
	}

	var count int64
	db.Model(&User{}).Where("username = ?", username).Count(&count)
	if count == 0 {
		if err := db.Create(&User{Username: username, Password: password}).Error; err != nil {
			log.Printf("Failed to create admin user: %v", err)
		}
	}
}

func wsHandler(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	deviceUUID := uuid.New().String()
	device := Device{
		UUID:     deviceUUID,
		Online:   true,
		LastSeen: time.Now(),
	}
	if err := db.Create(&device).Error; err != nil {
		log.Printf("Failed to create device: %v", err)
		conn.Close()
		return
	}

	welcome := map[string]interface{}{
		"type":      "welcome",
		"device_id": deviceUUID,
		"message":   "Connected to MeshConnect",
	}
	if msg, err := json.Marshal(welcome); err == nil {
		conn.WriteMessage(websocket.TextMessage, msg)
	}

	defer func() {
		db.Model(&Device{}).Where("uuid = ?", deviceUUID).Update("online", false)
		conn.Close()
		log.Printf("Device %s disconnected", deviceUUID)
	}()

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Printf("WebSocket read error: %v", err)
			break
		}

		var wsMsg map[string]interface{}
		if err := json.Unmarshal(msg, &wsMsg); err != nil {
			log.Printf("Failed to parse message: %v", err)
			continue
		}

		if msgType, ok := wsMsg["type"].(string); ok && msgType == "device_info" {
			updates := map[string]interface{}{
				"last_seen": time.Now(),
			}
			if name, ok := wsMsg["device_name"].(string); ok {
				updates["name"] = name
			}
			if os, ok := wsMsg["device_os"].(string); ok {
				updates["os"] = os
			}
			if dtype, ok := wsMsg["device_type"].(string); ok {
				updates["type"] = dtype
			}
			if osVer, ok := wsMsg["os_version"].(string); ok {
				updates["os_version"] = osVer
			}
			if manufacturer, ok := wsMsg["manufacturer"].(string); ok {
				updates["manufacturer"] = manufacturer
			}
			db.Model(&Device{}).Where("uuid = ?", deviceUUID).Updates(updates)
		} else {
			db.Model(&Device{}).Where("uuid = ?", deviceUUID).Update("last_seen", time.Now())
		}
	}
}

func loginHandler(c *gin.Context) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request"})
		return
	}

	var user User
	if err := db.Where("username = ? AND password = ?", req.Username, req.Password).First(&user).Error; err != nil {
		c.JSON(401, gin.H{"error": "Invalid credentials"})
		return
	}

	c.JSON(200, gin.H{"token": "mock-jwt-token"})
}

func getDevicesHandler(c *gin.Context) {
	var devices []Device
	db.Find(&devices)
	c.JSON(200, devices)
}

func sendCommandHandler(c *gin.Context) {
	c.JSON(200, gin.H{"status": "command sent"})
}

func healthHandler(c *gin.Context) {
	c.JSON(200, gin.H{"status": "healthy"})
}

func authMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}
