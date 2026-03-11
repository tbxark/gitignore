package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/tbxark/gitignore/internal/gi"
)

var version = "dev"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gi", flag.ContinueOnError)
	flags.SetOutput(stderr)

	showTags := flags.Bool("tags", false, "list supported tags")
	showVersion := flags.Bool("version", false, "print version")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: gi [--tags] [--version] tag[,tag...]")
	}

	if err := flags.Parse(args); err != nil {
		return 2
	}

	if *showTags {
		for _, tag := range gi.ListTags() {
			fmt.Fprintln(stdout, tag)
		}
		return 0
	}

	if *showVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}

	tags := gi.ParseTags(flags.Args())
	if len(tags) == 0 {
		flags.Usage()
		return 1
	}

	content, err := gi.Generate(tags)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	_, _ = io.WriteString(stdout, content)
	return 0
}
