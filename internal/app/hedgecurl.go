package app

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"

	"github.com/Chernovuk/hedgecurl/internal/flags"
)

type App struct {
	logger *slog.Logger
	out    io.Writer
}

func Setup(log *slog.Logger, w io.Writer) *App {
	flags.Init()
	flag.Parse()

	return &App{
		logger: log,
		out:    w,
	}
}

func (a *App) Start(ctx context.Context, urls []string) {
	if flags.HelpFlag {
		if err := showHelp(a.out); err != nil {
			a.logger.Error(err.Error())
		}
		return
	}
}

func showHelp(w io.Writer) error {
	if err := flags.ShowHelpMessage(w); err != nil {
		return fmt.Errorf("showing help: %v", err)
	}
	return nil
}
