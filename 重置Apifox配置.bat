@echo off
cd /d "%~dp0"

echo ========================================
echo Reset Apifox Configuration
echo ========================================
echo.

if exist ".apifox.config" (
    echo Found existing config file
    del .apifox.config
    echo Config file deleted!
    echo.
    echo Now you can run export-to-apifox.bat again
    echo It will ask for Project ID and Token again
) else (
    echo No config file found
    echo You can run export-to-apifox.bat directly
)

echo.
pause
