package rules

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// LocalEvidenceMarker marks a reference to a document that lives only in the
// private working tree and is never committed to the public repository.
const LocalEvidenceMarker = "本地证据，未入库"

// authorityRequirements lists the public-repository documents that the
// Authority section of CONTEXT.md must cite and that must exist on disk.
var authorityRequirements = []string{
	"docs/GLOSSARY.md",
	"docs/adr/README.md",
	"docs/reference/business-rules.md",
}

// localOnlyPrefixes are document directories maintained outside the public
// repository. References to them must be classified with LocalEvidenceMarker
// because the files never exist in a clean checkout.
var localOnlyPrefixes = []string{
	"docs/working/",
	"docs/superpowers/",
}

var (
	inlineCodePattern    = regexp.MustCompile("`([^`]+)`")
	fencePattern         = regexp.MustCompile("^\\s*(```|~~~)")
	localPathBarePattern = regexp.MustCompile(`docs/(?:working|superpowers)/[A-Za-z0-9._/\-]+`)
	rootMarkdownDocs     = []string{
		"README.md",
		"README.zh-CN.md",
		"CONTEXT.md",
		"CHANGELOG.md",
		"CONTRIBUTING.md",
		"SECURITY.md",
		"CODE_OF_CONDUCT.md",
		"architecture.md",
	}
)

// CheckAuthorityDocs enforces that CONTEXT.md names existing public authority
// documents and no longer points at the internal-only AGENTS.md file.
func CheckAuthorityDocs() []RuleIssue {
	var issues []RuleIssue
	const contextPath = "CONTEXT.md"

	content, err := os.ReadFile(contextPath)
	if err != nil {
		return []RuleIssue{{
			Severity: "ERROR",
			File:     contextPath,
			Message:  fmt.Sprintf("authority file missing or unreadable: %v", err),
		}}
	}

	section, ok := authoritySection(string(content))
	if !ok {
		return []RuleIssue{{
			Severity: "ERROR",
			File:     contextPath,
			Message:  "missing ## Authority section",
		}}
	}

	if strings.Contains(section, "AGENTS.md") {
		issues = append(issues, RuleIssue{
			Severity: "ERROR",
			File:     contextPath,
			Message:  "Authority section must not point at internal AGENTS.md (not part of the public repository)",
		})
	}

	cited := map[string]bool{}
	reportedMissing := map[string]bool{}
	for _, match := range inlineCodePattern.FindAllStringSubmatch(section, -1) {
		token := strings.TrimSpace(match[1])
		if token == "" {
			continue
		}
		cited[token] = true
		if _, err := os.Stat(filepath.FromSlash(token)); err != nil {
			reportedMissing[token] = true
			issues = append(issues, RuleIssue{
				Severity: "ERROR",
				File:     contextPath,
				Message:  fmt.Sprintf("authority document missing: %s", token),
			})
		}
	}

	for _, required := range authorityRequirements {
		if _, err := os.Stat(filepath.FromSlash(required)); err != nil && !reportedMissing[required] {
			issues = append(issues, RuleIssue{
				Severity: "ERROR",
				File:     required,
				Message:  "required authority document is missing",
			})
		}
		if !cited[required] {
			issues = append(issues, RuleIssue{
				Severity: "ERROR",
				File:     contextPath,
				Message:  fmt.Sprintf("Authority section must cite required authority document: %s", required),
			})
		}
	}

	return issues
}

func authoritySection(content string) (string, bool) {
	lines := strings.Split(content, "\n")
	start := -1
	for i, line := range lines {
		if strings.TrimSpace(line) == "## Authority" {
			start = i
			break
		}
	}
	if start < 0 {
		return "", false
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "# ") {
			end = i
			break
		}
	}
	return strings.Join(lines[start+1:end], "\n"), true
}

// CheckLocalOnlyRefs classifies inline references to local-only document
// directories. Such references are only valid when the same line carries the
// LocalEvidenceMarker, because the files never exist in a clean checkout.
func CheckLocalOnlyRefs(options CrossRefOptions) []RuleIssue {
	var issues []RuleIssue
	for _, path := range localReferenceScanPaths(options) {
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		issues = append(issues, localOnlyRefIssues(path, string(content))...)
	}
	return issues
}

func localReferenceScanPaths(options CrossRefOptions) []string {
	var paths []string
	seen := map[string]bool{}
	add := func(path string) {
		clean := filepath.Clean(path)
		if seen[clean] {
			return
		}
		if _, err := os.Stat(clean); err != nil {
			return
		}
		seen[clean] = true
		paths = append(paths, clean)
	}

	dirs := []string{"docs", "design", ".specify"}
	if options.OnlyArchive {
		dirs = []string{filepath.Join("docs", "archive")}
	}
	for _, dir := range dirs {
		if _, err := os.Stat(dir); err != nil {
			continue
		}
		filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil || info == nil {
				return nil
			}
			if info.IsDir() {
				if !options.IncludeArchive && !options.OnlyArchive && isArchivePath(path) {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".md") {
				return nil
			}
			add(path)
			return nil
		})
	}

	if !options.OnlyArchive {
		for _, name := range rootMarkdownDocs {
			add(name)
		}
	}
	return paths
}

func localOnlyRefIssues(path, content string) []RuleIssue {
	var issues []RuleIssue
	inFence := false
	for lineNo, line := range strings.Split(content, "\n") {
		if fencePattern.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence || strings.Contains(line, LocalEvidenceMarker) {
			continue
		}
		seen := map[string]bool{}
		var tokens []string
		add := func(token string) {
			if token != "" && !seen[token] {
				seen[token] = true
				tokens = append(tokens, token)
			}
		}
		for _, match := range inlineCodePattern.FindAllStringSubmatch(line, -1) {
			for _, token := range localOnlyTokens(match[1]) {
				add(token)
			}
		}
		for _, token := range localPathBarePattern.FindAllString(line, -1) {
			token = strings.TrimRight(token, ".")
			if strings.HasSuffix(token, "/") {
				continue
			}
			add(token)
		}
		for _, token := range tokens {
			issues = append(issues, RuleIssue{
				Severity: "ERROR",
				File:     path,
				Message: fmt.Sprintf("line %d: unmarked local-only reference: %s (append 「%s」 or remove the reference)",
					lineNo+1, token, LocalEvidenceMarker),
			})
		}
	}
	return issues
}

func localOnlyTokens(span string) []string {
	var tokens []string
	for _, field := range strings.Fields(span) {
		token := strings.TrimSpace(strings.Trim(field, "`.,;:()[]{}<>\"'、。；：（）"))
		if token == "" || strings.HasSuffix(token, "/") {
			continue
		}
		if strings.ContainsAny(token, "<>*") {
			continue
		}
		if idx := strings.Index(token, "#"); idx >= 0 {
			token = token[:idx]
		}
		for _, prefix := range localOnlyPrefixes {
			if strings.HasPrefix(token, prefix) {
				tokens = append(tokens, token)
				break
			}
		}
	}
	return tokens
}
