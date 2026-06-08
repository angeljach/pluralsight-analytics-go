@echo off
REM Build script for Pluralsight Report Generator GUI (Windows)

echo ========================================
echo Building Pluralsight Report Generator
echo ========================================
echo.

REM Check if Go is installed
where go >nul 2>nul
if %ERRORLEVEL% NEQ 0 (
    echo Error: Go is not installed or not in PATH
    echo Please install Go from https://go.dev/dl/
    pause
    exit /b 1
)

echo Go version:
go version
echo.

REM Install dependencies
echo Installing dependencies...
go mod download
go mod tidy

if %ERRORLEVEL% NEQ 0 (
    echo Error installing dependencies
    pause
    exit /b 1
)

echo Dependencies installed successfully
echo.

REM Build the application
echo Building for Windows...
go build -o PluralsightReportGenerator.exe main_gui.go

if %ERRORLEVEL% EQU 0 (
    echo.
    echo ========================================
    echo Build successful!
    echo ========================================
    echo.
    echo Executable: PluralsightReportGenerator.exe
    echo.
    echo To run: PluralsightReportGenerator.exe
    echo or simply double-click the executable
    echo.
) else (
    echo.
    echo Build failed
    pause
    exit /b 1
)

echo Done! You can now run the application.
pause
