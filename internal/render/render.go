// Package render writes specs and lint problems for humans and tools.
package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/dotsem/specstate/internal/spec"
)

// Table writes one "status  pr  number  title" line per spec, without the pr
// column when no spec has one. With a repoURL, each PR number is a terminal
// hyperlink to its pull request.
func Table(w io.Writer, specs []spec.Spec, repoURL string) error {
	var buf bytes.Buffer
	tw := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', tabwriter.DiscardEmptyColumns)
	// a line break or tab in a status would break the one row per spec that linkPRs relies on
	flat := strings.NewReplacer("\n", " ", "\t", " ")
	statuses := make([]string, len(specs))
	for i, s := range specs {
		status := flat.Replace(strings.TrimSpace(s.Status))
		if status == "" {
			status = "?"
		}
		statuses[i] = status
		if _, err := fmt.Fprintf(tw, "%s\t%s\v%s\t%s\n", status, prCell(s.PR, ""), s.Number, s.Title); err != nil {
			return fmt.Errorf("write table: %w", err)
		}
	}
	if err := tw.Flush(); err != nil {
		return fmt.Errorf("write table: %w", err)
	}
	out := buf.String()
	if repoURL != "" {
		out = linkPRs(out, specs, statuses, repoURL)
	}
	if _, err := io.WriteString(w, out); err != nil {
		return fmt.Errorf("write table: %w", err)
	}
	return nil
}

// linkPRs adds the hyperlinks after alignment, because tabwriter would count
// the escape bytes as visible width.
func linkPRs(table string, specs []spec.Spec, statuses []string, repoURL string) string {
	lines := strings.SplitAfter(table, "\n")
	for i, s := range specs {
		cell := prCell(s.PR, "")
		if cell == "" {
			continue
		}
		// search after the status, which may mention the same PR
		at := len(statuses[i]) + strings.Index(lines[i][len(statuses[i]):], cell)
		lines[i] = lines[i][:at] + prCell(s.PR, repoURL) + lines[i][at+len(cell):]
	}
	return strings.Join(lines, "")
}

// prCell formats the PR numbers as "#1, #2", hyperlinked when repoURL is set.
func prCell(prs []string, repoURL string) string {
	cells := make([]string, len(prs))
	for i, pr := range prs {
		cells[i] = "#" + pr
		// only numbers go into a URL, so a spec cannot smuggle in escape codes
		if _, err := strconv.Atoi(pr); err == nil && repoURL != "" {
			cells[i] = "\x1b]8;;" + repoURL + "/pull/" + pr + "\x1b\\" + cells[i] + "\x1b]8;;\x1b\\"
		}
	}
	return strings.Join(cells, ", ")
}

// JSON writes specs as an indented JSON array, "[]" when empty.
func JSON(w io.Writer, specs []spec.Spec) error {
	if specs == nil {
		specs = []spec.Spec{}
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(specs); err != nil {
		return fmt.Errorf("write json: %w", err)
	}
	return nil
}

// Problems writes one "file: message" line per lint problem.
func Problems(w io.Writer, problems []spec.Problem) error {
	for _, p := range problems {
		if _, err := fmt.Fprintf(w, "%s: %s\n", p.File, p.Message); err != nil {
			return fmt.Errorf("write problems: %w", err)
		}
	}
	return nil
}
