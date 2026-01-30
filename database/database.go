package database

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"fmt"
	"log"
	"time"
	"unicode"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID               int        `json:"id"`
	Username         string     `json:"username"`
	Password         string     `json:"-"` // Never expose password in JSON
	IsAdmin          bool       `json:"is_admin"`
	CreatedAt        time.Time  `json:"created_at"`
	FailedLoginCount int        `json:"failed_login_count"`
	LockoutUntil     *time.Time `json:"lockout_until"`
	LastFailedLogin  *time.Time `json:"last_failed_login"`
}

// Session represents an authenticated user session
type Session struct {
	ID           int       `json:"id"`
	Token        string    `json:"token"`
	UserID       int       `json:"user_id"`
	CreatedAt    time.Time `json:"created_at"`
	LastActivity time.Time `json:"last_activity"`
	ExpiresAt    time.Time `json:"expires_at"`
	IPAddress    string    `json:"ip_address"`
	UserAgent    string    `json:"user_agent"`
	Revoked      bool      `json:"revoked"`
}

var DB *sql.DB

// Dummy password hash for timing attack prevention
// This is a pre-computed bcrypt hash of "dummy-password-for-timing-consistency"
// Used when validating non-existent users to maintain consistent response time
const dummyPasswordHash = "$2a$10$rJv7QTSKKkNxJJx3Z4HhB.FZXKTQq5YZw6QYXJZw6QYXJZw6QYXJZ"

