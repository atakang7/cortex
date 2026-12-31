package ui

// Small text formatters shared by the update loop and the view.

import (
	"fmt"
	"path/filepath"
	"strings"
)

// isPrunerErr reports whether err came from a curator pass. Pruning is an
// optimisation, so its failure never interrupts the turn — but it is still
// reported as a quiet notice rather than dropped, so the user can tell the
// curator ran and what went wrong instead of guessing whether it exists.
func isPrunerErr(err error) bool {
	return err != nil && strings.HasPrefix(err.Error(), "pruner:")
}

// errorText renders a mid-turn runtime error.
func errorText(err error, text string) string {
	if err == nil {
		return text
	}

	message := err.Error()
	if text != "" {
		return text + ": " + message
	}

	return message
}

// compactCount renders a token count the way a status line wants it.
func compactCount(n int) string {
	if n < 1000 {
		return fmt.Sprintf("%d", n)
	}

	return fmt.Sprintf("%.1fk", float64(n)/1000)
}

// cwdLabel is the working directory shortened to something that fits a status
// line: the last two path segments.
func cwdLabel(path string) string {
	if path == "" {
		return ""
	}

	parent, leaf := filepath.Split(filepath.Clean(path))
	if parent == "" || parent == string(filepath.Separator) {
		return leaf
	}

	return filepath.Base(filepath.Clean(parent)) + string(filepath.Separator) + leaf
}
