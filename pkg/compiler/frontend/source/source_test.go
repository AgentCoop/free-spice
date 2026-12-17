package source

import "testing"

func TestPosition(t *testing.T) {
	s := New("test.cir", "ab\r\ncd\n")
	for _, tc := range []struct{ offset, line, col int }{{0, 1, 1}, {2, 1, 3}, {4, 2, 1}, {5, 2, 2}, {7, 3, 1}, {99, 3, 1}, {-1, 1, 1}} {
		p := s.Position(tc.offset)
		if p.Line != tc.line || p.Column != tc.col {
			t.Errorf("position(%d)=%+v", tc.offset, p)
		}
	}
}
