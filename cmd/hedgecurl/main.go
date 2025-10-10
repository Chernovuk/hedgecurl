package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"time"

	"github.com/Chernovuk/hedgecurl/internal/app"
	"github.com/Chernovuk/hedgecurl/internal/flags"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	out := os.Stdout

	app := app.Setup(logger, out)
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(flags.TimeoutFlag))
	defer cancel()
	if len(flag.Args()) == 0 {
		msg := "at least one url should be provided"
		writeTrouble(out, logger, msg)
		return
	}

	err := app.Start(ctx, flag.Args())
	if err != nil {
		logMsg := fmt.Sprintf("operation of hedgecurl: %v", err)
		if errors.Is(err, context.DeadlineExceeded) {
			logger.Warn(logMsg)
		} else {
			logger.Error(logMsg)
		}

		msg := fmt.Sprintf("%s failed to wield successful result due to: %v", os.Args[0], err)
		writeTrouble(out, logger, msg)
	}
}

func writeTrouble(w io.Writer, logger *slog.Logger, msg string) {
	_, err := io.WriteString(w, msg)
	if err != nil {
		logMsg := fmt.Sprintf("writing to %v: %v", w, err)
		logger.Error(logMsg)
	}
}
