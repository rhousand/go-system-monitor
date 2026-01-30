# Go System Monitor

[![Go Version](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go)](https://go.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![GitHub issues](https://img.shields.io/github/issues/rhousand/go-system-monitor)](https://github.com/rhousand/go-system-monitor/issues)

A secure web-based system monitoring application built with Go. Features real-time CPU, memory, storage, and network metrics with user authentication, role-based access control, and comprehensive security measures including TLS, rate limiting, and account lockout.

**Built as a learning project** to demonstrate Go API development, SQLite integration, system resource monitoring, and security best practices.

⚠️ **SECURITY WARNING**: This is a learning project. Do NOT deploy to production without:
- Reviewing and implementing all security recommendations
- Changing default credentials immediately
- Using proper TLS certificates from a trusted CA (not self-signed)
- Conducting a security audit
- Reviewing all code for your specific use case

## Features

- **User Authentication**: Secure login system with password hashing
- **Role-Based Access**: Admin users can create and manage other users
- **Real-Time Monitoring**: Live display of system resources:
  - CPU usage per core and average load
  - Memory usage and availability
  - Storage usage and capacity
- **24-Hour Historical Charts**: Interactive graphs showing:
  - CPU usage per core with average (multi-line chart)
  - Memory usage (used, total, percentage)
  - Storage usage (used, total, percentage)
  - Auto-updates every 60 seconds
  - Data persists for 24 hours (in-memory ring buffer)
- **Password Management**: Users can change passwords, admins can reset passwords
- **Web Dashboard**: Clean, responsive interface with auto-refreshing stats
- **RESTful API**: Backend API for all operations

## Prerequisites

- Go 1.16 or higher
- SQLite3 (included via go-sqlite3 driver)

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/rhousand/go-system-monitor.git
   cd go-system-monitor
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. (Optional) Generate self-signed TLS certificates for HTTPS:
   ```bash
   ./generate-cert.sh
   ```

## Building from Source

### Quick Start

Build for current platform only:
```bash
go build -o system-monitor main.go
```

### Build for All Platforms

Build binaries for macOS, Linux, and Windows:
```bash
./build-all.sh
```

Binaries will be created in the `bin/` directory:
- `bin/system-monitor-mac` - macOS (Intel/AMD64)
- `bin/system-monitor-linux-amd64` - Linux x86_64
- `bin/system-monitor-windows.exe` - Windows x86_64

### Setting Up Cross-Compilation

To build for Linux and Windows from macOS, you need cross-compilation tools.

**macOS (using Homebrew)**:
```bash
# Install cross-compilation tools for Linux
brew install FiloSottile/musl-cross/musl-cross

# Install cross-compilation tools for Windows
brew install mingw-w64
```

**Linux (Ubuntu/Debian)**:
```bash
# Install Windows cross-compilation tools
sudo apt-get update
sudo apt-get install gcc-mingw-w64-x86-64

# Note: Linux builds work natively, no additional tools needed
```

**Windows (using WSL2)**:
```bash
# Install WSL2 with Ubuntu
wsl --install -d Ubuntu

# Inside WSL2, follow the Linux instructions above
```

### Build Script Behavior

The `build-all.sh` script intelligently detects available cross-compilation tools:

- **macOS binary**: Always builds (native compilation)
- **Linux binary**: Builds if `x86_64-linux-musl-gcc` or `zig` is available
- **Windows binary**: Builds if `x86_64-w64-mingw32-gcc` is available

If cross-compilation tools are missing, the script will skip those platforms and show helpful installation instructions.

### Build Troubleshooting

**Build fails with "command not found"**:
- Install the cross-compilation tools as shown above
- Verify installation: `which x86_64-linux-musl-gcc` and `which x86_64-w64-mingw32-gcc`
- Run `./build-all.sh` again

**Binary doesn't run on target platform**:
- Ensure you're using the correct binary for your OS
- On Linux: Make executable with `chmod +x bin/system-monitor-linux-amd64`
- Check binary architecture: `file bin/system-monitor-*`

**CGO errors during build**:
- Ensure you have a C compiler installed (`gcc` or equivalent)
- On macOS: Install Xcode Command Line Tools (`xcode-select --install`)
- The project requires CGO for SQLite support

## Running the Application

1. Start the server:
   ```bash
   go run main.go
   ```

2. Open your browser and navigate to:
   ```
   http://localhost:8080
   ```

3. Login with the default admin credentials:
   - Username: `admin`
   - Password: `admin123`

   ⚠️ **Important**: Change the default admin password after first login!

## Project Structure

```
.
├── main.go              # Application entry point and routing
├── database/
│   └── database.go      # SQLite database setup and user models
├── handlers/
│   ├── auth.go          # Login handler
│   ├── users.go         # User management handlers
│   └── system.go        # System monitoring endpoints
├── middleware/
│   └── auth.go          # Authentication middleware
├── static/
│   ├── index.html       # Frontend HTML
│   ├── styles.css       # CSS styling
│   └── app.js           # Frontend JavaScript
└── system-monitor.db    # SQLite database (created on first run)
```

## API Endpoints

### Public Endpoints
- `POST /api/login` - User login

### Protected Endpoints (Requires Authentication)
- `GET /api/system` - Get current system resource statistics
- `GET /api/system/history` - Get 24-hour historical system metrics

### Admin-Only Endpoints
- `GET /api/users` - List all users
- `POST /api/users` - Create a new user
- `DELETE /api/users/{id}` - Delete a user
- `POST /api/password/admin-reset` - Reset another user's password

### Password Management Endpoints
- `POST /api/password/change` - Change your own password (requires current password)

## Authentication

The API uses HTTP Basic Authentication. After logging in through the web interface, credentials are stored in the session and automatically included in API requests.

For direct API access (e.g., via curl):
```bash
curl -u username:password http://localhost:8080/api/system
```

## Creating Users

Admin users can create new users through the web dashboard:

1. Login as an admin
2. Scroll to the "User Management" section
3. Fill in the username and password
4. Check "Admin User" if you want to grant admin privileges
5. Click "Create User"

## Changing Passwords

### Users Changing Their Own Password

1. Click the "Change Password" button in the header
2. Enter your current password
3. Enter your new password (must meet requirements)
4. Confirm your new password
5. Click "Change Password"

**Password Requirements:**
- Minimum 8 characters
- At least one uppercase letter (A-Z)
- At least one lowercase letter (a-z)
- At least one number (0-9)
- At least one special character (!@#$%^&*()_+-=[]{}|;:,.<>?)

### Admins Resetting User Passwords

1. Login as an admin
2. Go to the "User Management" section
3. Click "Reset Password" next to the user
4. Enter the new password (must meet requirements)
5. The user can now login with the new password

**Note:** Admins cannot reset their own password via the admin reset feature. They must use the regular "Change Password" option.

## Configuration

Set the server port via environment variable:
```bash
PORT=3000 go run main.go
```

Default port is 8080.

## Security Features

This project implements multiple security layers:

### Implemented ✅
- **HTTPS/TLS Encryption** - Protects credentials and data in transit
- **Password Hashing** - bcrypt with cost 10
- **Session Management** - Secure session tokens with HttpOnly cookies
- **CSRF Protection** - Token-based CSRF prevention
- **Rate Limiting** - IP-based rate limiting (5 attempts/min per IP)
- **Account Lockout** - Automatic lockout after 5 failed login attempts (30-minute duration)
- **Timing Attack Prevention** - Consistent response times for authentication
- **Security Headers** - XSS, clickjacking, and injection attack prevention
- **Request Timeouts** - Prevents resource exhaustion attacks
- **Input Validation** - Password complexity requirements
- **Audit Logging** - Failed login attempts and security events

### Documentation
See `SECURITY-PHASE1-COMPLETE.md`, `SECURITY-PHASE2-COMPLETE.md`, and `SECURITY-PHASE3-COMPLETE.md` for detailed security implementation documentation.

### Important
- ⚠️ Change the default admin password (`admin/admin123`) immediately after first login
- ⚠️ Use trusted CA certificates in production (not self-signed)
- ⚠️ Review `SECURITY-TODO.md` for additional hardening recommendations

## Learning Objectives

This project demonstrates:
- Go web server with Gorilla Mux
- SQLite database integration
- Password hashing with bcrypt
- HTTP Basic Authentication
- RESTful API design
- System resource monitoring with gopsutil
- HTML/CSS/JavaScript frontend
- CRUD operations
- Middleware implementation

## Troubleshooting

**Database locked error**:
- Ensure only one instance of the application is running

**Permission denied errors**:
- Check file system permissions for the database file

**Can't connect to server**:
- Verify the port isn't already in use
- Check firewall settings

## Future Enhancements

Potential improvements and extensions:

### Completed ✅
- ✅ HTTPS/TLS support
- ✅ Session-based authentication
- ✅ Network and disk I/O metrics
- ✅ 24-hour historical charts with Chart.js
- ✅ Rate limiting on authentication endpoints
- ✅ Account lockout mechanism

### Planned 📋
- Email notifications on account lockout
- Progressive lockout durations for repeat offenders
- Security dashboard with metrics
- Self-service account unlock via email verification
- Multi-factor authentication (MFA/2FA)
- API key authentication for programmatic access
- Alerting system for resource thresholds
- Container metrics (Docker/Kubernetes)
- Export metrics to Prometheus/Grafana

See `SECURITY-TODO.md` for security-specific enhancements.

## Contributing

This is a learning project, but contributions are welcome! To contribute:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Make your changes
4. Run tests and ensure code builds: `go build`
5. Commit your changes (`git commit -m 'Add amazing feature'`)
6. Push to the branch (`git push origin feature/amazing-feature`)
7. Open a Pull Request

Please ensure your code:
- Follows Go best practices and conventions
- Includes appropriate error handling
- Maintains or improves security posture
- Is well-documented

## License

This project is licensed under the MIT License - see below for details:

```
MIT License

Copyright (c) 2026 rhousand

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.
```

## Acknowledgments

- Built with [Gorilla Mux](https://github.com/gorilla/mux) for routing
- System metrics via [gopsutil](https://github.com/shirou/gopsutil)
- Charts powered by [Chart.js](https://www.chartjs.org/)
- Database: [SQLite](https://www.sqlite.org/) via [go-sqlite3](https://github.com/mattn/go-sqlite3)

## Support

For issues, questions, or suggestions:
- Open an [issue](https://github.com/rhousand/go-system-monitor/issues)
- Check existing issues first to avoid duplicates

---

**Learning Project** - Built to demonstrate Go web development, security best practices, and system monitoring.
- Create Docker container
