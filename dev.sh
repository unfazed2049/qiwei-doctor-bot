#!/bin/bash

# Wails development script with Linux WebKit workarounds
# This script addresses known GTK/WebKit signal handling issues on Linux

# Set environment variables to prevent signal conflicts
export JSC_SIGNAL_FOR_GC=0
export GDK_BACKEND=x11

# Disable WebKit's own signal handlers
export WEBKIT_DISABLE_COMPOSITING_MODE=1

# Run wails dev
echo "Starting Wails development server..."
echo "Note: On Linux, you may need to use the browser interface at http://localhost:34115"
echo ""

wails dev
