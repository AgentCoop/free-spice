package preprocessor

import "strings"

// commentState follows quotes and balanced delimiters across continued
// physical lines. Syntax diagnostics for malformed groups belong to the lexer.
type commentState struct {
	quote byte
	stack []byte
}

func (s *commentState) reset() { s.quote = 0; s.stack = s.stack[:0] }

func (s *commentState) end(text string, lo, hi int, markers string) int {
	for i := lo; i < hi; i++ {
		b := text[i]
		if s.quote != 0 {
			if b == '\\' && i+1 < hi && (text[i+1] == s.quote || text[i+1] == '\\') {
				i++
				continue
			}
			if b == s.quote {
				s.quote = 0
			}
			continue
		}
		if b == '"' || b == '\'' {
			s.quote = b
			continue
		}
		if len(s.stack) == 0 && strings.IndexByte(markers, b) >= 0 {
			return i
		}
		switch b {
		case '(':
			s.stack = append(s.stack, ')')
		case '{':
			s.stack = append(s.stack, '}')
		case '[':
			s.stack = append(s.stack, ']')
		case ')', '}', ']':
			if len(s.stack) > 0 && s.stack[len(s.stack)-1] == b {
				s.stack = s.stack[:len(s.stack)-1]
			}
		}
	}
	return hi
}
