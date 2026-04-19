package logger

import (
	"os"
	"path/filepath"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"openolah/pkg/config"
)

func NewLogger(cfg *config.Config) (*zap.Logger, error) {
	var zapConfig zap.Config
	
	if cfg.Server.Mode == "debug" {
		zapConfig = zap.NewDevelopmentConfig()
	} else {
		zapConfig = zap.NewProductionConfig()
	}

	level, err := zapcore.ParseLevel(cfg.Logging.Level.Root)
	if err == nil {
		zapConfig.Level = zap.NewAtomicLevelAt(level)
	}

	zapConfig.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	logDir := "data/logs"
	if cfg.Logging.File.Name != "" {
		logDir = filepath.Dir(cfg.Logging.File.Name)
	}
	
	absLogDir, err := filepath.Abs(logDir)
	if err != nil {
		absLogDir = logDir
	}
	
	if err := os.MkdirAll(absLogDir, 0755); err != nil {
		return nil, err
	}

	logFileName := time.Now().Format("2006-01-02_15-04-05") + ".log"
	logFilePath := filepath.Join(absLogDir, logFileName)

	logFile, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, err
	}

	consoleEncoder := zapcore.NewConsoleEncoder(zapConfig.EncoderConfig)
	fileEncoder := zapcore.NewJSONEncoder(zapConfig.EncoderConfig)

	consoleCore := zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), zapConfig.Level)
	fileCore := zapcore.NewCore(fileEncoder, zapcore.AddSync(logFile), zapConfig.Level)

	core := zapcore.NewTee(consoleCore, fileCore)
	logger := zap.New(core, zap.AddCaller())

	zap.ReplaceGlobals(logger)
	
	logger.Info("Logger initialized", zap.String("log_file", logFilePath))
	
	return logger, nil
}
