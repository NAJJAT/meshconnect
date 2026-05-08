# Data Flow

This document describes the intended data flow for an authorized, opt-in device
management deployment. Device actions such as file access, screenshots,
location requests, and command execution must require explicit authorization,
strong audit logging, and clear user or administrator consent.

## System Overview

```mermaid
flowchart TB
    subgraph internet["Internet"]
        android["Android Client"]
        ios["iOS Client"]
        windows["Windows Client"]
        dashboard["Dashboard<br/>React"]
    end

    android -->|"TLS 1.3 encrypted connection"| server
    ios -->|"TLS 1.3 encrypted connection"| server
    windows -->|"TLS 1.3 encrypted connection"| server
    dashboard -->|"TLS 1.3 encrypted connection"| server

    subgraph server["Server<br/>Go - VPS"]
        auth["Auth<br/>JWT Tokens"]
        api["API<br/>REST Endpoints"]
        ws["WebSocket<br/>Hub"]
        db["SQLite<br/>Encrypted at rest"]
    end

    auth --- api
    api --- ws
    api --- db
    ws --- db
```

## Component Communication

```mermaid
flowchart LR
    windows["Windows Client"] <-->|"WebSocket wss://<br/>authorized tasks"| server["Server"]
    android["Android Client"] <-->|"WebSocket wss://<br/>authorized tasks"| server
    ios["iOS Client"] <-->|"WebSocket wss://<br/>authorized tasks"| server
    dashboard["Dashboard<br/>Browser"] <-->|"REST API https://<br/>/api/devices<br/>/api/files/*<br/>/api/command<br/>/api/remote/*"| server
    server <--> sqlite["SQLite Database"]
```

## Database Schema

### `devices`

```sql
CREATE TABLE devices (
    id          TEXT PRIMARY KEY,
    name        TEXT,
    os          TEXT,
    ip          TEXT,
    device_type TEXT,
    status      TEXT DEFAULT 'offline',
    last_seen   DATETIME
);
```

### `files`

```sql
CREATE TABLE files (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    device_id   TEXT,
    file_name   TEXT,
    file_path   TEXT,
    file_size   INTEGER,
    upload_date DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (device_id) REFERENCES devices(id)
);
```

### `activity_log`

```sql
CREATE TABLE activity_log (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    device_id   TEXT,
    action      TEXT,
    details     TEXT,
    timestamp   DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

## Runtime States

### Device States

```text
online      Connected and ready
offline     Not connected
connecting  Connection in progress
unknown     State is not known
```

### Command States

```text
pending   Sent and waiting
executed  Completed successfully
failed    Execution failed
timeout   Request timed out
```

## API Routes

```text
POST   /api/login               Login and return a JWT
GET    /api/devices             List devices
GET    /api/device/:id          Get device details
POST   /api/device/rename       Rename a device
POST   /api/command             Send an authorized command to a device
POST   /api/files/list          Request an authorized file listing
POST   /api/files/download      Request an authorized file download
POST   /api/remote/screenshot   Request an authorized screenshot
GET    /api/device/:id/location Request an authorized device location
GET    /api/activity            Read the activity log
GET    /health                  Health check
WS     /ws                      Persistent WebSocket connection
```

## React Component Tree

```text
App
├── Login
│   ├── Username Input
│   ├── Password Input
│   └── Login Button
├── Sidebar
│   ├── Logo
│   ├── Navigation Links
│   └── Logout Button
└── Routes
    ├── Dashboard
    │   ├── Stats Cards
    │   └── Device Cards
    ├── DeviceFiles
    │   ├── Path Breadcrumb
    │   ├── File Grid
    │   └── Upload Progress
    ├── RemoteDesktop
    │   ├── Screenshot Viewport
    │   ├── Refresh Button
    │   └── Control Buttons
    └── ActivityLog
        └── Log Table
```

## Dependencies

### Server

```text
github.com/gin-gonic/gin          HTTP framework
github.com/gorilla/websocket      WebSocket
github.com/golang-jwt/jwt/v5      JWT
github.com/mattn/go-sqlite3       SQLite driver
github.com/google/uuid            UUID generator
golang.org/x/crypto               Argon2id
golang.org/x/time/rate            Rate limiting
```

### Dashboard

```text
react                             UI framework
react-dom                         DOM renderer
react-router-dom                  Routing
axios                             HTTP client
vite                              Build tool
```

### Windows Client

```text
github.com/gorilla/websocket      WebSocket
github.com/kbinani/screenshot     Screenshot capture for authorized sessions
golang.org/x/sys/windows/registry Windows integration
```
