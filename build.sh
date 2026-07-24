#!/bin/bash

# Build script for all-in-one binary
# This script builds the frontend and embeds it into the Go binary

set -e

echo "==> Building Midware Management Platform (All-in-One)"

# Step 1: Build frontend
echo "==> Step 1: Building frontend..."
cd frontend
npm run build
cd ..

# Step 2: Copy frontend dist to backend
echo "==> Step 2: Copying frontend build to backend..."
rm -rf backend/cmd/server/dist
cp -r frontend/dist backend/cmd/server/dist

# Step 3: Build Go binary
echo "==> Step 3: Building Go binary..."
cd backend

# Set Go proxy if needed (for China)
# export GOPROXY=https://goproxy.cn,direct

# Build for current platform with CGO enabled
CGO_ENABLED=1 go build -ldflags="-s -w" -o ../midware-mgmt cmd/server/main.go

cd ..

echo ""
echo "==> Build complete!"
echo ""
echo "Binary location: ./midware-mgmt"
echo "Binary size: $(du -h midware-mgmt | cut -f1)"
echo ""
echo "To run the application:"
echo "  ./midware-mgmt"
echo ""
echo "Then open browser at: http://localhost:8080"
echo "Default credentials: admin / admin"
