# Development Guide

## Prerequisites

- **macOS** (Apple Silicon / Intel)
- **Go** 1.26+
- **Node.js** 22+ & **npm**
- **Wails 3 CLI** (`v3.0.0`)

## Common Commands

### Regenerate Wails TypeScript Bindings
```bash
wails3 generate bindings -clean=true -ts -i
```

### Frontend Typecheck, Tests & Build
```bash
cd frontend
npm run typecheck
npm test
npm run build
```

### Go Tests & Formatting
```bash
gofmt -w .
go test ./...
```

### Run Desktop Application
```bash
# Development mode (hot reload)
wails3 dev -config ./build/config.yml

# Production build
wails3 task build
```
