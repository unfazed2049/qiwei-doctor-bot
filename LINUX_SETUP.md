# Linux Setup Guide for WeChat File Processor

## Known Issues on Linux

### GTK/WebKit Signal Handling Crash

Wails applications on Linux using GTK/WebKit may experience crashes due to signal handler conflicts between Go runtime and WebKit. This is a known issue with Wails v2.11.0 on Linux.

**Symptoms:**
- `signal 11 received but handler not on signal stack`
- `SIGABRT: abort`
- Application crashes during startup or after a few seconds

### Workarounds

#### Option 1: Use Browser Mode (Recommended)

The application backend runs perfectly fine. You can access the UI through your web browser:

```bash
# Start the development server
./dev.sh

# Or manually with environment variables
JSC_SIGNAL_FOR_GC=0 GDK_BACKEND=x11 wails dev

# Access the UI at: http://localhost:34115
```

The browser interface provides full functionality without the native window crashes.

#### Option 2: Environment Variables

Try these environment variables before starting:

```bash
export JSC_SIGNAL_FOR_GC=0
export GDK_BACKEND=x11
export WEBKIT_DISABLE_COMPOSITING_MODE=1
wails dev
```

#### Option 3: Production Build

Production builds sometimes have fewer issues than dev mode:

```bash
wails build
./build/bin/qiwei-doctor-bot
```

#### Option 4: Use Docker/Container

Run the application in a container with proper GTK setup:

```bash
docker run -it --rm \
  -v $(pwd):/app \
  -w /app \
  -p 34115:34115 \
  -p 5173:5173 \
  --name wails-dev \
  golang:1.21 \
  bash -c "apt-get update && apt-get install -y webkit2gtk-4.0 libgtk-3-dev && wails dev"
```

## Development on Linux

### Prerequisites

```bash
# Ubuntu/Debian
sudo apt install libgtk-3-dev libwebkit2gtk-4.0-dev

# Fedora
sudo dnf install gtk3-devel webkit2gtk4.0-devel

# Arch
sudo pacman -S gtk3 webkit2gtk
```

### Starting Development

1. **Using the provided script:**
   ```bash
   chmod +x dev.sh
   ./dev.sh
   ```

2. **Manual start:**
   ```bash
   # Terminal 1: Start Wails backend
   JSC_SIGNAL_FOR_GC=0 wails dev
   
   # Access at http://localhost:34115 in your browser
   ```

3. **Frontend only development:**
   ```bash
   cd frontend
   npm run dev
   # Access at http://localhost:5173
   ```

## Database Location

The application stores its SQLite database at:
```
~/.qiwei-doctor-bot/app.db
```

Cache files are stored in:
```
./.cache/
```

## Troubleshooting

### Database Not Initialized

If you see errors about missing tables or settings:

```bash
# Remove old database and restart
rm -rf ~/.qiwei-doctor-bot/
wails dev
```

### Port Already in Use

```bash
# Kill existing process
pkill -f "wails dev"

# Or use different port (modify wails.json)
```

### Frontend Build Issues

```bash
cd frontend
rm -rf node_modules package-lock.json
npm install
npm run build
```

## Alternative: Windows Development

For the best experience during development, consider using Windows or WSL2 with Windows GUI support, as Wails has better stability on Windows platforms.

## Production Deployment

For production on Linux servers, consider:

1. Building on Windows and deploying the Linux binary
2. Using the web interface only (separate backend/frontend)
3. Running in a containerized environment with proper GTK configuration

## Reporting Issues

If you encounter issues specific to this application (not Wails framework issues), please report them with:
- Linux distribution and version
- Go version
- Wails version
- Full error log
- Steps to reproduce
