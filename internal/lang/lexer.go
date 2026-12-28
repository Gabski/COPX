// Package lang parses and evaluates .copx rule files.
package lang

import (
	"fmt"
	"strings"
	"unicode"
)

type kind int

const (
	tEOF kind = iota
	tWord
	tNumber
	tDuration
	tString
	tSymbol
)

type token struct {
	kind      kind
	text      string
	line, col int
}

func (t token) String() string {
	switch t.kind {
	case tEOF:
		return "end of file"
	case tString:
		return fmt.Sprintf("string %q", t.text)
	}
	return fmt.Sprintf("%q", t.text)
}

// Longer symbols come first so that "<=" is not read as "<".
var symbols = []string{"==", "!=", "<=", ">=", "..", "<", ">", "(", ")", "[", "]", "{", "}", ",", ":", ";", "?", "="}

func lex(file, src string) ([]token, error) {
	var out []token
	r := []rune(src)
	i, line, col := 0, 1, 1
	advance := func(n int) {
		for ; n > 0; n-- {
			if r[i] == '\n' {
				line, col = line+1, 1
			} else {
				col++
			}
			i++
		}
	}
	at := func(j int) rune {
		if j < len(r) {
			return r[j]
		}
		return 0
	}
	isWord := func(c rune) bool { return c == '_' || unicode.IsLetter(c) || unicode.IsDigit(c) }

next:
	for i < len(r) {
		c := r[i]
		start := token{line: line, col: col}
		switch {
		case unicode.IsSpace(c):
			advance(1)
		case c == '#' || (c == '/' && at(i+1) == '/'):
			for i < len(r) && r[i] != '\n' {
				advance(1)
			}
		case c == '"' || c == '\'':
			var s strings.Builder
			advance(1)
			for i < len(r) && r[i] != c && r[i] != '\n' {
				if r[i] == '\\' && (at(i+1) == c || at(i+1) == '\\') {
					advance(1)
				}
				s.WriteRune(r[i])
				advance(1)
			}
			if at(i) != c {
				return nil, fmt.Errorf("%s:%d:%d: unterminated string", file, start.line, start.col)
			}
			advance(1)
			start.kind, start.text = tString, s.String()
			out = append(out, start)
		case unicode.IsDigit(c) || (c == '-' && unicode.IsDigit(at(i+1))):
			j := i + 1
			for unicode.IsDigit(at(j)) {
				j++
			}
			// "21..6" is a range, "0.3" is a decimal.
			if at(j) == '.' && unicode.IsDigit(at(j+1)) {
				for j++; unicode.IsDigit(at(j)); j++ {
				}
			}
			start.kind = tNumber
			if unicode.IsLetter(at(j)) { // 30s, 5m, 1m30s
				for start.kind = tDuration; isWord(at(j)); j++ {
				}
			}
			start.text = string(r[i:j])
			advance(j - i)
			out = append(out, start)
		case isWord(c):
			// A word includes its dotted path: system.cpu_percent.
			j := i
			for isWord(at(j)) || (at(j) == '.' && isWord(at(j+1))) {
				j++
			}
			start.kind, start.text = tWord, string(r[i:j])
			advance(j - i)
			out = append(out, start)
		default:
			for _, s := range symbols {
				if strings.HasPrefix(string(r[i:min(i+2, len(r))]), s) {
					start.kind, start.text = tSymbol, s
					advance(len(s))
					out = append(out, start)
					continue next
				}
			}
			return nil, fmt.Errorf("%s:%d:%d: unexpected character %q", file, line, col, c)
		}
	}
	return append(out, token{kind: tEOF, line: line, col: col}), nil
}
