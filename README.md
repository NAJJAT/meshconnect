# MeshConnect

MeshConnect is an opt-in device management project with a Go server, React
dashboard, deployment scripts, and client templates.

## Layout

- `server/` Go API, authentication, database, WebSocket coordination.
- `dashboard/` React admin interface.
- `client-windows/` Windows client shell.
- `client-android/` Android client shell.
- `client-ios/` iOS client shell.
- `data/`, `logs/`, `backups/`, and `certs/` runtime storage.
- `scripts/` operational helper scripts.

## Architecture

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

The system is designed around a central Go server running on a VPS. Clients and
the React dashboard connect through TLS, authenticate with JWT tokens, and use
REST endpoints plus WebSocket messaging for authorized, auditable workflows.

More detail is available in [Data Flow](docs/DATA_FLOW.md).

Project boundaries and the next safe build steps are documented in
[Safe Roadmap](docs/SAFE_ROADMAP.md).

## Local Path

Created in this workspace at:

`C:\Users\ooo77\Documents\New project\meshconnect`

For a Linux server, copy or clone this project to `/opt/meshconnect`.

## VPS Setup

```bash
cd /opt/meshconnect
bash scripts/setup-vps.sh
bash scripts/generate-certs.sh
bash scripts/deploy.sh
```

## MVP Run

Dashboard:

```powershell
cd "C:\Users\ooo77\Documents\New project\meshconnect\dashboard"
npm install
npm run dev
```

Server:

```powershell
cd "C:\Users\ooo77\Documents\New project\meshconnect\server"
go run .
```

Default login for local development:

```text
username: admin
password: change-me
```

The current server MVP provides health, login, device listing, activity log, and
safe command-routing placeholders. Device-side execution is not enabled.
