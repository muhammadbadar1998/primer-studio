// Package progress renders the append-only working documents into the
// read-only report consumed by web/progress.html.
package progress

import (
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"
)

// DocSpec describes one working document and its public tab.
type DocSpec struct {
	Key   string
	Label string
	File  string
}

// DocSpecs is the canonical tab order for the progress page.
var DocSpecs = []DocSpec{
	{Key: "plan", Label: "PLAN", File: "PLAN.md"},
	{Key: "progress", Label: "PROGRESS", File: "PROGRESS.md"},
	{Key: "issues", Label: "ISSUES", File: "ISSUES.md"},
	{Key: "optimizations", Label: "OPTIMIZATIONS", File: "OPTIMIZATIONS.md"},
	{Key: "simplifications", Label: "SIMPLIFICATIONS", File: "SIMPLIFICATIONS.md"},
	{Key: "abstractions", Label: "ABSTRACTIONS", File: "ABSTRACTIONS.md"},
}

// Source is one document's raw markdown and its update time.
type Source struct {
	Key     string
	Body    []byte
	Updated time.Time
}

// Doc is the rendered form of one working document.
type Doc struct {
	Key     string `json:"key"`
	Label   string `json:"label"`
	File    string `json:"file"`
	HTML    string `json:"html"`
	Checked int    `json:"checked"`
	Total   int    `json:"total"`
	Updated string `json:"updated,omitempty"`
	RawURL  string `json:"rawURL,omitempty"`
}

// Milestone is one checkable item from the Milestones section of PROGRESS.md.
type Milestone struct {
	Label string `json:"label"`
	Done  bool   `json:"done"`
}

// Report is the JSON contract between the generator and the progress page.
type Report struct {
	Generated  string      `json:"generated"`
	Repo       string      `json:"repo,omitempty"`
	Milestones []Milestone `json:"milestones"`
	Docs       []Doc       `json:"docs"`
}

// Build renders the supplied documents in canonical tab order.
func Build(sources []Source, generated time.Time, repo string) Report {
	byKey := make(map[string]Source, len(sources))
	for _, src := range sources {
		byKey[src.Key] = src
	}

	report := Report{
		Generated:  generated.UTC().Format(time.RFC3339),
		Repo:       strings.TrimRight(repo, "/"),
		Milestones: []Milestone{},
		Docs:       make([]Doc, 0, len(DocSpecs)),
	}

	for _, spec := range DocSpecs {
		src, ok := byKey[spec.Key]
		if !ok {
			continue
		}
		body, checked, total := RenderMarkdown(src.Body)
		doc := Doc{
			Key:     spec.Key,
			Label:   spec.Label,
			File:    spec.File,
			HTML:    body,
			Checked: checked,
			Total:   total,
			Updated: stamp(src.Updated),
		}
		if report.Repo != "" {
			doc.RawURL = report.Repo + "/blob/main/.kilo/work/" + spec.File
		}
		report.Docs = append(report.Docs, doc)
		if spec.Key == "progress" {
			report.Milestones = ParseMilestones(src.Body)
		}
	}
	return report
}

func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

type mdItem struct {
	indent  int
	ordered bool
	task    bool
	checked bool
	text    string
}

type listNode struct {
	item     mdItem
	children []*listNode
}

