package logger

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"openolah/pkg/config"
)

func NewLogger(cfg *config.Config) (*zap.Logger, error) {
	level, err := zapcore.ParseLevel(cfg.Logging.Level.Root)
	if err != nil {
		level = zapcore.InfoLevel
	}

	encoderConfig := zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	// Use ConsoleEncoder for key=value format
	consoleEncoder := zapcore.NewConsoleEncoder(encoderConfig)

	// Build cores
	var cores []zapcore.Core

	// Console output
	consoleLevel := zap.NewAtomicLevelAt(level)
	consoleWriter := zapcore.Lock(os.Stdout)
	cores = append(cores, zapcore.NewCore(consoleEncoder, consoleWriter, consoleLevel))

	// File output with timestamped filename
	if cfg.Logging.File.Name != "" {
		logFilePath := buildTimestampedLogPath(cfg.Logging.File.Name)
		dir := filepath.Dir(logFilePath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create log directory %s: %w", dir, err)
		}

		file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, fmt.Errorf("failed to open log file %s: %w", logFilePath, err)
		}

		fileWriter := zapcore.Lock(file)
		// Use same console encoder for file — key=value format
		cores = append(cores, zapcore.NewCore(consoleEncoder, fileWriter, consoleLevel))
	}

	core := zapcore.NewTee(cores...)

	development := cfg.Server.Mode == "debug"
	options := []zap.Option{
		zap.AddCaller(),
		zap.AddCallerSkip(1),
	}
	if development {
		options = append(options, zap.Development())
	}

	logger := zap.New(core, options...)

	zap.ReplaceGlobals(logger)
	return logger, nil
}

// buildTimestampedLogPath inserts a timestamp into the log file name.
// Example: data/logs/openolah.log -> data/logs/openolah-2026-04-29T19-10-22.log
func buildTimestampedLogPath(filePath string) string {
	ext := filepath.Ext(filePath)
	base := strings.TrimSuffix(filePath, ext)
	timestamp := time.Now().Format("2006-01-02T15-04-05")
	return fmt.Sprintf("%s-%s%s", base, timestamp, ext)
}