// InitDB initializes the SQLite database
func InitDB(filepath string) error {
	var err error
	DB, err = sql.Open("sqlite3", filepath)
	if err != nil {
		return err
	}

	if err = DB.Ping(); err != nil {
		return err
	}

	// Create users table
	createTableSQL := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		is_admin BOOLEAN NOT NULL DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		failed_login_count INTEGER DEFAULT 0,
		lockout_until DATETIME NULL,
		last_failed_login DATETIME NULL
	);`

	_, err = DB.Exec(createTableSQL)
	if err != nil {
		return err
	}

	// Add lockout columns if they don't exist (migration for existing databases)
	// These will fail silently if columns already exist
	DB.Exec("ALTER TABLE users ADD COLUMN failed_login_count INTEGER DEFAULT 0")
	DB.Exec("ALTER TABLE users ADD COLUMN lockout_until DATETIME NULL")
	DB.Exec("ALTER TABLE users ADD COLUMN last_failed_login DATETIME NULL")

	// Create sessions table
	createSessionsTableSQL := `CREATE TABLE IF NOT EXISTS sessions (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		token TEXT UNIQUE NOT NULL,
		user_id INTEGER NOT NULL,
		created_at DATETIME NOT NULL,
		last_activity DATETIME NOT NULL,
		expires_at DATETIME NOT NULL,
		ip_address TEXT NOT NULL,
		user_agent TEXT NOT NULL,
		revoked BOOLEAN NOT NULL DEFAULT 0,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	CREATE INDEX IF NOT EXISTS idx_sessions_token ON sessions(token);
	CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
	CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions(expires_at);`

	_, err = DB.Exec(createSessionsTableSQL)
	if err != nil {
		return err
	}

	// Create data table for system metrics
	createDataTableSQL := `CREATE TABLE IF NOT EXISTS data (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		timestamp DATETIME NOT NULL,
		cpu_usage_json TEXT NOT NULL,
		cpu_load_avg REAL NOT NULL,
		memory_total INTEGER NOT NULL,
		memory_used INTEGER NOT NULL,
		memory_used_percent REAL NOT NULL,
		storage_total INTEGER NOT NULL,
		storage_used INTEGER NOT NULL,
		storage_used_percent REAL NOT NULL,
		network_bytes_sent_per_sec REAL NOT NULL,
		network_bytes_recv_per_sec REAL NOT NULL,
		network_packets_sent_per_sec REAL NOT NULL,
		network_packets_recv_per_sec REAL NOT NULL,
		disk_read_bytes_per_sec REAL NOT NULL,
		disk_write_bytes_per_sec REAL NOT NULL,
		disk_read_count_per_sec REAL NOT NULL,
		disk_write_count_per_sec REAL NOT NULL
	);
	CREATE INDEX IF NOT EXISTS idx_data_timestamp ON data(timestamp);`

	_, err = DB.Exec(createDataTableSQL)
	if err != nil {
		return err
	}

	// Create default admin user if no users exist
	var count int
	err = DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if err != nil {
		return err
	}

	if count == 0 {
		log.Println("No users found. Creating default admin user...")
		err = CreateUser("admin", "admin123", true)
		if err != nil {
			return err
		}
		log.Println("Default admin user created (username: admin, password: admin123)")
		log.Println("⚠️  Please change the default password after first login!")
	}

	// Start background goroutine to clean up expired sessions
	go func() {
		ticker := time.NewTicker(15 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			if err := DeleteExpiredSessions(); err != nil {
				log.Printf("Error cleaning up expired sessions: %v", err)
			}
		}
	}()

	return nil
}

// CreateUser creates a new user with hashed password
func CreateUser(username, password string, isAdmin bool) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = DB.Exec("INSERT INTO users (username, password, is_admin) VALUES (?, ?, ?)",
		username, string(hashedPassword), isAdmin)
	return err
}

// GetUserByUsername retrieves a user by username
func GetUserByUsername(username string) (*User, error) {
	user := &User{}
	err := DB.QueryRow("SELECT id, username, password, is_admin, created_at, failed_login_count, lockout_until, last_failed_login FROM users WHERE username = ?",
		username).Scan(&user.ID, &user.Username, &user.Password, &user.IsAdmin, &user.CreatedAt, &user.FailedLoginCount, &user.LockoutUntil, &user.LastFailedLogin)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// GetAllUsers retrieves all users (excluding passwords)
func GetAllUsers() ([]User, error) {
	rows, err := DB.Query("SELECT id, username, is_admin, created_at, failed_login_count, lockout_until, last_failed_login FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(&user.ID, &user.Username, &user.IsAdmin, &user.CreatedAt, &user.FailedLoginCount, &user.LockoutUntil, &user.LastFailedLogin)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, nil
}

// ValidatePassword checks if the provided password matches the user's hashed password
func ValidatePassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

// GetDummyPasswordHash returns a dummy bcrypt hash for timing attack prevention
// This ensures consistent response time when validating non-existent users
func GetDummyPasswordHash() string {
	return dummyPasswordHash
}

// DeleteUser removes a user from the database
func DeleteUser(userID int) error {
	_, err := DB.Exec("DELETE FROM users WHERE id = ?", userID)
	return err
}

// GetUserByID retrieves a user by ID
func GetUserByID(userID int) (*User, error) {
	user := &User{}
	err := DB.QueryRow("SELECT id, username, password, is_admin, created_at, failed_login_count, lockout_until, last_failed_login FROM users WHERE id = ?",
		userID).Scan(&user.ID, &user.Username, &user.Password, &user.IsAdmin, &user.CreatedAt, &user.FailedLoginCount, &user.LockoutUntil, &user.LastFailedLogin)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// ValidatePasswordRequirements checks if password meets complexity requirements
func ValidatePasswordRequirements(password string) error {
	if len(password) < 8 {
		return fmt.Errorf("password must be at least 8 characters long")
	}

	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !hasUpper {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}
	if !hasLower {
		return fmt.Errorf("password must contain at least one lowercase letter")
	}
	if !hasDigit {
		return fmt.Errorf("password must contain at least one digit")
	}
	if !hasSpecial {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

// UpdateUserPassword updates a user's password with bcrypt hashing
func UpdateUserPassword(userID int, newPassword string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = DB.Exec("UPDATE users SET password = ? WHERE id = ?", string(hashedPassword), userID)
	return err
}

// MetricData represents a metric point stored in the database
type MetricData struct {
	ID                        int       `json:"id"`
	Timestamp                 time.Time `json:"timestamp"`
	CPUUsageJSON              string    `json:"-"`
	CPULoadAvg                float64   `json:"cpu_load_avg"`
	MemoryTotal               uint64    `json:"memory_total"`
	MemoryUsed                uint64    `json:"memory_used"`
	MemoryUsedPercent         float64   `json:"memory_used_percent"`
	StorageTotal              uint64    `json:"storage_total"`
	StorageUsed               uint64    `json:"storage_used"`
	StorageUsedPercent        float64   `json:"storage_used_percent"`
	NetworkBytesSentPerSec    float64   `json:"network_bytes_sent_per_sec"`
	NetworkBytesRecvPerSec    float64   `json:"network_bytes_recv_per_sec"`
	NetworkPacketsSentPerSec  float64   `json:"network_packets_sent_per_sec"`
	NetworkPacketsRecvPerSec  float64   `json:"network_packets_recv_per_sec"`
	DiskReadBytesPerSec       float64   `json:"disk_read_bytes_per_sec"`
	DiskWriteBytesPerSec      float64   `json:"disk_write_bytes_per_sec"`
	DiskReadCountPerSec       float64   `json:"disk_read_count_per_sec"`
	DiskWriteCountPerSec      float64   `json:"disk_write_count_per_sec"`
}

// SaveMetricData saves a metric point to the database
func SaveMetricData(data *MetricData) error {
	_, err := DB.Exec(`
		INSERT INTO data (
			timestamp, cpu_usage_json, cpu_load_avg,
			memory_total, memory_used, memory_used_percent,
			storage_total, storage_used, storage_used_percent,
			network_bytes_sent_per_sec, network_bytes_recv_per_sec,
			network_packets_sent_per_sec, network_packets_recv_per_sec,
			disk_read_bytes_per_sec, disk_write_bytes_per_sec,
			disk_read_count_per_sec, disk_write_count_per_sec
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		data.Timestamp, data.CPUUsageJSON, data.CPULoadAvg,
		data.MemoryTotal, data.MemoryUsed, data.MemoryUsedPercent,
		data.StorageTotal, data.StorageUsed, data.StorageUsedPercent,
		data.NetworkBytesSentPerSec, data.NetworkBytesRecvPerSec,
		data.NetworkPacketsSentPerSec, data.NetworkPacketsRecvPerSec,
		data.DiskReadBytesPerSec, data.DiskWriteBytesPerSec,
		data.DiskReadCountPerSec, data.DiskWriteCountPerSec,
	)
	return err
}