// RenderMarkdown converts the subset of Markdown used by the working
// documents into escaped HTML. It returns the rendered body plus the number
// of task-list items checked and total.
func RenderMarkdown(src []byte) (string, int, int) {
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	var out strings.Builder
	var para []string
	var items []mdItem
	checked, total := 0, 0

	flushPara := func() {
		if len(para) == 0 {
			return
		}
		out.WriteString("<p>")
		out.WriteString(renderInline(strings.Join(para, " ")))
		out.WriteString("</p>\n")
		para = para[:0]
	}
	flushList := func() {
		if len(items) == 0 {
			return
		}
		renderList(&out, listTree(items))
		items = items[:0]
	}
	flush := func() {
		flushPara()
		flushList()
	}

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			flush()
			mark := trimmed[:3]
			lang := strings.TrimSpace(trimmed[3:])
			var code []string
			for i++; i < len(lines); i++ {
				if strings.HasPrefix(strings.TrimSpace(lines[i]), mark) {
					break
				}
				code = append(code, lines[i])
			}
			out.WriteString("<pre><code")
			if lang != "" {
				out.WriteString(` class="language-`)
				out.WriteString(html.EscapeString(lang))
				out.WriteString(`"`)
			}
			out.WriteString(">")
			out.WriteString(html.EscapeString(strings.Join(code, "\n")))
			out.WriteString("</code></pre>\n")
			continue
		}

		if trimmed == "" {
			flush()
			continue
		}

		if strings.Contains(line, "|") && i+1 < len(lines) && isTableSeparator(lines[i+1]) {
			flush()
			rows := [][]string{splitRow(line)}
			i += 2
			for ; i < len(lines); i++ {
				if !strings.Contains(lines[i], "|") || strings.TrimSpace(lines[i]) == "" {
					i--
					break
				}
				rows = append(rows, splitRow(lines[i]))
			}
			renderTable(&out, rows)
			continue
		}

		if level, text, ok := heading(line); ok {
			flush()
			fmt.Fprintf(&out, "<h%d>%s</h%d>\n", level, renderInline(text), level)
			continue
		}

		if isRule(trimmed) {
			flush()
			out.WriteString("<hr>\n")
			continue
		}

		if strings.HasPrefix(trimmed, ">") {
			flush()
			var quote []string
			for ; i < len(lines); i++ {
				t := strings.TrimSpace(lines[i])
				if !strings.HasPrefix(t, ">") {
					i--
					break
				}
				t = strings.TrimPrefix(t, ">")
				t = strings.TrimPrefix(t, " ")
				quote = append(quote, strings.TrimSpace(t))
			}
			out.WriteString("<blockquote><p>")
			out.WriteString(renderInline(strings.Join(quote, " ")))
			out.WriteString("</p></blockquote>\n")
			continue
		}

		if indent, ordered, text, ok := listMarker(line); ok {
			flushPara()
			task, isChecked, rest := parseTask(text)
			if task {
				total++
				if isChecked {
					checked++
				}
			}
			items = append(items, mdItem{indent: indent, ordered: ordered, task: task, checked: isChecked, text: rest})
			continue
		}

		if len(items) > 0 && leadingSpaces(line) > items[len(items)-1].indent {
			items[len(items)-1].text += " " + trimmed
			continue
		}

		flushList()
		para = append(para, trimmed)
	}
	flush()
	return out.String(), checked, total
}

// ParseMilestones reads the first top-level task list under a "Milestones"
// heading. Task lists in fenced code and later headings are ignored.
func ParseMilestones(src []byte) []Milestone {
	lines := strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n")
	out := []Milestone{}
	inSection := false
	inFence := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if milestoneHeading.MatchString(trimmed) {
			if inSection {
				break
			}
			inSection = true
			continue
		}
		if !inSection {
			continue
		}
		if strings.HasPrefix(trimmed, "#") {
			break
		}
		indent, _, text, ok := listMarker(line)
		if !ok || indent != 0 {
			continue
		}
		task, done, rest := parseTask(text)
		if !task {
			continue
		}
		out = append(out, Milestone{Label: plainText(rest), Done: done})
	}
	return out
}

