package logger

import (
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var (
	globalLogger *zap.Logger
	once         sync.Once
)

// Init 根據環境設置初始化全局日誌器
// env: "production", "development", "local" 等
// debug: 若為 true，使用 debug 級別日誌
func Init(env string, debug bool) *zap.Logger {
	once.Do(func() {
		var config zap.Config

		if env == "production" {
			config = zap.NewProductionConfig()
			config.EncoderConfig.TimeKey = "timestamp"
			config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
		} else {
			config = zap.NewDevelopmentConfig()
			config.EncoderConfig.EncodeLevel = zapcore.CapitalColorLevelEncoder
		}

		if debug {
			config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
		} else {
			config.Level = zap.NewAtomicLevelAt(zap.InfoLevel)
		}

		var err error
		globalLogger, err = config.Build(
			zap.AddCallerSkip(1),
			zap.AddStacktrace(zapcore.ErrorLevel),
		)
		if err != nil {
			panic("初始化日誌器失敗: " + err.Error())
		}
	})

	return globalLogger
}

// New 創建新的日誌器實例，用於依賴注入
// 這是 uber-fx 的構造函數
func New(env string, debug bool) *zap.Logger {
	return Init(env, debug)
}

// GetLogger 返回全局日誌器實例
// 必須先調用 Init，否則返回空操作日誌器
func GetLogger() *zap.Logger {
	if globalLogger == nil {
		return zap.NewNop()
	}
	return globalLogger
}

// Sync 刷新所有緩衝的日誌條目
// 應在應用程序退出前調用
func Sync() error {
	if globalLogger != nil {
		return globalLogger.Sync()
	}
	return nil
}

// Debug 記錄 debug 級別的消息
func Debug(msg string, fields ...zap.Field) {
	GetLogger().Debug(msg, fields...)
}

// Info 記錄 info 級別的消息
func Info(msg string, fields ...zap.Field) {
	GetLogger().Info(msg, fields...)
}

// Warn 記錄 warning 級別的消息
func Warn(msg string, fields ...zap.Field) {
	GetLogger().Warn(msg, fields...)
}

// Error 記錄 error 級別的消息
func Error(msg string, fields ...zap.Field) {
	GetLogger().Error(msg, fields...)
}

// Fatal 記錄 fatal 級別的消息並退出應用程序
func Fatal(msg string, fields ...zap.Field) {
	GetLogger().Fatal(msg, fields...)
	os.Exit(1)
}

// With 創建帶有額外字段的子日誌器
func With(fields ...zap.Field) *zap.Logger {
	return GetLogger().With(fields...)
}

// Named 創建命名的子日誌器
func Named(name string) *zap.Logger {
	return GetLogger().Named(name)
}
