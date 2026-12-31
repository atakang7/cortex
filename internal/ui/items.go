package ui

// List rows for the model and session pickers.

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"

	"github.com/atakang7/axon/v2"
)

type modelItem struct {
	provider string
	model    string
	// label replaces the title of a row that is not a model, such as "use
	// the main model"; its model is empty.
	label string
}

func (i modelItem) Title() string {
	if i.label != "" {
		return i.label
	}
	return i.model
}

func (i modelItem) Description() string { return i.provider }

func (i modelItem) FilterValue() string { return i.provider + "/" + i.model + i.label }

// sessionItem is one row in the session switcher list.
type sessionItem struct {
	meta axon.SessionMeta
}

func (i sessionItem) Title() string {
	label := i.meta.Title
	if label == "" {
		label = i.meta.ID
	}
	if i.meta.Current {
		return "● " + label
	}
	return label
}

// Description shows the session id, working directory, turn count and age, so
// a user can tell sessions apart even when their titles overlap.
func (i sessionItem) Description() string {
	dir := i.meta.Cwd
	if dir == "" {
		dir = "(no cwd)"
	}

	parts := []string{i.meta.ID, dir}
	if i.meta.Turn > 0 {
		parts = append(parts, fmt.Sprintf("turn %d", i.meta.Turn))
	}
	if !i.meta.StartedAt.IsZero() {
		parts = append(parts, humanAge(i.meta.StartedAt))
	}
	if i.meta.Current {
		parts = append(parts, "current")
	}

	return strings.Join(parts, " · ")
}

func (i sessionItem) FilterValue() string { return i.meta.ID + " " + i.meta.Cwd }

// humanAge renders a coarse "x ago" label for a timestamp, in minutes or
// hours — enough to sort a switcher mentally without a full date.
func humanAge(t time.Time) string {
	d := time.Since(t).Round(time.Minute)
	switch {
	case d <= 0:
		return "now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// buildSessionItems lists saved sessions as picker rows, marking the one the
// agent is currently running as Current so the switcher can show it distinctly.
func buildSessionItems(agent *axon.Agent) []list.Item {
	metas := axon.ListSessions(agent.SessionsDir(), agent.SessionPath())
	items := make([]list.Item, 0, len(metas))
	for _, meta := range metas {
		items = append(items, sessionItem{meta: meta})
	}
	return items
}
