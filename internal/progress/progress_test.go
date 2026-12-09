package progress

import (
	"strings"
	"testing"
	"time"
)

func TestRenderMarkdownBlocks(t *testing.T) {
	src := "# Title\n\n" +
		"Intro with **bold** and `code`.\n\n" +
		"- first\n- [x] shipped\n- [ ] queued\n\n" +
		"| Item | State |\n|---|---|\n| engine | done |\n\n" +
		"```go\nif x < y {\n\tfmt.Println(\"<ok>\")\n}\n```\n"

	got, checked, total := RenderMarkdown([]byte(src))
	for _, want := range []string{
		"<h2>Title</h2>",
		"<strong>bold</strong>",
		"<code>code</code>",
		`<li class="task done">`,
		`<li class="task open">`,
		"<table>",
		"<th>Item</th>",
		"&lt;ok&gt;",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered markdown is missing %q:\n%s", want, got)
		}
	}
	if checked != 1 || total != 2 {
		t.Fatalf("checkbox counts = %d/%d, want 1/2", checked, total)
	}
}

func TestRenderMarkdownSkipsTasksInFences(t *testing.T) {
	src := "- [x] real\n\n```\n- [ ] fake\n```\n"
	_, checked, total := RenderMarkdown([]byte(src))
	if checked != 1 || total != 1 {
		t.Fatalf("checkbox counts = %d/%d, want 1/1", checked, total)
	}
}

func TestRenderMarkdownEscapesHTMLAndRejectsUnsafeLinks(t *testing.T) {
	src := `<script>alert(1)</script> [bad](javascript:alert(1)) [good](https://example.com/docs)`
	got, _, _ := RenderMarkdown([]byte(src))
	if strings.Contains(got, "<script>") {
		t.Fatalf("raw script tag was not escaped:\n%s", got)
	}
	if strings.Contains(got, "javascript:") {
		t.Fatalf("unsafe link survived:\n%s", got)
	}
	if !strings.Contains(got, `href="https://example.com/docs"`) {
		t.Fatalf("safe link missing:\n%s", got)
	}
	if !strings.Contains(got, "alert(1)") {
		t.Fatalf("link label was dropped:\n%s", got)
	}
}

func TestRenderMarkdownLinkWithParens(t *testing.T) {
	got, _, _ := RenderMarkdown([]byte("[wiki](https://example.com/a_(b))"))
	if !strings.Contains(got, `href="https://example.com/a_(b)"`) {
		t.Fatalf("parenthesised link target was not preserved:\n%s", got)
	}
}

func TestRenderMarkdownEmptyLinkLabel(t *testing.T) {
	got, _, _ := RenderMarkdown([]byte("before [](https://example.com) after"))
	if !strings.Contains(got, "before") || !strings.Contains(got, "after") {
		t.Fatalf("empty label broke surrounding text:\n%s", got)
	}
}

func TestRenderMarkdownNestsLists(t *testing.T) {
	src := "- parent\n  - child\n  - [x] nested task\n"
	got, checked, total := RenderMarkdown([]byte(src))
	if !strings.Contains(got, "<li>parent<ul>") {
		t.Fatalf("nested list not rendered:\n%s", got)
	}
	if !strings.Contains(got, `<li class="task done">`) {
		t.Fatalf("nested task not rendered:\n%s", got)
	}
	if checked != 1 || total != 1 {
		t.Fatalf("checkbox counts = %d/%d, want 1/1", checked, total)
	}
}

func TestParseMilestones(t *testing.T) {
	src := "# Progress\n\n" +
		"## Milestones\n\n" +
		"- [x] Harness bootstrap\n" +
		"- [ ] Performance hardening\n" +
		"- plain bullet\n\n" +
		"## Next\n\n" +
		"- [x] Not a milestone\n"

	got := ParseMilestones([]byte(src))
	if len(got) != 2 {
		t.Fatalf("milestones = %d, want 2: %+v", len(got), got)
	}
	if got[0].Label != "Harness bootstrap" || !got[0].Done {
		t.Errorf("first milestone = %+v", got[0])
	}
	if got[1].Label != "Performance hardening" || got[1].Done {
		t.Errorf("second milestone = %+v", got[1])
	}
}

func TestParseMilestonesIgnoresFencedTasks(t *testing.T) {
	src := "## Milestones\n\n```\n- [x] fake\n```\n\n- [x] real\n"
	got := ParseMilestones([]byte(src))
	if len(got) != 1 || got[0].Label != "real" || !got[0].Done {
		t.Fatalf("milestones = %+v, want only real", got)
	}
}

func TestBuildCanonicalOrderAndLinks(t *testing.T) {
	sources := make([]Source, 0, len(DocSpecs))
	for _, spec := range DocSpecs {
		sources = append(sources, Source{
			Key:     spec.Key,
			Body:    []byte("# " + spec.Label + "\n"),
			Updated: time.Date(2026, 12, 9, 12, 0, 0, 0, time.UTC),
		})
	}

	got := Build(sources, time.Date(2026, 12, 9, 13, 30, 0, 0, time.UTC), "https://example.com/repo/")
	if got.Generated != "2026-12-09T13:30:00Z" {
		t.Errorf("generated = %q", got.Generated)
	}
	if len(got.Docs) != len(DocSpecs) {
		t.Fatalf("docs = %d, want %d", len(got.Docs), len(DocSpecs))
	}
	for i, spec := range DocSpecs {
		if got.Docs[i].Key != spec.Key {
			t.Errorf("doc %d key = %q, want %q", i, got.Docs[i].Key, spec.Key)
		}
	}
	wantURL := "https://example.com/repo/blob/main/.kilo/work/PLAN.md"
	if got.Docs[0].RawURL != wantURL {
		t.Errorf("raw URL = %q, want %q", got.Docs[0].RawURL, wantURL)
	}
	if got.Docs[0].Updated != "2026-12-09T12:00:00Z" {
		t.Errorf("updated = %q", got.Docs[0].Updated)
	}
}

func TestBuildMilestonesFromProgress(t *testing.T) {
	sources := []Source{
		{Key: "progress", Body: []byte("## Milestones\n\n- [x] One\n- [ ] Two\n")},
	}
	got := Build(sources, time.Now(), "")
	if len(got.Milestones) != 2 || !got.Milestones[0].Done || got.Milestones[1].Done {
		t.Fatalf("milestones = %+v", got.Milestones)
	}
}