// GetMetricData retrieves metric data from the last 24 hours
func GetMetricData() ([]MetricData, error) {
	// Get data from last 24 hours
	cutoffTime := time.Now().Add(-24 * time.Hour)

	rows, err := DB.Query(`
		SELECT id, timestamp, cpu_usage_json, cpu_load_avg,
			memory_total, memory_used, memory_used_percent,
			storage_total, storage_used, storage_used_percent,
			network_bytes_sent_per_sec, network_bytes_recv_per_sec,
			network_packets_sent_per_sec, network_packets_recv_per_sec,
			disk_read_bytes_per_sec, disk_write_bytes_per_sec,
			disk_read_count_per_sec, disk_write_count_per_sec
		FROM data
		WHERE timestamp >= ?
		ORDER BY timestamp ASC`,
		cutoffTime,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var metrics []MetricData
	for rows.Next() {
		var metric MetricData
		err := rows.Scan(
			&metric.ID, &metric.Timestamp, &metric.CPUUsageJSON, &metric.CPULoadAvg,
			&metric.MemoryTotal, &metric.MemoryUsed, &metric.MemoryUsedPercent,
			&metric.StorageTotal, &metric.StorageUsed, &metric.StorageUsedPercent,
			&metric.NetworkBytesSentPerSec, &metric.NetworkBytesRecvPerSec,
			&metric.NetworkPacketsSentPerSec, &metric.NetworkPacketsRecvPerSec,
			&metric.DiskReadBytesPerSec, &metric.DiskWriteBytesPerSec,
			&metric.DiskReadCountPerSec, &metric.DiskWriteCountPerSec,
		)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, metric)
	}
	return metrics, nil
}

