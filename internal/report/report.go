// Package report renders dependency records as a table or JSON.
package report

import (
	"encoding/json"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/ladmalachin/sysdeps-report/internal/sysdeps"
)

// WriteText prints one row per dependency.
func WriteText(w io.Writer, deps []sysdeps.Dependency) error {
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "BINARY\tLIBRARY\tSTATUS")
	for _, dep := range deps {
		status := "ok"
		if dep.Missing {
			status = "missing"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", dep.Binary, dep.Library, status)
	}
	return tw.Flush()
}

// WriteJSON prints the dependency slice as indented JSON.
func WriteJSON(w io.Writer, deps []sysdeps.Dependency) error {
	if deps == nil {
		deps = []sysdeps.Dependency{}
	}
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(deps)
}
