package rules

import (
	"strings"
	"testing"
)

func TestCheckAuthorityDocsAcceptsCompletePublicAuthority(t *testing.T) {
	withCrossRefFixture(t, map[string]string{
		"CONTEXT.md":                       "# Context\n\n## Authority\n\n术语见 `docs/GLOSSARY.md`；决策索引见 `docs/adr/README.md`；业务规则见 `docs/reference/business-rules.md`。\n",
		"docs/GLOSSARY.md":                 "# Glossary\n",
		"docs/adr/README.md":               "# ADR\n",
		"docs/reference/business-rules.md": "# Rules\n",
	}, func() {
		if issues := CheckAuthorityDocs(); len(issues) != 0 {
			t.Fatalf("complete authority produced issues: %#v", issues)
		}
	})
}

func TestCheckAuthorityDocsFailsWhenCitedAuthorityFileIsMissing(t *testing.T) {
	withCrossRefFixture(t, map[string]string{
		"CONTEXT.md":                       "# Context\n\n## Authority\n\n术语见 `docs/GLOSSARY.md`；决策索引见 `docs/adr/README.md`；业务规则见 `docs/reference/business-rules.md`；协议见 `docs/reference/missing.md`。\n",
		"docs/GLOSSARY.md":                 "# Glossary\n",
		"docs/adr/README.md":               "# ADR\n",
		"docs/reference/business-rules.md": "# Rules\n",
	}, func() {
		issues := CheckAuthorityDocs()
		if len(issues) != 1 || !strings.Contains(issues[0].Message, "docs/reference/missing.md") {
			t.Fatalf("missing authority issues = %#v, want exactly the missing document", issues)
		}
	})
}

func TestCheckAuthorityDocsFailsWhenRequiredAuthorityIsNotCited(t *testing.T) {
	withCrossRefFixture(t, map[string]string{
		"CONTEXT.md":                       "# Context\n\n## Authority\n\n术语见 `docs/GLOSSARY.md`；决策索引见 `docs/adr/README.md`。\n",
		"docs/GLOSSARY.md":                 "# Glossary\n",
		"docs/adr/README.md":               "# ADR\n",
		"docs/reference/business-rules.md": "# Rules\n",
	}, func() {
		issues := CheckAuthorityDocs()
		if len(issues) != 1 || !strings.Contains(issues[0].Message, "docs/reference/business-rules.md") {
			t.Fatalf("uncited authority issues = %#v, want missing citation of business-rules", issues)
		}
	})
}

func TestCheckAuthorityDocsFailsWhenRequiredAuthorityFileIsMissing(t *testing.T) {
	withCrossRefFixture(t, map[string]string{
		"CONTEXT.md":         "# Context\n\n## Authority\n\n术语见 `docs/GLOSSARY.md`；决策索引见 `docs/adr/README.md`；业务规则见 `docs/reference/business-rules.md`。\n",
		"docs/GLOSSARY.md":   "# Glossary\n",
		"docs/adr/README.md": "# ADR\n",
	}, func() {
		issues := CheckAuthorityDocs()
		if len(issues) != 1 || !strings.Contains(issues[0].Message, "authority document missing: docs/reference/business-rules.md") {
			t.Fatalf("missing required file issues = %#v, want missing business-rules file", issues)
		}
	})
}

