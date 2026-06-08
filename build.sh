#!/bin/bash

# Build script for Pluralsight Report Generator GUI

echo "🚀 Building Pluralsight Report Generator..."
echo ""

# Check if Go is installed
if ! command -v go &> /dev/null
then
    echo "❌ Error: Go is not installed or not in PATH"
    echo "Please install Go from https://go.dev/dl/"
    exit 1
fi

echo "✅ Go version: $(go version)"
echo ""

# Install dependencies
echo "📦 Installing dependencies..."
go mod download
go mod tidy

if [ $? -ne 0 ]; then
    echo "❌ Error installing dependencies"
    exit 1
fi

echo "✅ Dependencies installed"
echo ""

# Detect OS
OS=$(uname -s)

if [ "$OS" = "Darwin" ]; then
    echo "🍎 Building for macOS..."
    go build -o PluralsightReportGenerator main_gui.go
    
    if [ $? -eq 0 ]; then
        echo "✅ Build successful!"
        echo "📱 Executable: ./PluralsightReportGenerator"
        echo ""
        echo "To run: ./PluralsightReportGenerator"
        chmod +x PluralsightReportGenerator
    else
        echo "❌ Build failed"
        exit 1
    fi
    
elif [ "$OS" = "Linux" ]; then
    echo "🐧 Building for Linux..."
    go build -o PluralsightReportGenerator main_gui.go
    
    if [ $? -eq 0 ]; then
        echo "✅ Build successful!"
        echo "📱 Executable: ./PluralsightReportGenerator"
        echo ""
        echo "To run: ./PluralsightReportGenerator"
        chmod +x PluralsightReportGenerator
    else
        echo "❌ Build failed"
        exit 1
    fi
    
else
    echo "⚠️  Unknown OS: $OS"
    echo "Attempting generic build..."
    go build -o PluralsightReportGenerator main_gui.go
    
    if [ $? -eq 0 ]; then
        echo "✅ Build successful!"
        echo "📱 Executable: ./PluralsightReportGenerator"
    else
        echo "❌ Build failed"
        exit 1
    fi
fi

echo ""
echo "🎉 Done! You can now run the application."
