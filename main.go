// Command sysdeps reports the shared libraries linked by ELF binaries.
package main

import (
	"bufio"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/ladmalachin/sysdeps-report/internal/report"
	"github.com/ladmalachin/sysdeps-report/internal/sysdeps"
)

var errMissing = errors.New("missing shared libraries detected")

func main() {
	code, err := run(os.Args[1:], os.Stdin, os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, "sysdeps:", err)
	}
	os.Exit(code)
}

func run(args []string, stdin io.Reader, stdout io.Writer) (int, error) {
	flags := flag.NewFlagSet("sysdeps", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	missingOnly := flags.Bool("missing-only", false, "report only unresolved libraries")
	asJSON := flags.Bool("json", false, "emit JSON instead of a table")
	search := flags.String("search", "/lib:/usr/lib", "colon separated library directories")
	listPath := flags.String("list", "", "file with one binary path per line")
	if err := flags.Parse(args); err != nil {
		return 1, err
	}

	paths := flags.Args()
	if *listPath != "" {
		listed, err := readLines(*listPath)
		if err != nil {
			return 1, err
		}
		paths = append(paths, listed...)
	}
	if len(paths) == 0 {
		scanned, err := scanLines(stdin)
		if err != nil {
			return 1, err
		}
		paths = append(paths, scanned...)
	}
	if len(paths) == 0 {
		return 1, errors.New("no binaries supplied")
	}

	deps, err := sysdeps.Collect(paths, sysdeps.Options{
		SearchPaths: splitColon(*search),
		MissingOnly: *missingOnly,
	})
	if err != nil {
		return 1, err
	}
	if *asJSON {
		err = report.WriteJSON(stdout, deps)
	} else {
		err = report.WriteText(stdout, deps)
	}
	if err != nil {
		return 1, err
	}
	for _, dep := range deps {
		if dep.Missing {
			return 2, errMissing
		}
	}
	return 0, nil
}

func splitColon(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ":") {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return scanLines(file)
}

func scanLines(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	var out []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		out = append(out, line)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return out, nil
}
