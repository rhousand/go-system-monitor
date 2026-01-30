# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Purpose

This is a Go learning repository containing a system monitoring application that demonstrates:
- Go web API development with Gorilla Mux
- SQLite database integration
- User authentication and authorization
- System resource monitoring
- RESTful API design patterns
- Full-stack development with Go backend and vanilla JS frontend

## Development Commands

```bash
# Run the application (HTTP mode)
go run main.go

# Run the application (HTTPS mode - recommended)
ENABLE_TLS=true go run main.go

# Generate self-signed certificates (first time only)
./generate-cert.sh

# Build the application
go build -o system-monitor main.go

# Build for all platforms (macOS, Linux, Windows)
./build-all.sh

# Run the built binary (HTTP mode)
./system-monitor

# Run the built binary (HTTPS mode)
ENABLE_TLS=true ./system-monitor

# Install/update dependencies
go mod download
go mod tidy

# Format code
go fmt ./...

# Check for issues
go vet ./...

# Run tests (when added)
go test ./...
```

## Security Features

The application implements multiple security layers:

- **HTTPS/TLS Encryption** - Protects credentials and data in transit
- **Rate Limiting** - Prevents brute-force attacks (5 login attempts per minute per IP)
- **Security Headers** - XSS, clickjacking, and injection attack prevention
- **Timing Attack Protection** - Prevents username enumeration
- **Request Timeouts** - Prevents resource exhaustion attacks

For detailed security documentation, see:
- `SECURITY-PHASE1-COMPLETE.md` - Implemented security features
- `SECURITY-TODO.md` - Future security improvements

### Environment Variables

- `ENABLE_TLS=true` - Enable HTTPS mode (recommended)
- `TLS_CERT_FILE` - Path to SSL certificate (default: `certs/server-cert.pem`)
- `TLS_KEY_FILE` - Path to SSL private key (default: `certs/server-key.pem`)
- `PORT` - Server port (default: `8080`)

### Security Best Practices

**Development:**
```bash
# Generate certificates
./generate-cert.sh

# Always use HTTPS in development
ENABLE_TLS=true ./system-monitor
```

**Production:**
```bash
# Use Let's Encrypt or other trusted CA certificates
ENABLE_TLS=true \
TLS_CERT_FILE=/etc/letsencrypt/live/yourdomain.com/fullchain.pem \
TLS_KEY_FILE=/etc/letsencrypt/live/yourdomain.com/privkey.pem \
PORT=443 \
./system-monitor
```

## Deployment

### Static Files
The application uses Go's `embed` package to bundle static files (HTML, CSS, JS) directly into the binary. This means:
- **No external dependencies**: The binary is completely self-contained
- **Single file deployment**: Just copy the binary to the target machine
- **No `static/` directory needed**: All web assets are embedded at compile time

### Cross-Platform Compilation
- `build-all.sh` - Builds binaries for macOS, Linux, and Windows
- Uses native Go cross-compilation (no Docker required)
- Binaries include embedded static files and SQLite (no runtime dependencies)
- Output directory: `bin/` (contains platform-specific binaries)
- Can be deployed to any x86_64 system without Go installed
- Requires cross-compile tools for Linux/Windows (see README.md for setup)

## Project Architecture

### Backend Structure
- `main.go` - Entry point, routing configuration with Gorilla Mux, embedded static files
- `database/database.go` - SQLite setup, user models, and database operations
- `handlers/` - HTTP request handlers organized by domain:
  - `auth.go` - Login endpoint
  - `users.go` - User CRUD operations (admin only)
  - `password.go` - Password change and reset handlers
  - `system.go` - System resource monitoring endpoints
  - `history.go` - Historical metrics collection and retrieval
- `middleware/auth.go` - HTTP Basic Authentication middleware

### Frontend
- `static/index.html` - Tabbed interface with separate views for Dashboard, Processes, Analytics, and Admin
- `static/styles.css` - Modern responsive design with animations and gradients
- `static/app.js` - Vanilla JavaScript with tab switching, lazy loading, and real-time updates

