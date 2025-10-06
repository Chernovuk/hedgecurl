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
	helpMsg := `
	This is a hedgecurl programme, used to asinchroniously access
	websites specified as arguments to the programme in command line.
	Example: ./hedgecurl https://go.dev/tour/welcome/1 https://en.wikipedia.org/wiki/Hash_table
	Prints out response body only of the url that responded first.
	If you would like to set up timeout for all of the requests, use -t, --timeout flag.
	Example: ./hedgecurl -t 5 https://go.dev/tour/welcome/1
	Timeout will be set to 5 seconds.
	To print out this help message, use -h, --help flag.
	Note: All flags should be specified before url arguments.
	`
	if _, err := io.WriteString(w, helpMsg); err != nil {
		return fmt.Errorf("writing to %v: %v", w, err)
	}
	return nil
}
