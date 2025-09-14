package utils

import (
	"fmt"
	"log"
	"os"
	"time"
)

type LogLevel int

const (
	DEBUG LogLevel = iota
	INFO
	WARN
	ERROR
)

type Logger struct {
	level LogLevel
}

var AppLogger *Logger

func init() {
	AppLogger = NewLogger()

	// Set log level from environment
	logLevel := os.Getenv("LOG_LEVEL")
	switch logLevel {
	case "DEBUG":
		AppLogger.SetLevel(DEBUG)
	case "INFO":
		AppLogger.SetLevel(INFO)
	case "WARN":
		AppLogger.SetLevel(WARN)
	case "ERROR":
		AppLogger.SetLevel(ERROR)
	default:
		AppLogger.SetLevel(INFO) // Default to INFO
	}
}

func NewLogger() *Logger {
	return &Logger{
		level: INFO, // Default log level
	}
}

func (l *Logger) SetLevel(level LogLevel) {
	l.level = level
}

func (l *Logger) log(level LogLevel, message string, args ...interface{}) {
	if level < l.level {
		return
	}

	levelStr := ""
	switch level {
	case DEBUG:
		levelStr = "DEBUG"
	case INFO:
		levelStr = "INFO"
	case WARN:
		levelStr = "WARN"
	case ERROR:
		levelStr = "ERROR"
	}

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logMessage := fmt.Sprintf(message, args...)

	log.Printf("[%s] %s - %s", timestamp, levelStr, logMessage)
}

func (l *Logger) Debug(message string, args ...interface{}) {
	l.log(DEBUG, message, args...)
}

func (l *Logger) Info(message string, args ...interface{}) {
	l.log(INFO, message, args...)
}

func (l *Logger) Warn(message string, args ...interface{}) {
	l.log(WARN, message, args...)
}

func (l *Logger) Error(message string, args ...interface{}) {
	l.log(ERROR, message, args...)
}

func (l *Logger) Fatal(message string, args ...interface{}) {
	l.log(ERROR, message, args...)
	os.Exit(1)
}

// Convenience functions
func Debug(message string, args ...interface{}) {
	AppLogger.Debug(message, args...)
}

func Info(message string, args ...interface{}) {
	AppLogger.Info(message, args...)
}

func Warn(message string, args ...interface{}) {
	AppLogger.Warn(message, args...)
}

func Error(message string, args ...interface{}) {
	AppLogger.Error(message, args...)
}

func Fatal(message string, args ...interface{}) {
	AppLogger.Fatal(message, args...)
}
