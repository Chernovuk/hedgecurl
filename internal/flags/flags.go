package flags

import (
	"flag"
	"fmt"
	"io"
	"time"
)

type Timeout time.Duration

func (t *Timeout) String() string {
	return time.Duration(*t).String()
}

func (t *Timeout) Set(val string) error {
	val += "s"
	tVal, err := time.ParseDuration(val)
	if err != nil {
		return fmt.Errorf("wrong timeout value: %v", err)
	}
	*t = Timeout(tVal)

	return nil
}

var (
	TimeoutFlag Timeout = Timeout(15 * time.Second)
	HelpFlag    bool
)

const (
	defaultTimeout = 15 * time.Second
	timeoutUsage   = "sets timeout for all HTTP requests in seconds"

	helpUsage = "prints out usage details of hedgecurl programme"
)

func Init() {
	flag.Var(
		&TimeoutFlag,
		"timeout",
		timeoutUsage,
	)
	flag.Var(
		&TimeoutFlag,
		"t",
		timeoutUsage,
	)

	flag.BoolVar(&HelpFlag, "help", false, helpUsage)
	flag.BoolVar(&HelpFlag, "h", false, helpUsage)
}

func ShowHelpMessage(w io.Writer) error {
	if _, err := io.WriteString(w, "this is help\n"); err != nil {
		return fmt.Errorf("writing to %v: %v", w, err)
	}
	return nil
}
