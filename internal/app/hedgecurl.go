package app

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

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

func (a *App) Start(ctx context.Context, urls []string) error {
	if flags.HelpFlag {
		if err := showHelp(a.out); err != nil {
			a.logger.Error(err.Error())
			return fmt.Errorf("%v", err)
		}
		return nil
	}

	responses := make(chan *response, len(urls))

	n := len(urls)
	for _, url := range urls {
		go func(url string) {
			responses <- requestURL(ctx, url)
		}(url)
	}

	for {
		select {
		case <-ctx.Done():
			a.logger.Warn("timeout exceeded")
			return fmt.Errorf("%w", ctx.Err())
		case resp := <-responses:
			n--
			if resp.err != nil {
				msg := fmt.Sprintf("request to %s finished with an error %v: ", resp.resp.Request.URL, resp.err)
				a.logger.Warn(msg)
				continue
			}
			if resp.resp.StatusCode != http.StatusOK {
				msg := fmt.Sprintf("failed request to %s: %v", resp.resp.Request.URL, resp.resp.Status)
				a.logger.Info(msg)
				continue
			}

			if err := printResult(resp, a.out); err != nil {
				a.logger.Error("printing result: " + err.Error())
				return fmt.Errorf("printing result: %v", err)
			}
			return nil
		default:
			if n == 0 {
				_, err := io.WriteString(a.out,
					"no valid answer from any of the requested urls\n",
				)
				if err != nil {
					a.logger.Error(err.Error())
					return fmt.Errorf("format string")
				}
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func showHelp(w io.Writer) error {
	if err := flags.ShowHelpMessage(w); err != nil {
		return fmt.Errorf("showing help: %v", err)
	}
	return nil
}
