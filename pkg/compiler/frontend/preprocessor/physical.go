package preprocessor

import "strings"

// physicalLine uses offsets in the original source. End excludes LF, but
// includes any CR; whitespace trimming is a separate operation.
type physicalLine struct{ start, end, next int }

func readPhysical(text string, off int) physicalLine {
	end := strings.IndexByte(text[off:], '\n')
	if end < 0 {
		return physicalLine{off, len(text), len(text)}
	}
	end += off
	return physicalLine{off, end, end + 1}
}

func space(b byte) bool { return b == ' ' || b == '\t' || b == '\r' }

func trim(text string, lo, hi int) (int, int) {
	for lo < hi && space(text[lo]) {
		lo++
	}
	for hi > lo && space(text[hi-1]) {
		hi--
	}
	return lo, hi
}
