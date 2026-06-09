# Android Lab — Architecture

## Overview

Android Lab is a **local-first** Android emulator management platform. It runs entirely on the user's machine. There is no cloud dependency, no SaaS requirement, and no data leaves the host.

```
Browser (localhost:3000)
    │
    ├── REST  → localhost:8080/api/v1/*
    └── WS    → localhost:8080/ws
                        │
              ┌─────────┴──────────┐
              │   Go API Server    │
              │  (Gin Framework)   │
              └─────────┬──────────┘
                        │
         ┌──────────────┼──────────────┐
         │              │              │
    ┌────┴────┐   ┌─────┴─────┐  ┌───┴────┐
    │ SQLite  │   │ Android   │  │  File  │
    │  GORM   │   │ SDK tools │  │ System │
    └─────────┘   └─────┬─────┘  └────────┘
                        │
           ┌────────────┼────────────┐
           │            │            │
          adb      avdmanager    emulator
       (devices)    (AVD CRUD)  (process)
```

## Layered Architecture (Clean Architecture + DDD)

```
cmd/server/
└── main.go                        Entry point; wires container

internal/
├── domain/                        Pure domain — no I/O
│   ├── profile/                   DeviceProfile entity + Repository interface
│   ├── emulator/                  Emulator entity + Repository interface
│   ├── session/                   Session entity + Repository interface
│   ├── apk/                       APK entity + Repository interface
│   ├── screenshot/                Screenshot entity
│   ├── recording/                 Recording entity
│   └── logentry/                  LogEntry entity
│
├── emulator/                      ← Separate SDK boundary (key design decision)
│   ├── service.go                 Service interface (and future extension interfaces)
│   ├── manager.go                 Concrete implementation + helpers
│   ├── sdk.go                     SDK discovery + AVD CRUD
│   ├── process.go                 Emulator start/stop/wait
│   ├── adb.go                     ADB operations (APK, screen, input, logcat, metrics)
│   └── types.go                   DTO types + key codes
│
├── application/                   Use-cases (orchestrate domain + emulator)
│   ├── profile/service.go         CRUD + validation + seed
│   ├── emulator/service.go        Lifecycle + async provisioning + port allocation
│   ├── session/                   Session tracking
│   └── apk/service.go             Upload + install + metadata extraction
│
├── infrastructure/
│   └── persistence/sqlite/        GORM models + repository implementations
│
├── interfaces/
│   ├── rest/                      Gin HTTP handlers + router
│   │   ├── v1/                    Versioned handlers
│   │   └── router.go              CORS + middleware
│   └── ws/                        WebSocket hub + client + handler
│
└── container/
    └── container.go               Hand-rolled DI; wires all dependencies
```

## Key Design Decisions

### 1. `internal/emulator` as a separate package
All Android SDK calls are confined to `internal/emulator`. Nothing in the application or domain layer ever calls `exec.Command` directly. This makes it trivially replaceable:
- Replace with cloud execution (Genycloud, Firebase Test Lab)
- Replace with physical device support (same interface, different ADB target)
- Replace with Appium for automation (AutomationProvider)

### 2. Async emulator provisioning
Creating an AVD and starting an emulator are slow (seconds to minutes). Both operations return immediately to the HTTP caller with status `202 Accepted`, then complete in a goroutine and push WebSocket events (`emulator.created`, `emulator.started`, `emulator.failed`). The UI reacts to WS events rather than polling.

### 3. Port allocation
Emulator console ports must be even numbers starting at 5554 (Android constraint). The port allocator scans currently running emulators in the DB and picks the next unused even port in `[5554, 5574]`.

### 4. Hand-rolled DI container
`internal/container/container.go` wires everything explicitly. No reflection-based DI framework is used. This makes the startup sequence readable and debuggable.

### 5. Database: SQLite + GORM
SQLite is the right choice for a local developer tool. No daemon, no external service, single file. GORM AutoMigrate handles schema evolution in early phases. Phase 6 will add `golang-migrate` for production-safe migrations.

## WebSocket Event Catalogue

| Event | Direction | Payload |
|-------|-----------|---------|
| `emulator.created` | Server→Client | `{emulator_id}` |
| `emulator.booting` | Server→Client | `{emulator_id}` |
| `emulator.started` | Server→Client | `{emulator_id, serial_id}` |
| `emulator.stopped` | Server→Client | `{emulator_id}` |
| `emulator.failed` | Server→Client | `{emulator_id, error}` |
| `emulator.metrics` | Server→Client | `EmulatorMetrics` |
| `apk.installed` | Server→Client | `{apk_id, emulator_id, package}` |
| `apk.uninstalled` | Server→Client | `{apk_id, emulator_id, package}` |
| `log.received` | Server→Client | `LogEntry` |
| `recording.started` | Server→Client | `{emulator_id, recording_id}` |
| `recording.stopped` | Server→Client | `{emulator_id, recording_id}` |

## Extension Interfaces

Declared in `internal/emulator/service.go`, not yet implemented:

```go
type AutomationProvider interface { ... }  // Phase 6: Appium/UIAutomator
type DeviceProvider     interface { ... }  // Phase 6: cloud/physical devices
type RecordingProvider  interface { ... }  // Phase 5: pluggable recorders
type StreamingProvider  interface { ... }  // Phase 5: MJPEG/WebRTC stream
```

## Phase Roadmap

| Phase | Focus |
|-------|-------|
| 1 (done) | Architecture, DB, device profiles, emulator foundation |
| 2 | Emulator manager completion, session tracking |
| 3 | APK management, aapt metadata, install/uninstall |
| 4 | Logcat streaming, screenshots, screen recording |
| 5 | Dashboard polish, real-time metrics WS push, live screen |
| 6 | Appium, CI/CD webhooks, multi-user, OpenAPI spec |
