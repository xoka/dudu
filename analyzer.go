package dudu

import (
	"go/token"
	"strings"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

func newAnalyzer(cfg config) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: AnalyzerName,
		Doc:  "reports deferred work markers written as TODO(...) and optionally every TODO marker",
		Run: func(pass *analysis.Pass) (any, error) {
			run(pass, cfg)
			return nil, nil
		},
	}
}

func run(pass *analysis.Pass, cfg config) {
	for _, file := range pass.Files {
		for _, group := range file.Comments {
			for _, comment := range group.List {
				findings := scanComment(comment.Text, cfg)
				for _, finding := range findings {
					pass.Report(analysis.Diagnostic{
						Pos:      comment.Pos() + token.Pos(finding.start),
						End:      comment.Pos() + token.Pos(finding.end),
						Category: finding.category,
						Message:  finding.message,
					})
				}
			}
		}
	}
}

type finding struct {
	start    int
	end      int
	category string
	message  string
}

func scanComment(text string, cfg config) []finding {
	var findings []finding

	for offset := 0; offset < len(text); {
		idx := nextTODO(text, offset, cfg.caseSensitive)
		if idx < 0 {
			break
		}

		match := parseTODO(text, idx, cfg)
		if shouldReport(match, cfg.mode) {
			findings = append(findings, finding{
				start:    idx,
				end:      match.end,
				category: match.category(),
				message:  match.message(),
			})
		}

		if match.end > idx {
			offset = match.end
			continue
		}
		offset = idx + len("TODO")
	}

	return findings
}

type todoMatch struct {
	start            int
	end              int
	structured       bool
	hasClosingParen  bool
	body             string
	bodyPreview      string
	missingTerms     []string
	minContentLength int
}

func parseTODO(text string, start int, cfg config) todoMatch {
	match := todoMatch{
		start:            start,
		end:              start + len("TODO"),
		minContentLength: cfg.minContentLength,
	}

	openParen := start + len("TODO")
	if openParen >= len(text) || text[openParen] != '(' {
		return match
	}

	match.structured = true
	closeParen := findClosingParen(text, openParen)
	if closeParen < 0 {
		return match
	}

	match.hasClosingParen = true
	match.end = closeParen + 1
	match.body = strings.TrimSpace(text[openParen+1 : closeParen])
	match.bodyPreview = oneLine(match.body)
	match.missingTerms = missingRequiredTerms(match.body, cfg)

	return match
}

func shouldReport(match todoMatch, mode string) bool {
	return mode == modeAll || match.structured
}

func (m todoMatch) valid() bool {
	return m.structured &&
		m.hasClosingParen &&
		utf8.RuneCountInString(m.body) >= m.minContentLength &&
		len(m.missingTerms) == 0
}

func (m todoMatch) category() string {
	if m.valid() {
		return "dudu/structured"
	}
	return "dudu/invalid"
}

func (m todoMatch) message() string {
	if !m.structured {
		return "dudu: unstructured TODO found; use TODO(<summary, reason, unblock condition>) or remove it"
	}

	if !m.hasClosingParen {
		return "dudu: invalid TODO marker: missing closing ')'"
	}

	if utf8.RuneCountInString(m.body) < m.minContentLength {
		return "dudu: invalid TODO marker: empty body; use TODO(<summary, reason, unblock condition>)"
	}

	if len(m.missingTerms) > 0 {
		return "dudu: invalid TODO marker: missing required terms: " + strings.Join(m.missingTerms, ", ")
	}

	return "dudu: structured TODO found: " + m.bodyPreview
}

func nextTODO(text string, offset int, caseSensitive bool) int {
	for i := offset; i+len("TODO") <= len(text); i++ {
		if !hasTODOAt(text, i, caseSensitive) {
			continue
		}
		if !hasWordBoundary(text, i, i+len("TODO")) {
			continue
		}
		return i
	}

	return -1
}

func hasTODOAt(text string, idx int, caseSensitive bool) bool {
	if idx+len("TODO") > len(text) {
		return false
	}

	if caseSensitive {
		return text[idx:idx+len("TODO")] == "TODO"
	}

	return equalASCIIFold(text[idx], 'T') &&
		equalASCIIFold(text[idx+1], 'O') &&
		equalASCIIFold(text[idx+2], 'D') &&
		equalASCIIFold(text[idx+3], 'O')
}

func hasWordBoundary(text string, start, end int) bool {
	if start > 0 && isWordByte(text[start-1]) {
		return false
	}
	if end < len(text) && isWordByte(text[end]) {
		return false
	}
	return true
}

func isWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') ||
		(b >= 'A' && b <= 'Z') ||
		(b >= '0' && b <= '9') ||
		b == '_'
}

func equalASCIIFold(a, b byte) bool {
	if a >= 'a' && a <= 'z' {
		a -= 'a' - 'A'
	}
	if b >= 'a' && b <= 'z' {
		b -= 'a' - 'A'
	}
	return a == b
}

func findClosingParen(text string, openParen int) int {
	depth := 0
	for i := openParen; i < len(text); i++ {
		switch text[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}

	return -1
}

func missingRequiredTerms(body string, cfg config) []string {
	if len(cfg.requiredTerms) == 0 {
		return nil
	}

	haystack := body
	if !cfg.caseSensitive {
		haystack = strings.ToLower(haystack)
	}

	var missing []string
	for _, term := range cfg.requiredTerms {
		needle := term
		if !cfg.caseSensitive {
			needle = strings.ToLower(needle)
		}
		if !strings.Contains(haystack, needle) {
			missing = append(missing, term)
		}
	}

	return missing
}

func oneLine(text string) string {
	compact := strings.Join(strings.Fields(text), " ")
	if len(compact) <= 180 {
		return compact
	}

	return compact[:177] + "..."
}
