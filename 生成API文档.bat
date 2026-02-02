@echo off
cd /d "%~dp0"

echo ========================================
echo Generate API Documentation for Apifox
echo ========================================
echo.

echo [1/2] Checking service...
curl -s http://localhost:8080/api/v1/health >nul 2>&1
if errorlevel 1 (
    echo ERROR: Service not running!
    echo Please start: go run cmd/server/main.go
    echo.
    pause
    exit /b 1
)
echo OK - Service is running
echo.

echo [2/2] Exporting API documentation...
curl -s -o apifox-import.json http://localhost:8080/api/v1/docs/openapi

if exist "apifox-import.json" (
    echo.
    echo ========================================
    echo SUCCESS!
    echo ========================================
    echo.
    echo File created: apifox-import.json
    echo.
    echo How to import to Apifox:
    echo 1. Open Apifox app
    echo 2. Click "Import" button
    echo 3. Select "OpenAPI/Swagger"
    echo 4. Choose "apifox-import.json" file
    echo 5. Done!
    echo.
) else (
    echo ERROR: Export failed
)

pause
