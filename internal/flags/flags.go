package flags

import (
	"flag"
	"time"
)

var (
	TimeoutFlag time.Duration
	HelpFlag    bool
)

const (
	defaultTimeout = 15 * time.Second
	timeoutUsage   = "sets timeout for all HTTP requests in seconds"

	helpUsage = "prints out usage details of hedgecurl programme"
)

func Init() {
	flag.DurationVar(
		&TimeoutFlag,
		"timeout",
		defaultTimeout,
		timeoutUsage,
	)
	flag.DurationVar(
		&TimeoutFlag,
		"t",
		defaultTimeout,
		timeoutUsage,
	)

	flag.BoolVar(&HelpFlag, "help", false, helpUsage)
	flag.BoolVar(&HelpFlag, "h", false, helpUsage)
}
