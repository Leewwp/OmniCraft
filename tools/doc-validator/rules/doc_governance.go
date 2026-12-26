package rules

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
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
	"docs/archive/",
}

var (
	inlineCodePattern    = regexp.MustCompile("`([^`]+)`")
	fencePattern         = regexp.MustCompile("^\\s*(```|~~~)")
	localPathBarePattern = regexp.MustCompile(`docs/(?:working|superpowers|archive)/[A-Za-z0-9._/\-]+`)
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
	forbiddenAuthorityTokens = map[string]bool{
		"AGENTS.md": true,
		"CLAUDE.md": true,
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

	for _, token := range sectionCodeTokens(section) {
		if forbiddenAuthorityTokens[token] {
			issues = append(issues, RuleIssue{
				Severity: "ERROR",
				File:     contextPath,
				Message:  fmt.Sprintf("Authority section must not point at internal %s (not part of the public repository)", token),
			})
		}
	}

	cited := map[string]bool{}
	reportedMissing := map[string]bool{}
	for _, token := range sectionCodeTokens(section) {
		if forbiddenAuthorityTokens[token] || !strings.Contains(token, "/") {
			continue
		}
		if strings.HasPrefix(token, "/") || strings.Contains(token, "..") {
			issues = append(issues, RuleIssue{
				Severity: "ERROR",
				File:     contextPath,
				Message:  fmt.Sprintf("authority document must be a repository-relative path: %s", token),
			})
			continue
		}
		cited[token] = true
		if _, err := os.Stat(filepath.FromSlash(token)); err != nil && !reportedMissing[token] {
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
			reportedMissing[required] = true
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

func sectionCodeTokens(section string) []string {
	var tokens []string
	seen := map[string]bool{}
	inFence := false
	for _, line := range strings.Split(section, "\n") {
		if fencePattern.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		for _, match := range inlineCodePattern.FindAllStringSubmatch(line, -1) {
			token := strings.TrimSpace(match[1])
			if token == "" || seen[token] {
				continue
			}
			seen[token] = true
			tokens = append(tokens, token)
		}
	}
	return tokens
}

func authoritySection(content string) (string, bool) {
	lines := strings.Split(content, "\n")
	start := -1
	fence := false
	for i, line := range lines {
		if fencePattern.MatchString(line) {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		if strings.TrimSpace(line) == "## Authority" {
			start = i
			break
		}
	}
	if start < 0 {
		return "", false
	}
	end := len(lines)
	fence = false
	for i := start + 1; i < len(lines); i++ {
		if fencePattern.MatchString(lines[i]) {
			fence = !fence
			continue
		}
		if fence {
			continue
		}
		trimmed := strings.TrimSpace(lines[i])
		if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "# ") {
			end = i
			break
		}
	}
	return strings.Join(lines[start+1:end], "\n"), true
}

// CheckLocalOnlyRefs classifies inline references to local-only document
// directories. Each reference must be followed by the LocalEvidenceMarker
// before the next reference on the same line, because these files never
// exist in a clean checkout.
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
	if tracked := trackedMarkdownPaths(options); tracked != nil {
		return tracked
	}
	return fallbackMarkdownPaths(options)
}

func trackedMarkdownPaths(options CrossRefOptions) []string {
	cmd := exec.Command("git", "ls-files", "-z", "--", "*.md")
	output, err := cmd.Output()
	if err != nil {
		return nil
	}
	var paths []string
	for _, entry := range strings.Split(string(output), "\x00") {
		if entry == "" || !strings.HasSuffix(entry, ".md") {
			continue
		}
		if strings.HasPrefix(entry, "docs/working/") || strings.HasPrefix(entry, "docs/superpowers/") {
			continue
		}
		inArchive := strings.HasPrefix(entry, "docs/archive/")
		if options.OnlyArchive && !inArchive {
			continue
		}
		if !options.OnlyArchive && !options.IncludeArchive && inArchive {
			continue
		}
		if _, err := os.Stat(entry); err != nil {
			continue
		}
		paths = append(paths, filepath.Clean(entry))
	}
	sort.Strings(paths)
	return paths
}

func fallbackMarkdownPaths(options CrossRefOptions) []string {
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
				clean := filepath.ToSlash(filepath.Clean(path))
				if !options.OnlyArchive && (clean == "docs/working" || clean == "docs/superpowers") {
					return filepath.SkipDir
				}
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
	sort.Strings(paths)
	return paths
}

type localRef struct {
	token      string
	start, end int
}

func localOnlyRefIssues(path, content string) []RuleIssue {
	var issues []RuleIssue
	inFence := false
	for lineNo, line := range strings.Split(content, "\n") {
		if fencePattern.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		refs := lineLocalRefs(line)
		for i, ref := range refs {
			nextStart := len(line)
			if i+1 < len(refs) {
				nextStart = refs[i+1].start
			}
			if nextStart < ref.end {
				nextStart = ref.end
			}
			if strings.Contains(line[ref.end:nextStart], LocalEvidenceMarker) {
				continue
			}
			issues = append(issues, RuleIssue{
				Severity: "ERROR",
				File:     path,
				Message: fmt.Sprintf("line %d: unmarked local-only reference: %s (append 「%s」 after the reference or remove it)",
					lineNo+1, ref.token, LocalEvidenceMarker),
			})
		}
	}
	return issues
}

func lineLocalRefs(line string) []localRef {
	var refs []localRef
	codeSpans := inlineCodePattern.FindAllStringSubmatchIndex(line, -1)
	for _, span := range codeSpans {
		content := line[span[2]:span[3]]
		if token, ok := wholeLocalToken(content); ok {
			start := span[2] + strings.Index(content, token)
			refs = append(refs, localRef{token: token, start: start, end: start + len(token)})
			continue
		}
		for _, token := range localOnlyTokens(content) {
			idx := strings.Index(content, token)
			if idx < 0 {
				continue
			}
			start := span[2] + idx
			refs = append(refs, localRef{token: token, start: start, end: start + len(token)})
		}
	}
	for _, match := range localPathBarePattern.FindAllStringIndex(line, -1) {
		if insideAnySpan(match[0], codeSpans) {
			continue
		}
		end := match[1]
		for end > match[0] && line[end-1] == '.' {
			end--
		}
		token := line[match[0]:end]
		if strings.HasSuffix(token, "/") {
			continue
		}
		refs = append(refs, localRef{token: token, start: match[0], end: end})
	}
	sort.SliceStable(refs, func(i, j int) bool {
		if refs[i].start != refs[j].start {
			return refs[i].start < refs[j].start
		}
		return refs[i].end < refs[j].end
	})
	deduped := refs[:0]
	for _, ref := range refs {
		if len(deduped) > 0 && ref.start < deduped[len(deduped)-1].end {
			continue
		}
		deduped = append(deduped, ref)
	}
	return deduped
}

// wholeLocalToken treats an inline code span such as
// `docs/archive/UI Design.md` (a path containing spaces) as one token.
func wholeLocalToken(span string) (string, bool) {
	token := strings.TrimSpace(strings.Trim(span, "`.,;:()[]{}<>\"'、。；：（）"))
	if token == "" || strings.HasSuffix(token, "/") || strings.ContainsAny(token, "<>*") {
		return "", false
	}
	if idx := strings.Index(token, "#"); idx >= 0 {
		token = token[:idx]
	}
	for _, prefix := range localOnlyPrefixes {
		if strings.HasPrefix(token, prefix) {
			return token, true
		}
	}
	return "", false
}

func insideAnySpan(index int, spans [][]int) bool {
	for _, span := range spans {
		if index >= span[0] && index < span[1] {
			return true
		}
	}
	return false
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
