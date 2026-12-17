package lexer

import (
	"fmt"
	"free-spice/pkg/compiler/frontend/diagnostic"
	"free-spice/pkg/compiler/frontend/netlist/token"
	"free-spice/pkg/compiler/frontend/source"
)

func space(c byte) bool { return c == ' ' || c == '\t' || c == '\r' }
func closeFor(c byte) byte {
	switch c {
	case '(':
		return ')'
	case '{':
		return '}'
	case '[':
		return ']'
	}
	return 0
}
func closing(c byte) bool { return c == ')' || c == '}' || c == ']' }

// Scan tokenizes a logical statement. Operators inside balanced groups are
// preserved verbatim. It does not interpret numeric-looking node names.
func Scan(l source.Fragment) ([]Token, diagnostic.List) {
	var tokens []Token
	var ds diagnostic.List
	text := l.Text
	for i := 0; i < len(text); {
		if space(text[i]) {
			i++
			continue
		}
		start := i
		if text[i] == '=' {
			tokens = append(tokens, token.New(Assign, l, i, i+1))
			i++
			continue
		}
		var stack []byte
		var q byte
		kind := Word
		if text[i] == '"' || text[i] == '\'' {
			kind = Quoted
		}
		for i < len(text) {
			c := text[i]
			if q != 0 {
				if c == '\\' && i+1 < len(text) && (text[i+1] == q || text[i+1] == '\\') {
					i += 2
					continue
				}
				if c == q {
					q = 0
				}
				i++
				continue
			}
			if len(stack) == 0 && (space(c) || c == '=') {
				break
			}
			if c == '"' || c == '\'' {
				q = c
				i++
				continue
			}
			if end := closeFor(c); end != 0 {
				stack = append(stack, end)
			} else if closing(c) {
				if len(stack) == 0 || stack[len(stack)-1] != c {
					ds = append(ds, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "unbalanced-group", Message: fmt.Sprintf("unexpected %q", c), Span: l.Span(i, i+1)})
				} else {
					stack = stack[:len(stack)-1]
				}
			}
			i++
		}
		if q != 0 || len(stack) != 0 {
			ds = append(ds, diagnostic.Diagnostic{Severity: diagnostic.Error, Code: "unterminated-field", Message: "unterminated quote or group", Span: l.Span(start, i)})
		}
		tokens = append(tokens, token.New(kind, l, start, i))
	}
	return tokens, ds
}
