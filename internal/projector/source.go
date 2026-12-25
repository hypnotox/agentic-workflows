// Package projector publishes fixed AWF content and resolves authored topics.
package projector

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hypnotox/agentic-workflows/internal/frontmatter"
	"github.com/hypnotox/agentic-workflows/internal/knowledge"
	"github.com/hypnotox/agentic-workflows/internal/pathglob"
	"github.com/hypnotox/agentic-workflows/internal/repofs"
)

// TopicsPath is the repository-relative directory of canonical topic sources.
const TopicsPath = "docs/topics"

// Topic is one path-routed current-guidance source.
type Topic struct {
	ID         string
	SourcePath string
	// Description is the authored description, or empty when it is absent or
	// not a string. Routing does not validate it; check does.
	Description string
	Paths       []string
	Global      bool
}

type topicMetadata struct {
	// YAML drops null entries when decoding into []string. Preserve their
	// positions so a mixed list can never become a sole ** selector.
	Paths       []*string `yaml:"paths"`
	Description any       `yaml:"description"`
}

// rejectLegacyLayout catches the known retired source locations before an
// operation could silently omit guidance. Conversion is manual, not a fallback.
func rejectLegacyLayout(root string) error {
	for _, legacy := range []string{".awf/project.md", ".awf/agents-doc.yaml", ".awf/parts/agents-doc", ".awf/topics"} {
		if err := repofs.CheckDir(root, filepath.Dir(legacy)); err != nil {
			return fmt.Errorf("inspect %s: %w", legacy, err)
		}
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(legacy))); err == nil {
			return fmt.Errorf("legacy AWF source at %s; preserve authored guidance in AGENTS.md and topics in %s, then retire the old source; run `awf docs migrate` for manual migration", legacy, TopicsPath)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("inspect %s: %w", legacy, err)
		}
	}
	return nil
}

// TopicID derives the case-sensitive ID from a file path under docs/topics.
// The Markdown extension and reserved names are case-insensitive.
func TopicID(relative string) (string, bool) {
	ext := filepath.Ext(relative)
	if !strings.EqualFold(ext, ".md") || knowledge.IsReserved(filepath.Base(relative)) {
		return "", false
	}
	return filepath.ToSlash(strings.TrimSuffix(relative, ext)), true
}

// LoadTopics reads and validates topics directly, without project metadata or
// generated files. Known legacy layouts must be reconciled before use.
func LoadTopics(root string) ([]Topic, error) {
	if err := rejectLegacyLayout(root); err != nil {
		return nil, err
	}
	if err := repofs.CheckDir(root, TopicsPath); err != nil {
		return nil, fmt.Errorf("load topics: %w", err)
	}
	rootPath := filepath.Join(root, filepath.FromSlash(TopicsPath))
	if _, err := os.Stat(rootPath); err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("inspect %s: %w", TopicsPath, err)
	}

	var topics []Topic
	err := filepath.WalkDir(rootPath, func(filename string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		topicRelative, err := filepath.Rel(rootPath, filename)
		if err != nil {
			return err
		}
		id, ok := TopicID(topicRelative)
		if !ok {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("topic source is not a regular file: %s", displayPath(root, filename))
		}
		content, err := os.ReadFile(filename)
		if err != nil {
			return err
		}
		var metadata topicMetadata
		_, found, err := frontmatter.Parse(content, &metadata)
		relative := displayPath(root, filename)
		if err != nil {
			return fmt.Errorf("%s: %w", relative, err)
		}
		if !found {
			return fmt.Errorf("%s: leading frontmatter is required", relative)
		}
		selectors := make([]string, len(metadata.Paths))
		for i, selector := range metadata.Paths {
			if selector == nil {
				return fmt.Errorf("%s: path selector %d is null. Quote the value to match it literally", relative, i+1)
			}
			selectors[i] = *selector
		}
		patterns, global, err := NormalizeTopicPatterns(selectors)
		if err != nil {
			return fmt.Errorf("%s: %w", relative, err)
		}
		description, _ := metadata.Description.(string)
		topics = append(topics, Topic{
			ID:          id,
			SourcePath:  relative,
			Description: description,
			Paths:       patterns,
			Global:      global,
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("load topics: %w", err)
	}
	sort.Slice(topics, func(i, j int) bool { return topics[i].ID < topics[j].ID })
	for i := 1; i < len(topics); i++ {
		if topics[i-1].ID == topics[i].ID {
			return nil, fmt.Errorf("load topics: duplicate topic ID %q in %s and %s", topics[i].ID, topics[i-1].SourcePath, topics[i].SourcePath)
		}
	}
	return topics, nil
}

// NormalizeTopicPatterns validates topic selectors and returns their normalized
// matching forms plus whether they declare an explicit global topic.
func NormalizeTopicPatterns(patterns []string) ([]string, bool, error) {
	if len(patterns) == 0 {
		return nil, false, fmt.Errorf("paths must contain at least one pattern")
	}
	global := len(patterns) == 1 && patterns[0] == "**"
	normalized := make([]string, len(patterns))
	for i, pattern := range patterns {
		if pattern == "**" && len(patterns) != 1 {
			return nil, false, fmt.Errorf("standalone ** must be the only topic path pattern")
		}
		var err error
		normalized[i], err = normalizeTopicPattern(pattern)
		if err != nil {
			return nil, false, err
		}
	}
	return normalized, global, nil
}

func normalizeTopicPattern(pattern string) (string, error) {
	if pattern == "" {
		return "", fmt.Errorf("topic path pattern must not be empty")
	}

	normalized := strings.ReplaceAll(pattern, `\`, "/")
	if path.IsAbs(normalized) || hasWindowsVolume(normalized) || escapesRoot(normalized) {
		return "", fmt.Errorf("topic path pattern %q must be repository-relative", pattern)
	}
	if strings.HasPrefix(normalized, "!") {
		return "", fmt.Errorf("topic path pattern %q must be positive", pattern)
	}
	if strings.ContainsAny(normalized, "?[]{}") {
		return "", fmt.Errorf("topic path pattern %q may use only literal text, * and **", pattern)
	}

	normalized = path.Clean(normalized)
	if normalized == "." {
		return "", fmt.Errorf("topic path pattern %q names the repository root, which cannot be queried. Use a specific path pattern or '**' alone for a global topic", pattern)
	}
	for _, component := range strings.Split(normalized, "/") {
		if strings.Contains(component, "**") && component != "**" {
			return "", fmt.Errorf("topic path pattern %q must use ** as a complete path component", pattern)
		}
	}
	if err := pathglob.Validate(normalized); err != nil {
		return "", err
	}
	return normalized, nil
}

func escapesRoot(value string) bool {
	cleaned := path.Clean(value)
	return cleaned == ".." || strings.HasPrefix(cleaned, "../")
}

func hasWindowsVolume(value string) bool {
	return len(value) >= 2 && value[1] == ':' && ((value[0] >= 'a' && value[0] <= 'z') || (value[0] >= 'A' && value[0] <= 'Z'))
}

func displayPath(root, filename string) string {
	relative, err := filepath.Rel(root, filename)
	if err != nil {
		return filepath.ToSlash(filename)
	}
	return filepath.ToSlash(relative)
}
