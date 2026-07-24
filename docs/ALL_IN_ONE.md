# All-in-One Binary Build

## Overview

This project now supports building as a single all-in-one binary that includes both the backend and frontend.

## How It Works

1. **Frontend Build**: The React frontend is built into static files (HTML, CSS, JS)
2. **Embedding**: The static files are embedded into the Go binary using `embed.FS`
3. **Single Binary**: The result is a single executable that serves both API and frontend

## Building

### Prerequisites

- Go 1.21+
- Node.js 18+
- npm or pnpm

### Linux/Mac

```bash
chmod +x build.sh
./build.sh
```

### Windows

```cmd
build.bat
```

### Manual Build

```bash
# 1. Build frontend
cd frontend
npm run build

# 2. Copy dist to backend
cp -r frontend/dist backend/cmd/server/dist

# 3. Build Go binary
cd backend
go build -ldflags="-s -w" -o ../midware-mgmt cmd/server/main.go
```

## Running

### Linux/Mac

```bash
./midware-mgmt
```

### Windows

```cmd
midware-mgmt.exe
```

The application will start on `http://localhost:8080`

Default credentials: `admin` / `admin`

## Configuration

Environment variables:

- `PORT` - Server port (default: 8080)
- `DB_PATH` - SQLite database path (default: ./data/midware-mgmt.db)
- `JWT_SECRET` - JWT signing key
- `JWT_EXPIRE_HOURS` - JWT expiration time in hours (default: 24)

Example:

```bash
export PORT=3000
export DB_PATH=/var/lib/midware-mgmt/data.db
./midware-mgmt
```

## Advantages

1. **Simple Deployment**: Single binary, no separate frontend server needed
2. **No CORS Issues**: Frontend and backend on the same origin
3. **Easy Distribution**: Just copy one file
4. **Smaller Footprint**: No node_modules in production
5. **Fast Startup**: No npm start, no webpack dev server

## File Structure

```
midware-mgmt/
├── backend/
│   └── cmd/server/
│       ├── main.go          # Embeds frontend via //go:embed
│       └── dist/            # Frontend build output (copied during build)
├── frontend/
│   └── dist/                # Built by npm run build
├── build.sh                 # Linux/Mac build script
├── build.bat                # Windows build script
└── midware-mgmt            # Final binary (after build)
```

## Development vs Production

### Development Mode

Run backend and frontend separately:

```bash
# Terminal 1: Backend
cd backend
go run cmd/server/main.go

# Terminal 2: Frontend
cd frontend
npm run dev
```

### Production Mode

Build and run single binary:

```bash
./build.sh
./midware-mgmt
```

## Cross-Compilation

Build for different platforms:

```bash
# Linux AMD64
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o midware-mgmt-linux-amd64 cmd/server/main.go

# Windows AMD64
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o midware-mgmt-windows-amd64.exe cmd/server/main.go

# macOS AMD64
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o midware-mgmt-darwin-amd64 cmd/server/main.go

# macOS ARM64 (M1/M2)
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o midware-mgmt-darwin-arm64 cmd/server/main.go
```

## Docker Build

See `Dockerfile` for containerized deployment.

## Troubleshooting

### Frontend Not Loading

Make sure the dist directory exists in backend/cmd/server/:

```bash
ls -la backend/cmd/server/dist
```

If missing, run the build script again.

### API Routes Return HTML

The embedded frontend catches all routes. Make sure API routes start with `/api/` or `/auth/`.

### Build Fails

1. Check Go version: `go version` (need 1.21+)
2. Check Node version: `node --version` (need 18+)
3. Install dependencies:
   ```bash
   cd frontend && npm install
   cd ../backend && go mod tidy
   ```

## Size Optimization

The binary includes the frontend, so it's larger than backend-only. To reduce size:

1. **Already applied**: `-ldflags="-s -w"` strips debug info
2. **Frontend**: The build already minifies JS/CSS
3. **Compression**: Use `upx` to compress the binary further:
   ```bash
   upx --best --lzma midware-mgmt
   ```

## Updates

To update the application:

1. Rebuild: `./build.sh`
2. Stop old binary
3. Replace with new binary
4. Start new binary

Database migrations run automatically on startup.
