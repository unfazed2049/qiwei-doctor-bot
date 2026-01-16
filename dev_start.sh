#!/bin/bash

# Development Startup Script
# Starts both the HTTP API server and frontend dev server

set -e

echo "🚀 Starting WeChat File Processor Development Environment"
echo "=========================================================="
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if API server is already running
if lsof -Pi :8080 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Port 8080 is already in use. Stopping existing process...${NC}"
    pkill -f "dev_api_server" || true
    sleep 2
fi

# Check if Vite is already running
if lsof -Pi :5173 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Port 5173 is already in use. Stopping existing process...${NC}"
    pkill -f "vite" || true
    sleep 2
fi

# Start API server in background
echo -e "${BLUE}📡 Starting HTTP API Server (port 8080)...${NC}"
go run dev_api_server.go > /tmp/dev_api_server.log 2>&1 &
API_PID=$!
echo "   PID: $API_PID"

# Wait for API server to start
sleep 3

# Check if API server is running
if ! lsof -Pi :8080 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${YELLOW}❌ Failed to start API server. Check /tmp/dev_api_server.log${NC}"
    cat /tmp/dev_api_server.log
    exit 1
fi

echo -e "${GREEN}✓ API Server started successfully${NC}"
echo ""

# Start frontend dev server
echo -e "${BLUE}🎨 Starting Frontend Dev Server (port 5173)...${NC}"
cd frontend
npm run dev > /tmp/vite_dev.log 2>&1 &
VITE_PID=$!
echo "   PID: $VITE_PID"
cd ..

# Wait for Vite to start
sleep 5

# Check if Vite is running
if ! lsof -Pi :5173 -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${YELLOW}❌ Failed to start Vite. Check /tmp/vite_dev.log${NC}"
    tail -50 /tmp/vite_dev.log
    kill $API_PID 2>/dev/null || true
    exit 1
fi

echo -e "${GREEN}✓ Frontend Dev Server started successfully${NC}"
echo ""

echo "=========================================================="
echo -e "${GREEN}✅ Development Environment Ready!${NC}"
echo "=========================================================="
echo ""
echo "📋 Services:"
echo "   🔧 API Server:  http://localhost:8080"
echo "   🎨 Frontend:    http://localhost:5173"
echo ""
echo "📚 Logs:"
echo "   API:      tail -f /tmp/dev_api_server.log"
echo "   Frontend: tail -f /tmp/vite_dev.log"
echo ""
echo "🌐 Open in browser:"
echo "   http://localhost:5173"
echo ""
echo "🛑 To stop all services:"
echo "   pkill -f \"dev_api_server\""
echo "   pkill -f \"vite\""
echo ""
echo "💡 Press Ctrl+C to view logs (servers will continue running)"
echo ""

# Keep script running and show logs
trap 'echo ""; echo "Servers are still running in background"; exit 0' INT

echo "Showing combined logs (Ctrl+C to exit log viewer):"
echo "---------------------------------------------------"
tail -f /tmp/dev_api_server.log /tmp/vite_dev.log
