package utils

import (
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

// SetupLogRotation 设置日志轮转（简单版本）
func SetupLogRotation(logFile string) error {
	// 确保日志目录存在
	logDir := filepath.Dir(logFile)
	if err := os.MkdirAll(logDir, 0755); err != nil {
		return err
	}

	// 检查是否需要轮转日志文件
	if _, err := os.Stat(logFile); err == nil {
		// 文件存在，检查大小
		if info, err := os.Stat(logFile); err == nil {
			// 如果文件大于10MB，进行轮转
			if info.Size() > 10*1024*1024 {
				backupFile := logFile + "." + time.Now().Format("20060102-150405")
				if err := os.Rename(logFile, backupFile); err != nil {
					return err
				}
				logrus.WithField("backup_file", backupFile).Info("日志文件已轮转")
			}
		}
	}

	return nil
}

// LogLevelFromString 从字符串解析日志级别
func LogLevelFromString(level string) logrus.Level {
	switch level {
	case "debug":
		return logrus.DebugLevel
	case "info":
		return logrus.InfoLevel
	case "warn", "warning":
		return logrus.WarnLevel
	case "error":
		return logrus.ErrorLevel
	case "fatal":
		return logrus.FatalLevel
	case "panic":
		return logrus.PanicLevel
	default:
		return logrus.InfoLevel
	}
}