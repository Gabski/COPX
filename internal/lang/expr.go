package lang

import (
	"fmt"
	"strconv"
	"strings"
)

// Truth is three-valued: a comparison with a missing value is Unknown, so that
// neither it nor its negation can fire a rule.
type Truth int

const (
	False Truth = iota
	Unknown
	True
)

// Lookup returns a context value: float64, string or bool.
type Lookup func(path string) (any, bool)

// Expr is a parsed condition.
type Expr interface {
	Eval(Lookup) (Truth, error)
}

// AND is the minimum and OR is the maximum of False < Unknown < True.
type and struct{ l, r Expr }
type or struct{ l, r Expr }
type not struct{ x Expr }

func (e and) Eval(get Lookup) (Truth, error) {
	l, lerr := e.l.Eval(get)
	r, rerr := e.r.Eval(get)
	return min(l, r), firstErr(lerr, rerr)
}

func (e or) Eval(get Lookup) (Truth, error) {
	l, lerr := e.l.Eval(get)
	r, rerr := e.r.Eval(get)
	return max(l, r), firstErr(lerr, rerr)
}

func (e not) Eval(get Lookup) (Truth, error) {
	x, err := e.x.Eval(get)
	return True - x, err
}

func firstErr(a, b error) error {
	if a != nil {
		return a
	}
	return b
}

// ChangedPrefix asks a Lookup whether a path got a new value: it returns a bool
// for ChangedPrefix+path.
const ChangedPrefix = "changed "

// changes is true at the moment a value appears or becomes different.
type changes struct{ path string }

func (e changes) Eval(get Lookup) (Truth, error) {
	v, _ := get(ChangedPrefix + e.path)
	return truth(v == true), nil
}

// known is never Unknown: it is how a rule asks about a missing value.
type known struct{ path string }

func (e known) Eval(get Lookup) (Truth, error) {
	_, ok := get(e.path)
	return truth(ok), nil
}

// operand is either a context path or a constant.
type operand struct {
	path  string
	value any
}

func (o operand) get(get Lookup) (any, bool) {
	if o.path == "" {
		return o.value, true
	}
	return get(o.path)
}

type compare struct {
	op   string
	l, r operand
}

func (c compare) Eval(get Lookup) (Truth, error) {
	l, lok := c.l.get(get)
	r, rok := c.r.get(get)
	if !lok || !rok {
		return Unknown, nil
	}
	if c.op == "contains" {
		ls, lstr := l.(string)
		rs, rstr := r.(string)
		if !lstr || !rstr {
			return Unknown, fmt.Errorf("cannot look for %s in %s, both must be text", Format(r), Format(l))
		}
		return truth(strings.Contains(strings.ToLower(ls), strings.ToLower(rs))), nil
	}
	ln, lnum := l.(float64)
	rn, rnum := r.(float64)
	if lnum && rnum {
		switch c.op {
		case "==":
			return truth(ln == rn), nil
		case "!=":
			return truth(ln != rn), nil
		case "<":
			return truth(ln < rn), nil
		case "<=":
			return truth(ln <= rn), nil
		case ">":
			return truth(ln > rn), nil
		default:
			return truth(ln >= rn), nil
		}
	}
	if fmt.Sprintf("%T", l) == fmt.Sprintf("%T", r) {
		switch c.op {
		case "==":
			return truth(l == r), nil
		case "!=":
			return truth(l != r), nil
		}
	}
	return Unknown, fmt.Errorf("cannot compare %s %s %s", Format(l), c.op, Format(r))
}

// inRange is inclusive. When lo > hi it wraps around, so hour in [21..6] is night.
type inRange struct {
	x      operand
	lo, hi float64
}

func (e inRange) Eval(get Lookup) (Truth, error) {
	v, ok := e.x.get(get)
	if !ok {
		return Unknown, nil
	}
	n, ok := v.(float64)
	if !ok {
		return Unknown, fmt.Errorf("%s is not a number: %s", e.x.path, Format(v))
	}
	if e.lo <= e.hi {
		return truth(n >= e.lo && n <= e.hi), nil
	}
	return truth(n >= e.lo || n <= e.hi), nil
}

func truth(b bool) Truth {
	if b {
		return True
	}
	return False
}

// Format renders a context value for messages.
func Format(v any) string {
	if n, ok := v.(float64); ok {
		return strconv.FormatFloat(n, 'f', -1, 64)
	}
	return fmt.Sprint(v)
}

// Arg is an action argument: a number, a bool, or a string with ${path} parts.
type Arg struct{ Value any }

// Render fills ${path} placeholders; a missing value becomes "?".
func (a Arg) Render(get Lookup) any {
	s, ok := a.Value.(string)
	if !ok {
		return a.Value
	}
	var out strings.Builder
	for _, p := range splitTemplate(s) {
		if p.path == "" {
			out.WriteString(p.text)
		} else if v, ok := get(p.path); ok {
			out.WriteString(Format(v))
		} else {
			out.WriteString("?")
		}
	}
	return out.String()
}

type part struct{ text, path string }

func splitTemplate(s string) []part {
	var parts []part
	for {
		before, rest, found := strings.Cut(s, "${")
		if !found {
			return append(parts, part{text: s})
		}
		path, after, closed := strings.Cut(rest, "}")
		if !closed {
			return append(parts, part{text: s})
		}
		parts = append(parts, part{text: before}, part{path: contextPath(path)})
		s = after
	}
}

// contextPath accepts both ctx.system.network and system.network.
func contextPath(p string) string { return strings.TrimPrefix(strings.TrimSpace(p), "ctx.") }
