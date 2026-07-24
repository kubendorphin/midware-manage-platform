@echo off
REM Build script for all-in-one binary (Windows)

echo =^> Building Midware Management Platform (All-in-One)

REM Step 1: Build frontend
echo =^> Step 1: Building frontend...
cd frontend
call npm run build
if %errorlevel% neq 0 exit /b %errorlevel%
cd ..

REM Step 2: Copy frontend dist to backend
echo =^> Step 2: Copying frontend build to backend...
if exist backend\cmd\server\dist rmdir /s /q backend\cmd\server\dist
xcopy /E /I /Y frontend\dist backend\cmd\server\dist

REM Step 3: Build Go binary
echo =^> Step 3: Building Go binary...
cd backend

REM Set Go proxy if needed (for China)
REM set GOPROXY=https://goproxy.cn,direct

REM Enable CGO for SQLite support
set CGO_ENABLED=1

REM Build for Windows
go build -ldflags="-s -w" -o ..\midware-mgmt.exe cmd\server\main.go
if %errorlevel% neq 0 exit /b %errorlevel%

cd ..

echo.
echo =^> Build complete!
echo.
echo Binary location: .\midware-mgmt.exe
echo.
echo To run the application:
echo   .\midware-mgmt.exe
echo.
echo Then open browser at: http://localhost:8080
echo Default credentials: admin / admin
