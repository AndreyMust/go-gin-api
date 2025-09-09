package logger

import (
	"go.uber.org/zap"
)

// Logger — интерфейс для гибкости
type Logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, err error, fields ...interface{})
}

// ZapLogger — реализация на базе zap
type ZapLogger struct {
	logger *zap.SugaredLogger
}

func NewZapLogger() (*ZapLogger, error) {
	log, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}
	return &ZapLogger{logger: log.Sugar()}, nil
}

func (l *ZapLogger) Info(msg string, fields ...interface{}) {
	l.logger.Infow(msg, fields...)
}

func (l *ZapLogger) Error(msg string, err error, fields ...interface{}) {
	l.logger.Errorw(msg, append(fields, "error", err)...)
}
