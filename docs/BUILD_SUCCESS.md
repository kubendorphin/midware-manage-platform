# All-in-One Binary 

## Successfully Built! 🎉

The frontend and backend have been successfully packaged into a single all-in-one binary!

**Binary Location**: `./midware-mgmt.exe` (Windows) or `./midware-mgmt` (Linux/Mac)  
**Binary Size**: ~12 MB (includes frontend assets)

## What's Inside

The binary includes:
- ✅ Go backend (Gin server)
- ✅ React frontend (built and embedded)
- ✅ All static assets (JS, CSS, images)
- ✅ Database migrations
- ✅ Default admin user seeding

## How to Run

### Windows
```cmd
midware-mgmt.exe
```

### Linux/Mac
```bash
chmod +x midware-mgmt
./midware-mgmt
```

The application will start on `http://localhost:8080`

**Default Credentials**: `admin` / `admin`

## Configuration

Set environment variables before running:

```bash
# Windows
set PORT=3000
set DB_PATH=C:\data\midware-mgmt.db
set JWT_SECRET=your-secret-key
midware-mgmt.exe

# Linux/Mac
export PORT=3000
export DB_PATH=/var/lib/midware-mgmt/data.db
export JWT_SECRET=your-secret-key
./midware-mgmt
```

## Features

1. **Single File Deployment**: Just copy the binary - no npm, no node_modules, no separate frontend server
2. **Embedded Frontend**: Frontend is compiled into the binary using Go's `embed` package
3. **No CORS Issues**: Frontend and backend on the same origin
4. **Auto Migrations**: Database schema created automatically on first run
5. **Cross-Platform**: Build for Windows, Linux, macOS

## Building

To rebuild the all-in-one binary:

### Linux/Mac
```bash
./build.sh
```

### Windows
```cmd
build.bat
```

## Build Process

The build script:
1. Builds frontend (`npm run build` in frontend/)
2. Copies `dist/` to `backend/cmd/server/dist/`
3. Embeds dist using `//go:embed dist` directive
4. Compiles Go binary with `-ldflags="-s -w"` for smaller size

## Cross-Compilation

Build for different platforms:

```bash
cd backend

# Linux AMD64
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o ../midware-mgmt-linux-amd64 cmd/server/main.go

# Windows AMD64
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o ../midware-mgmt-windows-amd64.exe cmd/server/main.go

# macOS AMD64 (Intel)
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o ../midware-mgmt-darwin-amd64 cmd/server/main.go

# macOS ARM64 (M1/M2)
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o ../midware-mgmt-darwin-arm64 cmd/server/main.go
```

## File Structure

```
backend/cmd/server/
├── main.go          # Embeds frontend via //go:embed dist
└── dist/            # Frontend build (copied during build)
    ├── index.html
    ├── assets/
    │   ├── index-xxx.js
    │   └── index-xxx.css
    ├── favicon.svg
    └── icons.svg
```

## How It Works

1. **Frontend Build**: Vite builds React app into static files
2. **Embed Directive**: `//go:embed dist` embeds dist/ into Go binary
3. **Static File Server**: Gin serves embedded files via `http.FS`
4. **SPA Routing**: All non-API routes serve index.html for client-side routing

## Troubleshooting

### Frontend Not Loading
- Check if `backend/cmd/server/dist/` exists
- Rebuild: `./build.sh` or `build.bat`

### Binary Too Large
- Already optimized with `-ldflags="-s -w"`
- Further compress with UPX: `upx --best midware-mgmt.exe`

### Cannot Connect
- Check port availability: `netstat -ano | findstr :8080`
- Set different port: `set PORT=3000`

## Deployment

1. **Simple**: Just copy `midware-mgmt.exe` to server
2. **Run**: Execute the binary
3. **Service**: Create systemd service (Linux) or Windows Service

### Linux Systemd Service Example

```ini
[Unit]
Description=Midware Management Platform
After=network.target

[Service]
Type=simple
User=midware
WorkingDirectory=/opt/midware-mgmt
ExecStart=/opt/midware-mgmt/midware-mgmt
Restart=always
Environment="PORT=8080"
Environment="DB_PATH=/var/lib/midware-mgmt/data.db"

[Install]
WantedBy=multi-user.target
```

## Updates

To update the application:
1. Stop the running binary
2. Replace with new binary
3. Restart

Database migrations run automatically on startup.

## Advantages Over Separate Deployment

| Feature | All-in-One | Separate |
|---------|-----------|----------|
| File Count | 1 binary | 2+ (backend + frontend dist) |
| Deployment | Copy 1 file | Copy backend + setup frontend |
| Dependencies | None | Node.js for frontend server |
| CORS | Not needed | Required |
| Port Management | 1 port | 2 ports |
| Startup | 1 command | 2 commands |

## Development vs Production

### Development (Separate)
```bash
# Terminal 1: Backend
cd backend
go run cmd/server/main.go

# Terminal 2: Frontend  
cd frontend
npm run dev
```

### Production (All-in-One)
```bash
./build.sh
./midware-mgmt
```

---

**Status**: ✅ All-in-One Build Complete  
**Binary Size**: 12 MB  
**Build Time**: ~3 seconds  
**Ready for Deployment**: YES
