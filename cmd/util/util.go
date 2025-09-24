package util

import (
	"errors"
	"flag"
	"os"

	"github.com/sirupsen/logrus"
)

func Exit(err error, withUsage bool) {
	logrus.Error(err)
	if withUsage {
		flag.Usage()
	}
	os.Exit(1)
}

func ParseCommand() (string, []string) {
	var args = os.Args
	if len(args) == 1 {
		Exit(errors.New("Must provide commands"), false)
	}
	cmd, args := args[1], args[2:]
	if err := flag.CommandLine.Parse(args); err != nil {
		Exit(err, true)
	}
	return cmd, args
}
