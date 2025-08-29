#!/bin/bash

# Status Page Application - Quick Start Script
# This script sets up the entire development environment

set -e

echo "🚀 Status Page Application - Quick Start"
echo "========================================"

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first:"
    echo "   https://docs.docker.com/get-docker/"
    exit 1
fi

# Check if Docker is running
if ! docker info &> /dev/null; then
    echo "❌ Docker is not running. Please start Docker first."
    exit 1
fi

# Check if Node.js is installed
if ! command -v node &> /dev/null; then
    echo "❌ Node.js is not installed. Please install Node.js 18+ first:"
    echo "   https://nodejs.org/"
    exit 1
fi

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+ first:"
    echo "   https://golang.org/dl/"
    exit 1
fi

echo "✅ Prerequisites check passed!"

# Install dependencies
echo ""
echo "📦 Installing dependencies..."
cd backend && go mod tidy && cd ..
cd frontend && npm install && cd ..

# Start Docker services
echo ""
echo "🐳 Starting Docker services..."
cd backend
docker-compose up -d
cd ..

# Wait for services to be ready
echo ""
echo "⏳ Waiting for services to be ready..."
sleep 10

# Check if backend is responding
echo ""
echo "🔍 Checking backend health..."
if curl -s http://localhost:8080/health > /dev/null; then
    echo "✅ Backend is healthy!"
else
    echo "❌ Backend is not responding. Check logs with: make logs"
    exit 1
fi

# Start frontend
echo ""
echo "🌐 Starting frontend..."
cd frontend
npm run dev &
FRONTEND_PID=$!
cd ..

# Wait a bit for frontend to start
sleep 5

echo ""
echo "🎉 Setup complete! Your application is running:"
echo ""
echo "   📱 Frontend: http://localhost:3000"
echo "   🔧 Backend:  http://localhost:8080"
echo "   📊 Health:   http://localhost:8080/health"
echo "   🔌 WebSocket: ws://localhost:8080/ws"
echo ""
echo "   📚 Admin Panel: Click 'Admin Panel' button on frontend"
echo "   🗄️  Database: PostgreSQL running on localhost:5432"
echo ""
echo "   🛑 To stop: Press Ctrl+C"
echo "   📋 To view logs: make logs"
echo "   🧹 To clean up: make docker-down"

# Function to cleanup on exit
cleanup() {
    echo ""
    echo "🛑 Stopping services..."
    kill $FRONTEND_PID 2>/dev/null || true
    cd backend && docker-compose down && cd ..
    echo "✅ Cleanup complete!"
    exit 0
}

# Set trap to cleanup on script exit
trap cleanup SIGINT SIGTERM

# Keep script running
echo ""
echo "🔄 Services are running. Press Ctrl+C to stop..."
wait
