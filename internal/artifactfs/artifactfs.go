// Package artifactfs creates author-owned change documents, ADRs, and topics.
package artifactfs

import (
	"bytes"
	"embed"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"

	"github.com/hypnotox/agentic-workflows/internal/knowledge"
	"github.com/hypnotox/agentic-workflows/internal/projector"
	"github.com/hypnotox/agentic-workflows/internal/repofs"
)

//go:embed templates/*.md
var starterFiles embed.FS

var starterTemplates = template.Must(template.New("starters").Funcs(template.FuncMap{
	"quote": strconv.Quote,
}).ParseFS(starterFiles, "templates/*.md"))

type starterData struct {
	Name        string
	Description string
	Selectors   []string
}

// NewIntent creates a tracked change intent scaffold.
func NewIntent(root, slug string) (string, error) {
	return newChangeDocument(root, slug, "intent")
}

// NewSpec creates a tracked change specification scaffold.
func NewSpec(root, slug string) (string, error) {
	return newChangeDocument(root, slug, "spec")
}

// NewPlan creates a tracked implementation plan scaffold.
func NewPlan(root, slug string) (string, error) {
	if err := validateConceptName(slug); err != nil {
		return "", err
	}
	if err := repofs.ValidateSlug("plan slug", slug); err != nil {
		return "", err
	}
	body, err := renderStarter("plan", starterData{Name: slug})
	if err != nil {
		return "", err
	}
	relative := filepath.Join("docs", "plans", slug+".md")
	return create(root, relative, "plan", slug, body)
}

func newChangeDocument(root, slug, kind string) (string, error) {
	if err := repofs.ValidateSlug(kind+" slug", slug); err != nil {
		return "", err
	}
	body, err := renderStarter(kind, starterData{Name: slug})
	if err != nil {
		return "", err
	}
	relative := filepath.Join("docs", "changes", slug, kind+".md")
	return create(root, relative, kind, slug, body)
}

// NewADR creates a tracked architecture decision record scaffold.
func NewADR(root, slug string) (string, error) {
	if err := validateConceptName(slug); err != nil {
		return "", err
	}
	if err := repofs.ValidateSlug("decision slug", slug); err != nil {
		return "", err
	}
	body, err := renderStarter("adr", starterData{Name: slug})
	if err != nil {
		return "", err
	}
	relative := filepath.Join("docs", "decisions", slug+".md")
	return create(root, relative, "decision record", slug, body)
}

// NewTopic creates a path-routed topic source with the supplied selectors.
func NewTopic(root, id string, selectors []string) (string, error) {
	if err := validateTopicID(id); err != nil {
		return "", err
	}
	if _, _, err := projector.NormalizeTopicPatterns(selectors); err != nil {
		return "", err
	}
	body, err := renderStarter("topic", starterData{Name: id, Selectors: selectors})
	if err != nil {
		return "", err
	}

	relative := filepath.Join(filepath.FromSlash(projector.TopicsPath), filepath.FromSlash(id)+".md")
	if err := checkTopicIDAvailable(root, filepath.Dir(relative), id); err != nil {
		return "", err
	}
	return create(root, relative, "topic", id, body)
}

// Exclusive creation protects the exact filename. Check the same directory
// for other spellings of the extension without loading unrelated topics.
func checkTopicIDAvailable(root, directory, id string) error {
	if err := repofs.CheckDir(root, directory); err != nil {
		return err
	}
	entries, err := os.ReadDir(filepath.Join(root, directory))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("inspect topic directory %s: %w", directory, err)
	}
	for _, entry := range entries {
		if name, ok := projector.TopicID(entry.Name()); ok && !entry.IsDir() && name == path.Base(id) {
			existing := filepath.Join(directory, entry.Name())
			return fmt.Errorf("topic %q already exists at %s; edit that file or choose another name", id, filepath.ToSlash(existing))
		}
	}
	return nil
}

func create(root, relative, kind, name, body string) (string, error) {
	filename := filepath.Join(root, relative)
	if err := repofs.EnsureDir(root, filepath.Dir(relative)); err != nil {
		return "", fmt.Errorf("create %s directory: %w", kind, err)
	}
	if err := repofs.CreateFile(filename, body); err != nil {
		if os.IsExist(err) {
			return "", fmt.Errorf("%s %q already exists at %s; edit that file or choose another name", kind, name, filepath.ToSlash(relative))
		}
		return "", fmt.Errorf("create %s %q: %w", kind, name, err)
	}
	return relative, nil
}

func validateConceptName(name string) error {
	if knowledge.IsReserved(path.Base(name) + ".md") {
		return fmt.Errorf("concept name %q is reserved by OKF for an index or update log", name)
	}
	return nil
}

func validateTopicID(id string) error {
	if err := validateConceptName(id); err != nil {
		return err
	}
	for component := range strings.SplitSeq(id, "/") {
		if err := repofs.ValidateSlug("component", component); err != nil {
			return fmt.Errorf("invalid topic ID %q (slash-separated components without .md): %w", id, err)
		}
	}
	return nil
}

func renderStarter(name string, data starterData) (string, error) {
	description, ok := knowledge.StarterDescription(name)
	if !ok {
		return "", fmt.Errorf("render %s starter: no starter description", name)
	}
	data.Description = description
	var body bytes.Buffer
	if err := starterTemplates.ExecuteTemplate(&body, name+".md", data); err != nil {
		return "", fmt.Errorf("render %s starter: %w", name, err)
	}
	return body.String(), nil
}
