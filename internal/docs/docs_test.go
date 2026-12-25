package docs

import (
	"fmt"
	"regexp"
	"testing"
)

var (
	cliRoutePattern   = regexp.MustCompile("`(?:(?:\\./|/path/to/new/)?awf )?docs ([a-z]+)`")
	skillRoutePattern = regexp.MustCompile("`awf-([a-z-]+)`")
	workflowSkills    = map[string]bool{
		"topics":     true,
		"effort":     true,
		"changes":    true,
		"adr":        true,
		"completion": true,
	}
)

func checkGuideReferences(name string, body []byte) []string {
	var problems []string
	for _, match := range cliRoutePattern.FindAllSubmatch(body, -1) {
		target := string(match[1])
		if _, ok := Page(target); !ok {
			problems = append(problems, fmt.Sprintf("%s references unavailable CLI page %s", name, target))
			continue
		}
		if workflowSkills[target] {
			problems = append(problems, fmt.Sprintf("%s references workflow %s via CLI docs instead of skill awf-%s", name, target, target))
		}
	}
	for _, match := range skillRoutePattern.FindAllSubmatch(body, -1) {
		target := string(match[1])
		if !workflowSkills[target] {
			problems = append(problems, fmt.Sprintf("%s references unavailable workflow skill awf-%s", name, target))
		}
	}
	return problems
}

func TestGuidesReferenceAvailableSkillsAndCLIPages(t *testing.T) {
	// Workflow skills are cited as `awf-<skill>` so agents treat native skills
	// as the entrypoint; CLI-only guides are cited as `awf docs <page>`.
	for _, name := range append(Names(), "") {
		body, ok := Page(name)
		if !ok || len(body) == 0 {
			t.Fatalf("empty page %q", name)
		}
		for _, problem := range checkGuideReferences(name, body) {
			t.Error(problem)
		}
	}
	for _, invalid := range [][]byte{
		[]byte("See `awf docs unknown`."),
		[]byte("See `./awf docs topics`."),
		[]byte("Load `awf-knowledge`."),
	} {
		if len(checkGuideReferences("fixture", invalid)) != 1 {
			t.Errorf("expected one reference problem for %q", invalid)
		}
	}
	for _, name := range []string{"unknown", "overview"} {
		if _, ok := Page(name); ok {
			t.Errorf("unexpected named page %q", name)
		}
	}
}
