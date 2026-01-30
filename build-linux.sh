#!/bin/bash

# Build script for Linux amd64 binary using Docker

echo "Building Linux amd64 binary using Docker..."

# Build the Docker image
docker build -f Dockerfile.build -t system-monitor-builder .

# Create a temporary container and copy the binary out
docker create --name temp-builder system-monitor-builder

# Copy the binary to current directory
docker cp temp-builder:/app/system-monitor-linux-amd64 ./system-monitor-linux-amd64

# Clean up
docker rm temp-builder

echo "✅ Linux build complete! Binary saved as: system-monitor-linux-amd64"
echo "📦 Binary size:"
du -sh ./system-monitor-linux-amd64
echo ""
echo "To run on Linux:"
echo "  chmod +x system-monitor-linux-amd64"
echo "  ./system-monitor-linux-amd64"

echo "Build aarch64-darwin binary..." 
go build -o system-monitor-mac main.go \
  && echo "MacOs aarch64-darwin build complete!"
echo "📦 Binary size:"
du -sh ./system-monitor-linux-mac

