package converter

import (
	"html"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	linkRE          = regexp.MustCompile(`\[([^\]\n]+)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	imageRE         = regexp.MustCompile(`!\[([^\]\n]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)`)
	boldRE          = regexp.MustCompile(`(\*\*|__)(.+?)(\*\*|__)`)
	strikeRE        = regexp.MustCompile(`~~(.+?)~~`)
	inlineCodeRE    = regexp.MustCompile("`[^`\n]+`")
	italicStarRE    = regexp.MustCompile(`(^|[^\*])\*([^\*\n]+)\*([^\*]|$)`)
	italicUndRE     = regexp.MustCompile(`(^|[^_])_([^_\n]+)_([^_]|$)`)
	headingRE       = regexp.MustCompile(`^#{1,6}\s+(.+)$`)
	unorderedListRE = regexp.MustCompile(`^(\s*)[-+*]\s+(.+)$`)
	orderedListRE   = regexp.MustCompile(`^(\s*)\d+[.)]\s+(.+)$`)
	taskListRE      = regexp.MustCompile(`^(\s*)[-+*]\s+\[( |x|X)\]\s+(.+)$`)
	htmlTagRE       = regexp.MustCompile(`<[^>\n]+>`)
	tableDividerRE  = regexp.MustCompile(`^:?-{3,}:?$`)
)

// Convert turns practical Markdown into Slack mrkdwn.
func Convert(markdown string) string {
	markdown = strings.ReplaceAll(markdown, "\r\n", "\n")
	markdown = strings.ReplaceAll(markdown, "\r", "\n")

	lines := strings.Split(markdown, "\n")
	out := make([]string, 0, len(lines))
	inFence := false
	fenceMarker := ""

	for i := 0; i < len(lines); i++ {
		line := lines[i]
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			marker := trimmed[:3]
			if !inFence {
				inFence = true
				fenceMarker = marker
				out = append(out, "```")
				continue
			}

			if marker == fenceMarker {
				inFence = false
				fenceMarker = ""
				out = append(out, "```")
				continue
			}
		}

		if inFence {
			out = append(out, line)
			continue
		}

		if isTableStart(lines, i) {
			end := i + 2
			for end < len(lines) && isTableRow(lines[end]) {
				end++
			}

			out = append(out, formatMarkdownTable(lines[i:end]))
			i = end - 1
			continue
		}

		out = append(out, convertLine(line))
	}

	return strings.TrimSpace(strings.Join(out, "\n"))
}

func isTableStart(lines []string, index int) bool {
	if index+1 >= len(lines) || !isTableRow(lines[index]) {
		return false
	}

	divider := splitTableRow(lines[index+1])
	if len(divider) < 2 {
		return false
	}

	for _, cell := range divider {
		if !tableDividerRE.MatchString(strings.ReplaceAll(strings.TrimSpace(cell), " ", "")) {
			return false
		}
	}

	return len(splitTableRow(lines[index])) == len(divider)
}

func isTableRow(line string) bool {
	trimmed := strings.TrimSpace(line)
	return strings.Contains(trimmed, "|") && len(splitTableRow(trimmed)) >= 2
}

func splitTableRow(line string) []string {
	trimmed := strings.TrimSpace(line)
	if strings.HasPrefix(trimmed, "|") {
		trimmed = strings.TrimPrefix(trimmed, "|")
	}
	if strings.HasSuffix(trimmed, "|") {
		trimmed = strings.TrimSuffix(trimmed, "|")
	}

	cells := []string{}
	var current strings.Builder
	escaped := false

	for _, r := range trimmed {
		if escaped {
			if r != '|' {
				current.WriteRune('\\')
			}
			current.WriteRune(r)
			escaped = false
			continue
		}

		if r == '\\' {
			escaped = true
			continue
		}

		if r == '|' {
			cells = append(cells, strings.TrimSpace(current.String()))
			current.Reset()
			continue
		}

		current.WriteRune(r)
	}

	if escaped {
		current.WriteRune('\\')
	}

	cells = append(cells, strings.TrimSpace(current.String()))
	return cells
}

func formatMarkdownTable(lines []string) string {
	rows := make([][]string, 0, len(lines)-1)
	rows = append(rows, splitTableRow(lines[0]))
	for _, line := range lines[2:] {
		rows = append(rows, splitTableRow(line))
	}

	columnCount := len(splitTableRow(lines[1]))
	widths := make([]int, columnCount)
	for rowIndex := range rows {
		rows[rowIndex] = normalizeTableRow(rows[rowIndex], columnCount)
		for columnIndex, cell := range rows[rowIndex] {
			if width := utf8.RuneCountInString(cell); width > widths[columnIndex] {
				widths[columnIndex] = width
			}
		}
	}

	formatted := make([]string, 0, len(rows)+3)
	formatted = append(formatted, "```")
	for rowIndex, row := range rows {
		if rowIndex == 1 {
			formatted = append(formatted, tableSeparator(widths))
		}
		formatted = append(formatted, formatTableRow(row, widths))
	}
	if len(rows) == 1 {
		formatted = append(formatted, tableSeparator(widths))
	}
	formatted = append(formatted, "```")

	return strings.Join(formatted, "\n")
}

func normalizeTableRow(row []string, columnCount int) []string {
	if len(row) > columnCount {
		row = row[:columnCount]
	}
	for len(row) < columnCount {
		row = append(row, "")
	}
	return row
}

func formatTableRow(row []string, widths []int) string {
	parts := make([]string, len(row))
	for i, cell := range row {
		parts[i] = cell + strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell))
	}
	return strings.Join(parts, " | ")
}

