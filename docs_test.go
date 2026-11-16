package schemata_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

var markdownLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)

// TestDocumentLinks checks that each relative link in the repository Markdown
// files names an existing file, and that each fragment names a heading of its target.
func TestDocumentLinks(t *testing.T) {
	headings, links, err := markdownFiles()
	if err != nil {
		t.Fatal(err)
	}
	if len(headings) < 10 {
		t.Fatalf("found %d Markdown files", len(headings))
	}
	for path, targets := range links {
		for _, target := range targets {
			if problem := linkProblem(path, target, headings); problem != "" {
				t.Errorf("%s: %s: %s", path, problem, target)
			}
		}
	}
}

// markdownFiles reads the Markdown files of the repository and returns the
// heading fragments and the link targets of each file.
func markdownFiles() (headings map[string]map[string]bool, links map[string][]string, err error) {
	headings = map[string]map[string]bool{}
	links = map[string][]string{}
	err = filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// Test data holds copied third-party files, such as the pinned upstream source.
		if entry.IsDir() && path != "." && (entry.Name() == "testdata" || strings.HasPrefix(entry.Name(), ".")) {
			return filepath.SkipDir
		}
		if entry.IsDir() || filepath.Ext(path) != ".md" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		headings[path], links[path] = markdownOutline(string(data))
		return nil
	})
	return headings, links, err
}

// linkProblem describes what is wrong with the link target in the Markdown
// file path, or returns empty text. It does not check links with a scheme.
func linkProblem(path, target string, headings map[string]map[string]bool) string {
	if strings.Contains(target, "://") || strings.HasPrefix(target, "mailto:") {
		return ""
	}
	file, fragment, _ := strings.Cut(target, "#")
	resolved := path
	if file != "" {
		resolved = filepath.Join(filepath.Dir(path), file)
		if _, err := os.Stat(resolved); err != nil {
			return "link to a missing file"
		}
	}
	if fragment == "" || filepath.Ext(resolved) != ".md" || headings[resolved][fragment] {
		return ""
	}
	return "link to a missing heading"
}

// markdownOutline returns the heading fragments and the link targets outside
// code blocks. Fragments follow GitHub: lowercase text without punctuation,
// with hyphens for spaces and a numeric suffix for a repeated heading.
func markdownOutline(text string) (fragments map[string]bool, targets []string) {
	fragments = map[string]bool{}
	seen := map[string]int{}
	fenced := false
	for line := range strings.Lines(text) {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if fenced {
			continue
		}
		if title, ok := strings.CutPrefix(strings.TrimLeft(line, "#"), " "); ok && strings.HasPrefix(line, "#") {
			fragment := headingFragment(title)
			if count := seen[fragment]; count > 0 {
				fragments[fragment+"-"+strconv.Itoa(count)] = true
			} else {
				fragments[fragment] = true
			}
			seen[fragment]++
		}
		for _, match := range markdownLink.FindAllStringSubmatch(line, -1) {
			targets = append(targets, match[1])
		}
	}
	return fragments, targets
}

func headingFragment(title string) string {
	var fragment strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(title)) {
		switch {
		case r == ' ':
			fragment.WriteByte('-')
		case r == '-' || r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r):
			fragment.WriteRune(r)
		}
	}
	return fragment.String()
}