func TestCheckAuthorityDocsRejectsInternalAgentsAuthorityAndMissingSection(t *testing.T) {
	withCrossRefFixture(t, map[string]string{
		"CONTEXT.md":                       "# Context\n\n## Authority\n\n以根目录 `AGENTS.md` 为准；术语见 `docs/GLOSSARY.md`；决策索引见 `docs/adr/README.md`；业务规则见 `docs/reference/business-rules.md`。\n",
		"docs/GLOSSARY.md":                 "# Glossary\n",
		"docs/adr/README.md":               "# ADR\n",
		"docs/reference/business-rules.md": "# Rules\n",
	}, func() {
		issues := CheckAuthorityDocs()
		if len(issues) != 1 || !strings.Contains(issues[0].Message, "internal AGENTS.md") {
			t.Fatalf("internal authority issues = %#v, want AGENTS.md rejection", issues)
		}
	})

	withCrossRefFixture(t, map[string]string{
		"CONTEXT.md":                       "# Context\n\n## Authority\n\n术语见 `docs/GLOSSARY.md`；决策索引见 `docs/adr/README.md`；业务规则见 `docs/reference/business-rules.md`；说明文字 `not-a-path` 与 `/etc/passwd`。\n",
		"docs/GLOSSARY.md":                 "# Glossary\n",
		"docs/adr/README.md":               "# ADR\n",
		"docs/reference/business-rules.md": "# Rules\n",
	}, func() {
		issues := CheckAuthorityDocs()
		if len(issues) != 1 || !strings.Contains(issues[0].Message, "repository-relative path: /etc/passwd") {
			t.Fatalf("inline non-path/absolute issues = %#v, want only the absolute path rejection", issues)
		}
	})

	withCrossRefFixture(t, map[string]string{
		"CONTEXT.md": "# Context\n\n## Domain\n\nno authority section\n",
	}, func() {
		issues := CheckAuthorityDocs()
		if len(issues) != 1 || !strings.Contains(issues[0].Message, "## Authority") {
			t.Fatalf("missing section issues = %#v, want missing ## Authority section", issues)
		}
	})

	withCrossRefFixture(t, map[string]string{}, func() {
		issues := CheckAuthorityDocs()
		if len(issues) != 1 || !strings.Contains(issues[0].Message, "CONTEXT.md") {
			t.Fatalf("missing CONTEXT issues = %#v, want missing CONTEXT.md", issues)
		}
	})
}

func TestCheckLocalOnlyRefsRequiresClassificationMarker(t *testing.T) {
	withCrossRefFixture(t, map[string]string{
		"docs/guide.md": strings.Join([]string{
			"见 `docs/working/2026-09-25-census.md`。",
			"见 `docs/superpowers/specs/design.md`（本地证据，未入库）。",
			"见 docs/working/2026-09-25-bare-note.md 的说明。",
			"一行两个引用：`docs/working/a.md`（本地证据，未入库）与 `docs/working/b.md`（本地证据，未入库）。",
			"一行两个引用但只标一个：`docs/working/c.md` 与 `docs/working/d.md`（本地证据，未入库）。",
			"见 `docs/archive/old-evidence.md`。",
			"目录 `docs/working/` 和模板 `docs/working/<label>.json` 是说明，不要求标记。",
			"```bash",
			"cat docs/working/2026-09-25-census.md",
			"```",
			"公开文档 `docs/reference/api.md` 不属于本地路径。",
		}, "\n"),
	}, func() {
		issues := CheckLocalOnlyRefs(CrossRefOptions{})
		if len(issues) != 4 {
			t.Fatalf("local-only ref issues = %#v, want four unmarked references", issues)
		}
		for i, want := range []string{
			"docs/working/2026-09-25-census.md",
			"docs/working/2026-09-25-bare-note.md",
			"docs/working/c.md",
			"docs/archive/old-evidence.md",
		} {
			if !strings.Contains(issues[i].Message, want) {
				t.Fatalf("issue[%d] = %s, want reference %s", i, issues[i].Message, want)
			}
		}
	})
}

func TestCheckLocalOnlyRefsScansRootMarkdownAndSkipsArchiveInRelease(t *testing.T) {
	withCrossRefFixture(t, map[string]string{
		"CONTEXT.md":          "见 `docs/working/root-note.md`。\n",
		"README.md":           "见 `docs/superpowers/plans/root-plan.md`（本地证据，未入库）。\n",
		"docs/archive/old.md": "见 `docs/working/archived-note.md`。\n",
	}, func() {
		issues := CheckLocalOnlyRefs(CrossRefOptions{})
		if len(issues) != 1 || issues[0].File != "CONTEXT.md" {
			t.Fatalf("root release issues = %#v, want only CONTEXT.md unmarked reference", issues)
		}

		allIssues := CheckLocalOnlyRefs(CrossRefOptions{IncludeArchive: true})
		if len(allIssues) != 2 {
			t.Fatalf("all-profile issues = %#v, want CONTEXT.md and archive issues", allIssues)
		}
	})
}
