# MeshConnect Azure Links

## VM Information

```text
Azure VM Name:  srvos-2526s2-ammarnajjar-b513e
Public IP:      20.86.120.120
DNS Name:       srvos-2526s2-ammarnajjar-b513e.westeurope.cloudapp.azure.com
Private IP:     10.10.1.4
Location:       West Europe
```

## Dashboard

```text
https://20.86.120.120:8443
https://srvos-2526s2-ammarnajjar-b513e.westeurope.cloudapp.azure.com:8443
```

Default local-development login:

```text
username: admin
password: change-me
```

## App Download Links

```text
Install page:
https://20.86.120.120:8443/install

Direct app page:
https://20.86.120.120:8443/app

QR page:
https://20.86.120.120:8443/qr

Android APK:
https://20.86.120.120:8443/meshconnect-client.apk

iOS page:
https://20.86.120.120:8443/ios
```

## Client Configuration

Windows client:

```go
const SERVER_URL = "wss://20.86.120.120:443/ws"
```

Android client:

```kotlin
buildConfigField("String", "SERVER_URL", "\"wss://20.86.120.120:443/ws\"")
```

Dashboard API:

```javascript
const API_URL = "https://20.86.120.120:443"
```

## WebSocket

```text
wss://20.86.120.120:443/ws
wss://20.86.120.120:443/ws/remote
wss://20.86.120.120:443/ws/notifications
```

## API Endpoints

```text
POST https://20.86.120.120:443/api/login
GET  https://20.86.120.120:443/api/devices
GET  https://20.86.120.120:443/api/activity
POST https://20.86.120.120:443/api/command
POST https://20.86.120.120:443/api/remote/start
POST https://20.86.120.120:443/api/files/upload
GET  https://20.86.120.120:443/api/files/progress
GET  https://20.86.120.120:443/api/notifications
GET  https://20.86.120.120:443/health
```

## Azure Ports

Open inbound TCP ports in Azure Portal:

```text
443
8443
5000
```

## Quick Start On VM

Run PowerShell as Administrator:

```powershell
Set-ExecutionPolicy Bypass -Scope Process -Force
cd "C:\meshconnect"
.\scripts\MeshConnect-Setup.ps1
```

## Summary

```text
Dashboard: https://20.86.120.120:8443
Login:     admin / change-me
WebSocket: wss://20.86.120.120:443/ws
App:       https://20.86.120.120:8443/app
API:       https://20.86.120.120:443/api
Health:    https://20.86.120.120:443/health
```
