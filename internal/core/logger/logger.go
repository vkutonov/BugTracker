package logger

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

type Logger struct {
	*zap.Logger

	file *lumberjack.Logger
}

func NewLogger(cfg Config) (*Logger, error) {
	level := zap.NewAtomicLevel()

	if err := level.UnmarshalText([]byte(cfg.Level)); err != nil {
		return nil, fmt.Errorf("parse log level:%w", err)
	}

	consoleCore, err := newConsoleCore(cfg.Environment, level)
	if err != nil {
		return nil, err
	}

	cores := []zapcore.Core{consoleCore}

	var file *lumberjack.Logger

	if cfg.FileEnabled {
		fileCore, writer, err := newFileCore(cfg, level)
		if err != nil {
			return nil, err
		}

		file = writer
		cores = append(cores, fileCore)
	}

	core := zapcore.NewTee(cores...)

	log := zap.New(
		core,
		zap.AddCaller(),
		zap.AddStacktrace(zap.ErrorLevel),
	)

	log = log.With(
		zap.String("service", "bugtracker"),
		zap.String("enironment", cfg.Environment),
	)

	return &Logger{
		Logger: log,
		file:   file,
	}, nil
}

func newConsoleCore(
	enironment string,
	level zapcore.LevelEnabler,
) (zapcore.Core, error) {
	var encoder zapcore.Encoder

	switch enironment {
	case "development":
		cfg := zap.NewDevelopmentEncoderConfig()

		cfg.EncodeTime = zapcore.ISO8601TimeEncoder
		cfg.EncodeLevel = zapcore.CapitalColorLevelEncoder

		encoder = zapcore.NewConsoleEncoder(cfg)

	case "production":
		cfg := zap.NewProductionEncoderConfig()

		cfg.EncodeTime = zapcore.ISO8601TimeEncoder

		encoder = zapcore.NewJSONEncoder(cfg)

	default:
		return nil, fmt.Errorf(
			"unknown logger environment: %s",
			enironment,
		)
	}

	output := zapcore.AddSync(struct{ io.Writer }{os.Stdout})

	return zapcore.NewCore(
		encoder,
		zapcore.Lock(output),
		level,
	), nil
}

func newFileCore(
	cfg Config,
	level zapcore.LevelEnabler,
) (zapcore.Core, *lumberjack.Logger, error) {
	if cfg.MaxSize <= 0 || cfg.MaxAge < 0 || cfg.MaxBackups < 0 {
		return nil, nil, fmt.Errorf("invalid log rotation settings")
	}

	if err := os.MkdirAll(cfg.Folder, 0700); err != nil {
		return nil, nil, fmt.Errorf("create log folder:%w", err)
	}

	writer := &lumberjack.Logger{
		Filename:   filepath.Join(cfg.Folder, "bugtracker.log"),
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	encoder := zapcore.NewJSONEncoder(encoderConfig)

	core := zapcore.NewCore(
		encoder,
		zapcore.AddSync(writer),
		level,
	)

	return core, writer, nil
}

func (l *Logger) Close() error {
	syncErr := l.Sync()

	if l.file != nil {
		return errors.Join(syncErr, l.file.Close())
	}

	return syncErr
}
