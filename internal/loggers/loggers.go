package loggers

import (
	"fmt"
	"log/slog"
	"os"
)

// loggerforauth
func AuthLogger() *slog.Logger {
	opts := &slog.HandlerOptions{
		Level:     slog.LevelDebug,
		AddSource: true,
	}
	logger := slog.New(slog.NewTextHandler(os.Stderr, opts))
	return logger
}

func InfoLogger() *slog.Logger {
	logFile, err := os.OpenFile("genericLog.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		fmt.Println("Unable to open the generic log file.")
	}
	opts := &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}
	logger := slog.New(slog.NewTextHandler(logFile, opts))
	return logger
}

func ActivityLogger() *slog.Logger {
	logFile, err := os.OpenFile("Activitylog.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)

	if err != nil {
		fmt.Println("Unable to opent the actiivity log file.")
	}
	opts := &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}
	logger := slog.New(slog.NewTextHandler(logFile, opts))
	return logger
}

func RequestLogger() *slog.Logger {
	logFile, err := os.OpenFile("requests.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		fmt.Println("Unable to opent the actiivity log file.")
	}
	opts := &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}
	logger := slog.New(slog.NewTextHandler(logFile, opts))
	return logger
}