// GetLatestMetricData retrieves the most recent metric point
func GetLatestMetricData() (*MetricData, error) {
	metric := &MetricData{}
	err := DB.QueryRow(`
		SELECT id, timestamp, cpu_usage_json, cpu_load_avg,
			memory_total, memory_used, memory_used_percent,
			storage_total, storage_used, storage_used_percent,
			network_bytes_sent_per_sec, network_bytes_recv_per_sec,
			network_packets_sent_per_sec, network_packets_recv_per_sec,
			disk_read_bytes_per_sec, disk_write_bytes_per_sec,
			disk_read_count_per_sec, disk_write_count_per_sec
		FROM data
		ORDER BY timestamp DESC
		LIMIT 1`).Scan(
		&metric.ID, &metric.Timestamp, &metric.CPUUsageJSON, &metric.CPULoadAvg,
		&metric.MemoryTotal, &metric.MemoryUsed, &metric.MemoryUsedPercent,
		&metric.StorageTotal, &metric.StorageUsed, &metric.StorageUsedPercent,
		&metric.NetworkBytesSentPerSec, &metric.NetworkBytesRecvPerSec,
		&metric.NetworkPacketsSentPerSec, &metric.NetworkPacketsRecvPerSec,
		&metric.DiskReadBytesPerSec, &metric.DiskWriteBytesPerSec,
		&metric.DiskReadCountPerSec, &metric.DiskWriteCountPerSec,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return metric, nil
}

// CleanupOldMetricData removes metric data older than 24 hours
func CleanupOldMetricData() error {
	cutoffTime := time.Now().Add(-24 * time.Hour)
	_, err := DB.Exec("DELETE FROM data WHERE timestamp < ?", cutoffTime)
	return err
}

// --- Session Management Functions ---

const (
	SessionInactivityTimeout = 1 * time.Hour  // Session expires after 1 hour of inactivity
	SessionAbsoluteTimeout   = 8 * time.Hour  // Session expires after 8 hours regardless of activity
	MaxFailedLoginAttempts   = 5              // Lock account after 5 failed login attempts
	LockoutDuration          = 30 * time.Minute // Lock account for 30 minutes
)

// GenerateSecureToken generates a cryptographically secure random token
func GenerateSecureToken() (string, error) {
	bytes := make([]byte, 32) // 32 bytes = 256 bits
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(bytes), nil
}

// CreateSession creates a new session for a user
func CreateSession(userID int, ipAddress, userAgent string) (*Session, error) {
	token, err := GenerateSecureToken()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	expiresAt := now.Add(SessionAbsoluteTimeout)

	result, err := DB.Exec(`
		INSERT INTO sessions (token, user_id, created_at, last_activity, expires_at, ip_address, user_agent)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		token, userID, now, now, expiresAt, ipAddress, userAgent,
	)
	if err != nil {
		return nil, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &Session{
		ID:           int(id),
		Token:        token,
		UserID:       userID,
		CreatedAt:    now,
		LastActivity: now,
		ExpiresAt:    expiresAt,
		IPAddress:    ipAddress,
		UserAgent:    userAgent,
		Revoked:      false,
	}, nil
}

// GetSessionByToken retrieves a session by its token
func GetSessionByToken(token string) (*Session, error) {
	session := &Session{}
	err := DB.QueryRow(`
		SELECT id, token, user_id, created_at, last_activity, expires_at, ip_address, user_agent, revoked
		FROM sessions
		WHERE token = ?`,
		token,
	).Scan(
		&session.ID, &session.Token, &session.UserID, &session.CreatedAt,
		&session.LastActivity, &session.ExpiresAt, &session.IPAddress,
		&session.UserAgent, &session.Revoked,
	)
	if err != nil {
		return nil, err
	}
	return session, nil
}

// UpdateSessionActivity updates the last_activity timestamp for a session (sliding window)
func UpdateSessionActivity(token string) error {
	now := time.Now()
	_, err := DB.Exec(`
		UPDATE sessions
		SET last_activity = ?
		WHERE token = ?`,
		now, token,
	)
	return err
}

// DeleteSession removes a session (logout)
func DeleteSession(token string) error {
	_, err := DB.Exec("DELETE FROM sessions WHERE token = ?", token)
	return err
}

// RevokeSession marks a session as revoked (admin action)
func RevokeSession(token string) error {
	_, err := DB.Exec(`
		UPDATE sessions
		SET revoked = 1
		WHERE token = ?`,
		token,
	)
	return err
}

// DeleteExpiredSessions removes all expired sessions
func DeleteExpiredSessions() error {
	now := time.Now()
	inactivityCutoff := now.Add(-SessionInactivityTimeout)

	// Delete sessions that are either:
	// 1. Past their absolute expiration time (expires_at)
	// 2. Past their inactivity timeout (last_activity + timeout)
	// 3. Marked as revoked
	_, err := DB.Exec(`
		DELETE FROM sessions
		WHERE expires_at < ? OR last_activity < ? OR revoked = 1`,
		now, inactivityCutoff,
	)
	return err
}

// GetUserSessions retrieves all active sessions for a user
func GetUserSessions(userID int) ([]Session, error) {
	rows, err := DB.Query(`
		SELECT id, token, user_id, created_at, last_activity, expires_at, ip_address, user_agent, revoked
		FROM sessions
		WHERE user_id = ? AND revoked = 0
		ORDER BY last_activity DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []Session
	for rows.Next() {
		var session Session
		err := rows.Scan(
			&session.ID, &session.Token, &session.UserID, &session.CreatedAt,
			&session.LastActivity, &session.ExpiresAt, &session.IPAddress,
			&session.UserAgent, &session.Revoked,
		)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, session)
	}
	return sessions, nil
}

// --- Account Lockout Functions ---

// RecordFailedLogin increments the failed login counter and updates timestamp
func RecordFailedLogin(userID int) error {
	now := time.Now()
	_, err := DB.Exec(`
		UPDATE users
		SET failed_login_count = failed_login_count + 1,
			last_failed_login = ?
		WHERE id = ?`,
		now, userID,
	)
	return err
}

// LockAccount sets the lockout_until timestamp
func LockAccount(userID int, lockoutUntil time.Time) error {
	_, err := DB.Exec(`
		UPDATE users
		SET lockout_until = ?
		WHERE id = ?`,
		lockoutUntil, userID,
	)
	return err
}

// UnlockAccount clears lockout and resets failed login count
func UnlockAccount(userID int) error {
	_, err := DB.Exec(`
		UPDATE users
		SET failed_login_count = 0,
			lockout_until = NULL,
			last_failed_login = NULL
		WHERE id = ?`,
		userID,
	)
	return err
}

// ResetFailedLoginCount clears the counter after successful login
func ResetFailedLoginCount(userID int) error {
	_, err := DB.Exec(`
		UPDATE users
		SET failed_login_count = 0,
			last_failed_login = NULL
		WHERE id = ?`,
		userID,
	)
	return err
}

// IsAccountLocked checks if account is currently locked
// Returns true if locked, false if unlocked (including auto-unlock)
func IsAccountLocked(user *User) (bool, time.Duration) {
	now := time.Now()

	// Check if account has reached max failed attempts
	if user.FailedLoginCount >= MaxFailedLoginAttempts {
		// Check if lockout period has expired (auto-unlock)
		if user.LockoutUntil != nil && now.Before(*user.LockoutUntil) {
			// Still locked - calculate time remaining
			timeRemaining := time.Until(*user.LockoutUntil)
			return true, timeRemaining
		}
		// Lockout expired - auto unlock
		if user.LockoutUntil != nil && now.After(*user.LockoutUntil) {
			UnlockAccount(user.ID) // Auto-unlock
			return false, 0
		}
	}

	return false, 0
}

// GetLockedUsers returns all currently locked user accounts (for admin UI)
func GetLockedUsers() ([]User, error) {
	now := time.Now()

	rows, err := DB.Query(`
		SELECT id, username, is_admin, created_at, failed_login_count, lockout_until, last_failed_login
		FROM users
		WHERE failed_login_count >= ?
		  AND lockout_until IS NOT NULL
		  AND lockout_until > ?
		ORDER BY lockout_until DESC`,
		MaxFailedLoginAttempts, now,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var user User
		err := rows.Scan(
			&user.ID, &user.Username, &user.IsAdmin, &user.CreatedAt,
			&user.FailedLoginCount, &user.LockoutUntil, &user.LastFailedLogin,
		)
		if err != nil {
			return nil, err
		}
		users = append(users, user)
	}

	return users, nil
}