func tableSeparator(widths []int) string {
	parts := make([]string, len(widths))
	for i, width := range widths {
		if width < 1 {
			width = 1
		}
		parts[i] = strings.Repeat("-", width)
	}
	return strings.Join(parts, "-+-")
}

func convertLine(line string) string {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return ""
	}

	if headingRE.MatchString(trimmed) {
		text := headingRE.ReplaceAllString(trimmed, "$1")
		return "*" + convertInline(strings.TrimSpace(text)) + "*"
	}

	if isHorizontalRule(trimmed) {
		return "---"
	}

	if matches := taskListRE.FindStringSubmatch(line); matches != nil {
		indent := slackIndent(matches[1])
		box := "☐"
		if strings.EqualFold(matches[2], "x") {
			box = "☑"
		}
		return indent + "• " + box + " " + convertInline(matches[3])
	}

	if matches := unorderedListRE.FindStringSubmatch(line); matches != nil {
		return slackIndent(matches[1]) + "• " + convertInline(matches[2])
	}

	if matches := orderedListRE.FindStringSubmatch(line); matches != nil {
		return slackIndent(matches[1]) + "1. " + convertInline(matches[2])
	}

	if strings.HasPrefix(trimmed, ">") {
		text := strings.TrimSpace(strings.TrimPrefix(trimmed, ">"))
		return "> " + convertInline(text)
	}

	return convertInline(line)
}

func convertInline(text string) string {
	placeholders := map[string]string{}
	text = protectInlineCode(text, placeholders)
	text = htmlTagRE.ReplaceAllString(text, "")

	text = imageRE.ReplaceAllStringFunc(text, func(match string) string {
		parts := imageRE.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		alt := strings.TrimSpace(parts[1])
		url := strings.TrimSpace(parts[2])
		if alt == "" {
			return "<" + url + ">"
		}
		return "<" + url + "|" + alt + ">"
	})

	text = linkRE.ReplaceAllStringFunc(text, func(match string) string {
		parts := linkRE.FindStringSubmatch(match)
		if len(parts) != 3 {
			return match
		}
		return "<" + strings.TrimSpace(parts[2]) + "|" + strings.TrimSpace(parts[1]) + ">"
	})

	text = strikeRE.ReplaceAllString(text, `~${1}~`)
	text = italicStarRE.ReplaceAllString(text, `${1}_${2}_${3}`)
	text = italicUndRE.ReplaceAllString(text, `${1}_${2}_${3}`)
	text = boldRE.ReplaceAllString(text, `*${2}*`)

	for token, value := range placeholders {
		text = strings.ReplaceAll(text, token, value)
	}

	return strings.TrimRight(text, " ")
}

func protectInlineCode(text string, placeholders map[string]string) string {
	return inlineCodeRE.ReplaceAllStringFunc(text, func(match string) string {
		token := "\x00CODE" + string(rune(len(placeholders))) + "\x00"
		placeholders[token] = match
		return token
	})
}

func slackIndent(spaces string) string {
	level := len(strings.ReplaceAll(spaces, "\t", "    ")) / 2
	if level == 0 {
		return ""
	}
	return strings.Repeat("  ", level)
}

func isHorizontalRule(text string) bool {
	if len(text) < 3 {
		return false
	}
	char := text[0]
	if char != '-' && char != '*' && char != '_' {
		return false
	}
	for _, r := range text {
		if byte(r) != char && r != ' ' {
			return false
		}
	}
	return true
}

// HTMLPreview returns safe HTML that approximates Slack's rendered output.
func HTMLPreview(slack string) string {
	var b strings.Builder
	lines := strings.Split(slack, "\n")
	inCode := false

	for _, line := range lines {
		if strings.TrimSpace(line) == "```" {
			if inCode {
				b.WriteString("</code></pre>")
				inCode = false
			} else {
				b.WriteString("<pre><code>")
				inCode = true
			}
			continue
		}

		if inCode {
			b.WriteString(html.EscapeString(line))
			b.WriteByte('\n')
			continue
		}

		if strings.TrimSpace(line) == "" {
			b.WriteString("<br>")
			continue
		}

		b.WriteString("<p>")
		b.WriteString(renderInlineHTML(html.EscapeString(line)))
		b.WriteString("</p>")
	}

	if inCode {
		b.WriteString("</code></pre>")
	}

	return b.String()
}

func renderInlineHTML(text string) string {
	codeRE := regexp.MustCompile("`([^`]+)`")
	linkRE := regexp.MustCompile(`&lt;(https?://[^|&]+)\|([^&]+)&gt;`)
	bareLinkRE := regexp.MustCompile(`&lt;(https?://[^&]+)&gt;`)
	boldRE := regexp.MustCompile(`\*([^*]+)\*`)
	italicRE := regexp.MustCompile(`_([^_]+)_`)
	strikeRE := regexp.MustCompile(`~([^~]+)~`)

	text = linkRE.ReplaceAllString(text, `<a href="$1" target="_blank" rel="noreferrer">$2</a>`)
	text = bareLinkRE.ReplaceAllString(text, `<a href="$1" target="_blank" rel="noreferrer">$1</a>`)
	text = codeRE.ReplaceAllString(text, `<code>$1</code>`)
	text = boldRE.ReplaceAllString(text, `<strong>$1</strong>`)
	text = italicRE.ReplaceAllString(text, `<em>$1</em>`)
	text = strikeRE.ReplaceAllString(text, `<s>$1</s>`)

	return text
}
