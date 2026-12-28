@echo off
REM Menjalankan API Gin di port APP_PORT (.env). Backend dibuat pada Fase 2.
setlocal
cd /d "%~dp0"
if not exist "cmd\api\main.go" (
    echo [INFO] cmd\api\main.go belum ada. Backend dibuat pada Fase 2.
    exit /b 1
)
go run .\cmd\api
