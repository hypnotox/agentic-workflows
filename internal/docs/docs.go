// Package docs provides the adopter guides embedded in the AWF binary.
package docs

import (
	"embed"
	"slices"
)

//go:embed *.md
var pages embed.FS

// Guide describes one named page for command discovery.
type Guide struct {
	Name    string
	Summary string
}

// Guides returns the named pages in CLI help order.
func Guides() []Guide {
	return []Guide{
		{"integration", "Install, update, and repair AWF"},
		{"migrate", "Convert older installations and scripts"},
		{"knowledge", "Write and validate Markdown under docs/"},
		{"agents", "Write repository instructions for agents"},
		{"topics", "Route repository paths to project knowledge"},
		{"effort", "Save context, resume work, and use worktrees"},
		{"changes", "Define changes, specifications, and plans"},
		{"adr", "Record and maintain decisions"},
		{"completion", "Verify, review, commit, and integrate work"},
	}
}

// Names lists the named guides in CLI help order. The overview is unnamed.
func Names() []string {
	guides := Guides()
	names := make([]string, len(guides))
	for i, guide := range guides {
		names[i] = guide.Name
	}
	return names
}

// Page returns one named documentation page. The empty name selects the overview.
func Page(name string) ([]byte, bool) {
	if name == "" {
		name = "overview"
	} else if !slices.Contains(Names(), name) {
		return nil, false
	}
	body, err := pages.ReadFile(name + ".md")
	if err != nil {
		panic(err)
	}
	return body, true
}
