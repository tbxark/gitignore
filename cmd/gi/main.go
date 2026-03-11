package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/tbxark/gitignore/assets"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("gi", flag.ContinueOnError)
	flags.SetOutput(stderr)

	showTags := flags.Bool("tags", false, "list supported tags")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: gi [--tags] tag[,tag...]")
	}

	if err := flags.Parse(args); err != nil {
		return 2
	}

	if *showTags {
		for _, tag := range assets.ListTags() {
			fmt.Fprintln(stdout, tag)
		}
		return 0
	}

	tags := parseTags(flags.Args())
	if len(tags) == 0 {
		flags.Usage()
		return 1
	}

	templates, err := assets.Resolve(tags)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	_, _ = io.WriteString(stdout, mergeContents(templates))
	return 0
}

func parseTags(args []string) []string {
	tags := make([]string, 0, len(args))
	for _, arg := range args {
		for _, part := range strings.Split(arg, ",") {
			part = strings.TrimSpace(part)
			if part == "" {
				continue
			}
			tags = append(tags, part)
		}
	}
	return tags
}

func mergeContents(templates []assets.Template) string {
	var builder strings.Builder
	for index, template := range templates {
		if index > 0 && !strings.HasSuffix(builder.String(), "\n") {
			builder.WriteByte('\n')
		}
		if index > 0 {
			builder.WriteByte('\n')
		}
		builder.WriteString(template.Contents)
		if !strings.HasSuffix(template.Contents, "\n") {
			builder.WriteByte('\n')
		}
	}
	return builder.String()
}
