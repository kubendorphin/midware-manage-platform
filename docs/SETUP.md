# Setup Instructions

## Prerequisites

- Go 1.21 or higher
- Node.js 18 or higher
- npm, yarn, or pnpm

## Backend Setup

### 1. Install Go Dependencies

```bash
cd backend

# If you're behind a firewall or in China, set a proxy:
go env -w GOPROXY=https://goproxy.cn,direct

# Download dependencies
go mod tidy
```

### 2. Run the Backend Server

```bash
go run cmd/server/main.go
```

The server will:
- Start on `http://localhost:8080`
- Create SQLite database at `./data/midware-mgmt.db`
- Run migrations automatically
- Create default admin user (`admin/admin`)
- Seed permissions

### 3. Environment Variables (Optional)

Create a `.env` file in the backend directory:

```env
PORT=8080
DB_PATH=./data/midware-mgmt.db
JWT_SECRET=your-secret-key-change-in-production
JWT_EXPIRE_HOURS=24
```

## Frontend Setup

### 1. Install Dependencies

```bash
cd frontend

# Using npm
npm install

# Or using pnpm (recommended)
pnpm install

# Or using yarn
yarn install
```

### 2. Run the Development Server

```bash
# Using npm
npm run dev

# Or using pnpm
pnpm dev

# Or using yarn
yarn dev
```

The frontend will start on `http://localhost:5173`

### 3. Environment Variables (Optional)

The `.env` file is already created with default values:

```env
VITE_API_BASE_URL=http://localhost:8080
```

## Testing the Application

1. **Open Browser**: Navigate to `http://localhost:5173`

2. **Login**: Use the default credentials
   - Username: `admin`
   - Password: `admin`

3. **Test Features**:
   - Dashboard navigation
   - User Management (create, edit, delete users)
   - User permission management

## Troubleshooting

### Backend Issues

**Go dependencies fail to download**:
```bash
# Try setting a different proxy
go env -w GOPROXY=https://proxy.golang.org,direct

# Or use the default
go env -w GOPROXY=https://goproxy.io,direct
```

**Database issues**:
```bash
# Delete the database and restart
rm -rf data/
go run cmd/server/main.go
```

**Port already in use**:
```bash
# Change the port
export PORT=8081
go run cmd/server/main.go
```

### Frontend Issues

**Dependencies fail to install**:
```bash
# Clear cache and retry
npm cache clean --force
rm -rf node_modules package-lock.json
npm install
```

**Build errors**:
```bash
# Make sure all dependencies are installed
npm install antd axios react-router-dom zustand @monaco-editor/react
```

**API connection errors**:
- Make sure the backend is running on `http://localhost:8080`
- Check CORS settings in the backend
- Verify `.env` file has correct `VITE_API_BASE_URL`

## Building for Production

### Backend

```bash
cd backend
go build -o midware-mgmt cmd/server/main.go

# Run the binary
./midware-mgmt
```

### Frontend

```bash
cd frontend
npm run build

# The build output will be in the `dist` directory
# Serve it with any static file server
```

## Next Steps

Once Phase 1 is working:
- Kafka management features (Phase 2)
- Elasticsearch management features (Phase 3)
- ZooKeeper management features (Phase 4)
- Redis management features (Phase 5)
- Permission system integration (Phase 6)
- Production deployment (Phase 7)

## Support

For issues or questions, please check:
- `docs/PROGRESS.md` - Implementation progress
- `CONTEXT.md` - Project architecture and design decisions
- `README.md` - Project overview
