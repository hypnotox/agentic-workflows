// Package docs provides the adopter guides embedded in the AWF binary.
package docs

import (
	"embed"
	"slices"
)

//go:embed *.md
var pages embed.FS

// Names lists the named guides in CLI help order. The overview is unnamed.
func Names() []string {
	return []string{"integration", "migrate", "knowledge", "agents", "topics", "effort", "changes", "adr", "completion"}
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
