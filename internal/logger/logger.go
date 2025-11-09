package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// LogLevel represents the severity level of a log message
type LogLevel int

const (
	LevelInfo LogLevel = iota
	LevelWarn
	LevelError
)

// Logger is a custom logger that supports file and console output
type Logger struct {
	infoLog  *log.Logger
	warnLog  *log.Logger
	errorLog *log.Logger
	logDir   string
	maxSize  int64
	maxFiles int
	mu       sync.Mutex
}

// LogConfig holds logging configuration
type LogConfig struct {
	Enabled   bool   `yaml:"enabled"`
	Directory string `yaml:"directory"`
	MaxSize   int64  `yaml:"max_size_mb"` // Maximum size in MB per log file
	MaxFiles  int    `yaml:"max_files"`   // Maximum number of log files to keep
	Console   bool   `yaml:"console"`     // Also log to console
	Level     string `yaml:"level"`       // info, warn, error
}

// New creates a new logger
func New(config LogConfig) (*Logger, error) {
	logger := &Logger{
		logDir:   config.Directory,
		maxSize:  config.MaxSize * 1024 * 1024, // Convert MB to bytes
		maxFiles: config.MaxFiles,
	}

	// Create log directory if it doesn't exist
	if config.Enabled {
		if err := os.MkdirAll(config.Directory, 0755); err != nil {
			return nil, fmt.Errorf("failed to create log directory: %w", err)
		}

		// Create log files
		infoFile, err := os.OpenFile(
			filepath.Join(config.Directory, "info.log"),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0644,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create info log file: %w", err)
		}

		warnFile, err := os.OpenFile(
			filepath.Join(config.Directory, "warn.log"),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0644,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create warn log file: %w", err)
		}

		errorFile, err := os.OpenFile(
			filepath.Join(config.Directory, "error.log"),
			os.O_CREATE|os.O_WRONLY|os.O_APPEND,
			0644,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to create error log file: %w", err)
		}

		// Create multi-writer for console if enabled
		var infoWriter io.Writer = infoFile
		var warnWriter io.Writer = warnFile
		var errorWriter io.Writer = errorFile

		if config.Console {
			infoWriter = io.MultiWriter(infoFile, os.Stdout)
			warnWriter = io.MultiWriter(warnFile, os.Stderr)
			errorWriter = io.MultiWriter(errorFile, os.Stderr)
		}

		// Initialize loggers with timestamps
		logger.infoLog = log.New(infoWriter, "INFO ", log.Ldate|log.Ltime|log.Lshortfile)
		logger.warnLog = log.New(warnWriter, "WARN ", log.Ldate|log.Ltime|log.Lshortfile)
		logger.errorLog = log.New(errorWriter, "ERROR ", log.Ldate|log.Ltime|log.Lshortfile)

		// Perform initial rotation check
		logger.rotateIfNeeded("info.log")
		logger.rotateIfNeeded("warn.log")
		logger.rotateIfNeeded("error.log")
	} else {
		// If logging is disabled, use discard
		logger.infoLog = log.New(io.Discard, "INFO ", log.Ldate|log.Ltime|log.Lshortfile)
		logger.warnLog = log.New(io.Discard, "WARN ", log.Ldate|log.Ltime|log.Lshortfile)
		logger.errorLog = log.New(io.Discard, "ERROR ", log.Ldate|log.Ltime|log.Lshortfile)
	}

	return logger, nil
}

// Info logs an info level message
func (l *Logger) Info(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.infoLog.Println(msg)
	l.rotateIfNeeded("info.log")
}

// Infof formats and logs an info level message
func (l *Logger) Infof(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.infoLog.Printf(format+"\n", args...)
	l.rotateIfNeeded("info.log")
}

// Warn logs a warn level message
func (l *Logger) Warn(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warnLog.Println(msg)
	l.rotateIfNeeded("warn.log")
}

// Warnf formats and logs a warn level message
func (l *Logger) Warnf(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.warnLog.Printf(format+"\n", args...)
	l.rotateIfNeeded("warn.log")
}

// Error logs an error level message
func (l *Logger) Error(msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errorLog.Println(msg)
	l.rotateIfNeeded("error.log")
}

// Errorf formats and logs an error level message
func (l *Logger) Errorf(format string, args ...interface{}) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.errorLog.Printf(format+"\n", args...)
	l.rotateIfNeeded("error.log")
}

// LogWebhook logs webhook request data
func (l *Logger) LogWebhook(webhookData string, pageID string, action string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")

	l.infoLog.Printf("=== Webhook Received ===\nTimestamp: %s\nPageID: %s\nAction: %s\nData: %s\n=====================\n",
		timestamp, pageID, action, webhookData)
	l.rotateIfNeeded("info.log")
}

// GetLevel returns the log level from string
func GetLevel(levelStr string) LogLevel {
	switch strings.ToLower(levelStr) {
	case "error":
		return LevelError
	case "warn":
		return LevelWarn
	case "info":
	default:
	}
	return LevelInfo
}

// rotateIfNeeded checks if a log file needs rotation and rotates it
func (l *Logger) rotateIfNeeded(filename string) {
	if l.maxSize == 0 {
		return
	}

	logPath := filepath.Join(l.logDir, filename)
	fileInfo, err := os.Stat(logPath)
	if err != nil {
		return
	}

	// Check if file size exceeds max size
	if fileInfo.Size() >= l.maxSize {
		l.rotate(logPath)
	}
}

// rotate performs log rotation
func (l *Logger) rotate(logPath string) {
	// Remove oldest file if we have too many
	oldestFile := fmt.Sprintf("%s.%d", logPath, l.maxFiles-1)
	if _, err := os.Stat(oldestFile); err == nil {
		os.Remove(oldestFile)
	}

	// Rotate existing files (n-1 becomes n, ..., 1 becomes 2)
	for i := l.maxFiles - 2; i >= 1; i-- {
		oldPath := fmt.Sprintf("%s.%d", logPath, i)
		newPath := fmt.Sprintf("%s.%d", logPath, i+1)
		if _, err := os.Stat(oldPath); err == nil {
			os.Rename(oldPath, newPath)
		}
	}

	// Rotate current log file
	newPath := logPath + ".1"
	os.Rename(logPath, newPath)
}