var (
	headingPattern   = regexp.MustCompile(`^(#{1,6})[ \t]+(.+?)[ \t]*$`)
	milestoneHeading = regexp.MustCompile(`(?i)^#{1,6}[ \t]+milestones\b`)
	linkPattern      = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`)
)

func heading(line string) (int, string, bool) {
	m := headingPattern.FindStringSubmatch(line)
	if m == nil {
		return 0, "", false
	}
	level := len(m[1]) + 1
	if level > 6 {
		level = 6
	}
	return level, m[2], true
}

func isRule(s string) bool {
	if len(s) < 3 {
		return false
	}
	mark := s[0]
	if mark != '-' && mark != '*' && mark != '_' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != mark && s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return true
}

func leadingSpaces(s string) int {
	n := 0
	for _, r := range s {
		switch r {
		case ' ':
			n++
		case '\t':
			n += 4
		default:
			return n
		}
	}
	return n
}

func listMarker(line string) (indent int, ordered bool, text string, ok bool) {
	indent = leadingSpaces(line)
	if indent >= len(line) {
		return 0, false, "", false
	}
	rest := line[indent:]
	if len(rest) >= 2 && (rest[0] == '-' || rest[0] == '*' || rest[0] == '+') && rest[1] == ' ' {
		return indent, false, strings.TrimLeft(rest[2:], " "), true
	}
	j := 0
	for j < len(rest) && rest[j] >= '0' && rest[j] <= '9' {
		j++
	}
	if j > 0 && j+1 < len(rest) && (rest[j] == '.' || rest[j] == ')') && rest[j+1] == ' ' {
		return indent, true, strings.TrimLeft(rest[j+2:], " "), true
	}
	return 0, false, "", false
}

func parseTask(text string) (task, checked bool, rest string) {
	t := strings.TrimLeft(text, " ")
	if len(t) >= 3 && t[0] == '[' && (t[1] == ' ' || t[1] == 'x' || t[1] == 'X') && t[2] == ']' {
		return true, t[1] != ' ', strings.TrimPrefix(t[3:], " ")
	}
	return false, false, text
}

func listTree(items []mdItem) []*listNode {
	var roots []*listNode
	var stack []*listNode
	for _, item := range items {
		for len(stack) > 0 && item.indent <= stack[len(stack)-1].item.indent {
			stack = stack[:len(stack)-1]
		}
		node := &listNode{item: item}
		if len(stack) == 0 {
			roots = append(roots, node)
		} else {
			parent := stack[len(stack)-1]
			parent.children = append(parent.children, node)
		}
		stack = append(stack, node)
	}
	return roots
}

func renderList(out *strings.Builder, nodes []*listNode) {
	if len(nodes) == 0 {
		return
	}
	tag := "ul"
	if nodes[0].item.ordered {
		tag = "ol"
	}
	out.WriteString("<" + tag + ">\n")
	for _, node := range nodes {
		out.WriteString("<li")
		if node.item.task {
			if node.item.checked {
				out.WriteString(` class="task done"`)
			} else {
				out.WriteString(` class="task open"`)
			}
		}
		out.WriteString(">")
		if node.item.task {
			out.WriteString(`<span class="task-mark" aria-hidden="true"></span>`)
			if node.item.checked {
				out.WriteString(`<span class="sr-only">Done: </span>`)
			} else {
				out.WriteString(`<span class="sr-only">Open: </span>`)
			}
		}
		out.WriteString(renderInline(node.item.text))
		if len(node.children) > 0 {
			renderList(out, node.children)
		}
		out.WriteString("</li>\n")
	}
	out.WriteString("</" + tag + ">\n")
}

func isTableSeparator(line string) bool {
	t := strings.TrimSpace(line)
	if !strings.Contains(t, "|") || !strings.Contains(t, "-") {
		return false
	}
	cells := splitRow(t)
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		cell = strings.TrimSpace(cell)
		cell = strings.Trim(cell, ":")
		if cell == "" {
			return false
		}
		for i := 0; i < len(cell); i++ {
			if cell[i] != '-' {
				return false
			}
		}
	}
	return true
}

func splitRow(line string) []string {
	t := strings.TrimSpace(line)
	t = strings.TrimPrefix(t, "|")
	t = strings.TrimSuffix(t, "|")
	parts := strings.Split(t, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func renderTable(out *strings.Builder, rows [][]string) {
	if len(rows) == 0 {
		return
	}
	width := len(rows[0])
	out.WriteString(`<div class="table-wrap"><table><thead><tr>`)
	for _, cell := range rows[0] {
		out.WriteString("<th>" + renderInline(cell) + "</th>")
	}
	out.WriteString("</tr></thead><tbody>\n")
	for _, row := range rows[1:] {
		out.WriteString("<tr>")
		for i := 0; i < width; i++ {
			cell := ""
			if i < len(row) {
				cell = row[i]
			}
			out.WriteString("<td>" + renderInline(cell) + "</td>")
		}
		out.WriteString("</tr>\n")
	}
	out.WriteString("</tbody></table></div>\n")
}

func renderInline(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		switch s[i] {
		case '`':
			if j := strings.IndexByte(s[i+1:], '`'); j >= 0 {
				out.WriteString("<code>")
				out.WriteString(html.EscapeString(s[i+1 : i+1+j]))
				out.WriteString("</code>")
				i += j + 2
				continue
			}
		case '*':
			if strings.HasPrefix(s[i:], "**") {
				if j := strings.Index(s[i+2:], "**"); j >= 0 {
					out.WriteString("<strong>")
					out.WriteString(renderInline(s[i+2 : i+2+j]))
					out.WriteString("</strong>")
					i += j + 4
					continue
				}
			}
		case '[':
			if close := strings.IndexByte(s[i:], ']'); close >= 0 {
				closeAbs := i + close
				if closeAbs > i+1 && closeAbs+1 < len(s) && s[closeAbs+1] == '(' {
					start := closeAbs + 2
					depth := 1
					end := -1
					for k := start; k < len(s); k++ {
						switch s[k] {
						case '\\':
							k++
						case '(':
							depth++
						case ')':
							depth--
							if depth == 0 {
								end = k
							}
						}
						if end >= 0 {
							break
						}
					}
					if end >= 0 {
						label := s[i+1 : closeAbs]
						target := s[start:end]
						if safeURL(target) {
							out.WriteString(`<a href="`)
							out.WriteString(html.EscapeString(target))
							out.WriteString(`" rel="noopener noreferrer">`)
							out.WriteString(renderInline(label))
							out.WriteString("</a>")
						} else {
							out.WriteString(renderInline(label))
						}
						i = end + 1
						continue
					}
				}
			}
		case '<', '>', '&':
			out.WriteString(html.EscapeString(string(s[i])))
			i++
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func safeURL(target string) bool {
	t := strings.TrimSpace(target)
	if t == "" {
		return false
	}
	low := strings.ToLower(t)
	for _, prefix := range []string{"javascript:", "data:", "vbscript:"} {
		if strings.HasPrefix(low, prefix) {
			return false
		}
	}
	if strings.HasPrefix(low, "http://") || strings.HasPrefix(low, "https://") || strings.HasPrefix(low, "mailto:") {
		return true
	}
	return !strings.Contains(t, ":")
}

func plainText(s string) string {
	s = linkPattern.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "`", "")
	return strings.TrimSpace(s)
}