**User Interface:**
- **Dashboard Tab** - Real-time system metrics (CPU, Memory, Storage, Network, Disk I/O)
- **Processes Tab** - Top CPU and Memory consuming processes
- **Analytics Tab** - 24-hour historical charts (lazy-loaded for performance)
- **Admin Tab** - User management (admin only, conditional rendering)

See `UI-REDESIGN.md` for complete design documentation.

### Authentication Flow
1. User submits credentials via login form
2. `POST /api/login` validates credentials and returns user info
3. Frontend stores Basic Auth header in sessionStorage
4. All subsequent API calls include the Authorization header
5. Middleware validates credentials on each protected request
6. Admin-only endpoints check `user.IsAdmin` flag

### System Monitoring
Uses `github.com/shirou/gopsutil/v3` to gather:
- CPU usage per core and average load
- Memory usage (total, available, used, percentage)
- Storage usage for root partition
- Network traffic rate (KB/s sent/received, packets/s sent/received)
- Disk I/O rate (KB/s read/write, operations/s read/write)
- Auto-refreshes every 5 seconds on the frontend

### Historical Charts (24-Hour)
**Data Collection:**
- Background goroutine collects metrics every 60 seconds
- Ring buffer stores up to 1,440 data points (24 hours)
- Data stored in-memory (lost on server restart)
- Thread-safe access with sync.RWMutex

**Chart Types:**
- **CPU Chart**: Multi-line chart showing usage per core + average (Chart.js)
- **Memory Chart**: Dual-axis chart showing used/total (GB) and percentage
- **Storage Chart**: Dual-axis chart showing used/total (GB) and percentage
- **Network Chart**: Multi-line chart showing sent/received traffic rate in KB/s
- **Disk I/O Chart**: Multi-line chart showing read/write rate in KB/s

**Frontend:**
- Chart.js 4.4.1 for rendering
- Charts update every 60 seconds
- Responsive design with 300px max height
- Color-coded lines for easy differentiation

### Password Change Feature
**User Password Change:**
- Users click "Change Password" button in header (opens modal)
- Must provide current password for verification
- New password validated against strict requirements:
  - Minimum 8 characters
  - At least one uppercase letter
  - At least one lowercase letter
  - At least one digit
  - At least one special character
- Live validation feedback with colored indicators
- Session credentials automatically updated after change

**Admin Password Reset:**
- Admins can reset any user's password via "Reset Password" button
- Does not require user's current password
- Same password requirements enforced
- Admins cannot reset their own password (must use regular change)
- Uses prompt dialog with requirement reminder

### Database Schema
```sql
users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  username TEXT UNIQUE NOT NULL,
  password TEXT NOT NULL,  -- bcrypt hashed
  is_admin BOOLEAN NOT NULL DEFAULT 0,
  created_at DATETIME DEFAULT CURRENT_TIMESTAMP
)
```

## Key Dependencies
- `github.com/gorilla/mux` - HTTP router
- `github.com/mattn/go-sqlite3` - SQLite driver (requires CGO)
- `github.com/shirou/gopsutil/v3` - System and process utilities
- `golang.org/x/crypto/bcrypt` - Password hashing

## Default Credentials
- Username: `admin`
- Password: `admin123`
- Created automatically on first run if no users exist

## API Endpoints

### Public
- `POST /api/login` - User login

### Authenticated
- `GET /api/system` - Current system resource stats
- `GET /api/system/history` - 24-hour historical metrics
- `POST /api/password/change` - Change own password

### Admin Only
- `GET /api/users` - List all users
- `POST /api/users` - Create user
- `DELETE /api/users/{id}` - Delete user
- `POST /api/password/admin-reset` - Reset another user's password

## Security Considerations
- Passwords are hashed with bcrypt (cost 10)
- HTTP Basic Auth over plain HTTP (use HTTPS in production)
- No CSRF protection (add for production)
- SessionStorage used for auth (consider HttpOnly cookies)
- Admin users can delete any user except themselves
