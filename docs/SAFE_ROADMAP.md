# MeshConnect Safe Roadmap

MeshConnect will be built as an opt-in device management system for devices
owned or administered by the operator. The project must remain visible,
auditable, and uninstallable by the device user or administrator.

## What We Will Build

### Phase 1: Working MVP

- Go API server with health, login, JWT auth, devices, activity log, and command request records.
- SQLite persistence for devices, files metadata, command requests, and audit logs.
- React dashboard with login, device list, status cards, activity log, and safe request actions.
- Docker Compose for local and VPS deployment.
- HTTPS/TLS configuration documentation.

### Phase 2: Authorized Clients

- Windows client with a visible setup flow.
- Android client with a visible foreground service notification.
- Device enrollment using a pairing code or QR code.
- User-visible controls to connect, disconnect, and remove enrollment.
- Heartbeat and system information reporting.

### Phase 3: File And Device Workflows

- File browser limited to explicitly approved folders.
- File upload/download with size limits and audit logging.
- Screenshot requests only after visible device-side consent.
- Location requests only after Android runtime permission and clear user approval.
- Command-like actions implemented as allowlisted maintenance tasks, not arbitrary shell execution.

### Phase 4: Production Hardening

- Argon2id password hashing.
- JWT refresh and expiry policy.
- Per-device access controls.
- Rate limiting.
- Structured logs.
- Backup and restore scripts.
- Let's Encrypt deployment guide.

## What We Will Not Build

- Hidden installation or silent installation from a link.
- Hiding the app icon to conceal the client from the user.
- Persistence mechanisms intended to evade removal.
- Arbitrary remote shell or CMD execution on a user device.
- Silent screenshots, camera capture, microphone capture, GPS tracking, or file exfiltration.
- Bypassing Android, iOS, Windows, browser, or Play Store security controls.

## Android Installation Reality

Android does not allow a normal web link to silently install and run an APK.
The user must explicitly download, approve installation from the source, install
the APK, grant runtime permissions, and start or approve the service. Modern
Android also requires foreground services to show a persistent notification for
long-running background work.

The safe installation flow is:

```text
Open install link
Download APK
Approve install
Open app
Review permissions
Pair device with dashboard
Start foreground service
```

## Next Implementation Step

The next concrete task is to replace the current in-memory Go server MVP with
SQLite-backed storage:

- `devices`
- `activity_log`
- `commands`
- `files`

After that, the dashboard can show real persistent data and command request
history.
