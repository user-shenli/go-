@echo off
setlocal enabledelayedexpansion

cd /d "%~dp0"

echo ========================================
echo Export API to Apifox
echo ========================================
echo.

REM Step 1: Check service
echo [1/3] Checking service...
curl -s http://localhost:8080/api/v1/health >nul 2>&1
if errorlevel 1 (
    echo Service not running!
    echo Please start: go run cmd/server/main.go
    pause
    exit /b 1
)
echo OK - Service is running
echo.

REM Step 2: Export API
echo [2/3] Exporting API docs...
curl -s -o api-export.json http://localhost:8080/api/v1/docs/openapi
if not exist "api-export.json" (
    echo FAILED - Could not export
    pause
    exit /b 1
)
echo OK - Exported to api-export.json
echo.

REM Step 3: Read config
if not exist ".apifox.config" (
    echo [First time setup]
    echo.
    echo Get your Apifox credentials from:
    echo 1. Login to https://app.apifox.com
    echo 2. Project Settings - Copy Project ID
    echo 3. Automation - API Token - Create Token
    echo.
    set /p PROJECT_ID="Enter Apifox Project ID: "
    set /p API_TOKEN="Enter Apifox API Token: "

    echo PROJECT_ID=!PROJECT_ID!>.apifox.config
    echo API_TOKEN=!API_TOKEN!>>.apifox.config
    echo Config saved
    echo.
) else (
    for /f "usebackq tokens=1,2 delims==" %%a in (".apifox.config") do (
        if "%%a"=="PROJECT_ID" set PROJECT_ID=%%b
        if "%%a"=="API_TOKEN" set API_TOKEN=%%b
    )
)

REM Step 4: Upload
echo [3/3] Uploading to Apifox...
echo Project ID: %PROJECT_ID%
echo.

curl -X POST "https://api.apifox.com/api/v1/projects/%PROJECT_ID%/import-openapi" -H "Authorization: Bearer %API_TOKEN%" -H "Content-Type: application/json" -H "X-Apifox-Version: 2024-03-28" --data-binary @api-export.json

echo.
echo ========================================
echo DONE! Check your Apifox project
echo ========================================
echo URL: https://app.apifox.com/project/%PROJECT_ID%
echo.
pause
