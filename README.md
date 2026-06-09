# Android Lab

**A local Android Emulator Lab — BrowserStack-like experience on localhost.**

No cloud. No SaaS. No terminal required after setup.

---

## What it does

Open `http://localhost:3000` and you get a full Android testing platform running on your machine:

- Browse and create **device profiles** (Samsung, Pixel, OnePlus, Xiaomi and more — 12 built-in)
- **Launch emulators** from profiles with a single click
- **Install APKs** via drag-and-drop — metadata extracted automatically
- **Interact** with emulators (home, back, volume, tap, swipe, text input)
- **Stream logs** in real-time from logcat
- **Capture screenshots** and **record videos**
- **Monitor health** (CPU, RAM, disk) with live WebSocket updates

---

## Quick Start

### 1. Prerequisites

```bash
bash scripts/check-prerequisites.sh
```

You need:
- **Go 1.24+** — https://go.dev/dl/
- **Node.js 20+** — https://nodejs.org/
- **Android SDK** with:
  - Platform Tools (`adb`)
  - Emulator binary (`emulator`)
  - Command-line Tools (`avdmanager`, `sdkmanager`)
- At least one **system image** installed, e.g.:
  ```bash
  sdkmanager "system-images;android-34;google_apis;x86_64"
  ```

### 2. Install dependencies & dev tools

```bash
make install          # npm + go deps
make install-tools    # air (hot reload), golangci-lint
```

### 3. Create the data directory

```bash
mkdir -p data/{uploads,screenshots,recordings}
```

### 4. Start

```bash
make dev
```

- **API**: http://localhost:8080
- **UI**: http://localhost:3000

---

## Project Structure

```
android-lab/
├── apps/
│   ├── backend/                   Go 1.24 + Gin + GORM + SQLite
│   │   ├── cmd/server/main.go
│   │   ├── configs/               Viper configuration
│   │   ├── internal/
│   │   │   ├── domain/            Entities + Repository interfaces (no I/O)
│   │   │   ├── emulator/          Android SDK service (adb/avd/emulator wrappers)
│   │   │   ├── application/       Use-cases
│   │   │   ├── infrastructure/    SQLite repositories
│   │   │   ├── interfaces/        REST handlers + WebSocket hub
│   │   │   └── container/         Dependency injection
│   │   └── pkg/                   Cross-cutting concerns (errors, logger)
│   │
│   └── frontend/                  Next.js 15 + TypeScript + Tailwind + shadcn/ui
│       └── src/
│           ├── app/               App Router pages
│           ├── components/        UI components (profile, emulator, apk, layout)
│           ├── hooks/             TanStack Query hooks + WS hooks
│           ├── lib/               API client, WebSocket client, utils
│           ├── stores/            Zustand stores
│           └── types/             Shared TypeScript types
│
├── packages/
│   ├── shared-types/              TypeScript types shared across workspace
│   ├── sdk/                       (Phase 6) TypeScript SDK for API
│   └── ui/                        (Phase 6) Shared UI component library
│
├── docs/architecture/             Architecture decisions
├── scripts/                       Check prerequisites
├── docker/                        Docker + compose for CI
└── Makefile
```

---

## API Reference

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/v1/profiles` | List device profiles |
| POST | `/api/v1/profiles` | Create profile |
| GET | `/api/v1/profiles/:id` | Get profile |
| PUT | `/api/v1/profiles/:id` | Update profile |
| DELETE | `/api/v1/profiles/:id` | Delete profile |
| GET | `/api/v1/emulators` | List emulators |
| POST | `/api/v1/emulators` | Create emulator (async) |
| GET | `/api/v1/emulators/:id` | Get emulator |
| POST | `/api/v1/emulators/:id/start` | Start emulator (async) |
| POST | `/api/v1/emulators/:id/stop` | Stop emulator |
| DELETE | `/api/v1/emulators/:id` | Delete emulator + AVD |
| GET | `/api/v1/emulators/:id/metrics` | Get live metrics |
| GET | `/api/v1/emulators/:id/screenshot` | PNG screenshot |
| POST | `/api/v1/emulators/:id/input` | Send input |
| GET | `/api/v1/apks` | List APKs |
| POST | `/api/v1/apks/upload` | Upload APK |
| DELETE | `/api/v1/apks/:id` | Delete APK |
| POST | `/api/v1/apks/:id/install` | Install APK on emulator |
| POST | `/api/v1/apks/:id/uninstall` | Uninstall APK |
| GET | `/api/v1/sessions` | List sessions |
| GET | `/health` | Health check |
| WS | `/ws` | Real-time events |

---

## WebSocket Events

Connect to `ws://localhost:8080/ws`. All events are JSON:

```json
{ "type": "emulator.started", "payload": { "emulator_id": "...", "serial_id": "emulator-5554" } }
```

Events: `emulator.started` · `emulator.stopped` · `emulator.failed` · `emulator.booting` · `emulator.created` · `emulator.metrics` · `apk.installed` · `apk.uninstalled` · `log.received` · `recording.started` · `recording.stopped`

---

## Development

```bash
make test        # Go unit tests
make lint        # Go + TS linters
make fmt         # gofmt + goimports
make db-reset    # Delete SQLite database
make build       # Production binaries
```

---

## Architecture

See [`docs/architecture/ARCHITECTURE.md`](docs/architecture/ARCHITECTURE.md) for:
- Full layer diagram
- Key design decisions (async AVD creation, port allocator, separate emulator package)
- WebSocket event catalogue
- Extension interfaces for Appium / cloud devices / CI-CD

---

## Phase Roadmap

| Phase | Status | Scope |
|-------|--------|-------|
| 1 | ✅ Done | Architecture · DB schema · Device profiles · Emulator foundation · APK upload |
| 2 | Next | Emulator start/stop reliability · Session tracking · Metrics push via WS |
| 3 | Planned | APK install UI · Logcat streaming |
| 4 | Planned | Screenshots · Screen recording · Log export |
| 5 | Planned | Live screen interaction · Command palette · Dashboard |
| 6 | Planned | Appium · CI/CD webhooks · OpenAPI spec |
