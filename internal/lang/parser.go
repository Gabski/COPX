package lang

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// File holds everything declared in one .copx file.
type File struct {
	Rules        []Rule
	Transactions []Transaction
	Policies     []Policy
	Tests        []Test
	Fields       []Field
}

// Call is an action with its arguments.
type Call struct {
	Name string
	Args []Arg
}

// Write is REMEMBER name = value [FORGET AFTER d], or FORGET name. What is
// remembered is read back as memory.name.
type Write struct {
	Name   string
	Forget bool
	Value  Arg
	From   string        // context path to copy, instead of Value
	After  time.Duration // forget when the rule has not been true for this long
	Pos    string        // file:line
}

// Use is one read of a context value, kept for type checking. Op is empty for a
// placeholder or a copied value; Value is nil when there is no constant to compare with.
type Use struct {
	Path  string
	Op    string
	Value any
	Pos   string // file:line
}

// Rule is one RULE block. It runs either Calls and Writes, or a Transaction.
type Rule struct {
	Name        string
	Priority    int
	When        Expr
	For         time.Duration // how long When must stay true
	Calls       []Call
	Writes      []Write
	Transaction string
	Policies    []string // ENFORCING
	Uses        []Use
	Pos         string
	Source      string // the lines of the block, as written
}

// Transaction is a saga: Compensate[i] undoes Try[i].
type Transaction struct {
	Name       string
	Try        []Call
	Compensate []Call
	Uses       []Use
	Pos        string
}

// Policy forbids actions under conditions.
type Policy struct {
	Name   string
	Forbid []Forbid
	Uses   []Use
	Pos    string
}

// Forbid blocks Action while If holds.
type Forbid struct {
	Action string
	If     Expr
}

// Test runs the rules against a given context.
type Test struct {
	Name   string
	Time   time.Time // zero when not given
	Given  map[string]any
	Expect []Expect
	Uses   []Use
	Pos    string
}

// Expect says whether an action should fire, or which condition should hold
// after the rules ran.
type Expect struct {
	Call  *Call
	Fired bool
	State Expr
	Pos   string // file:line
}

// Words from the language design that the interpreter does not run yet.
var planned = []string{
	"SLO", "BUDGET", "RESOLVE", "AGENTS", "PROPOSE", "DECIDE", "SIMULATE",
	"source", "type", "enum", "record", "WITHIN", "DURING", "UNTIL", "WITH",
}

type parser struct {
	file   string
	tokens []token
	i      int
	uses   []Use // of the declaration being parsed
}

// Parse reads one file. Anything it does not understand is an error.
func Parse(file, src string) (File, error) {
	var f File
	tokens, err := lex(file, src)
	if err != nil {
		return f, err
	}
	p := &parser{file: file, tokens: tokens}
	for err == nil && p.peek().kind != tEOF {
		start := p.peek()
		pos := fmt.Sprintf("%s:%d", file, start.line)
		p.uses = nil
		switch {
		case p.accept("RULE"):
			var r Rule
			r, err = p.parseRule()
			r.Pos, r.Uses = pos, p.uses
			if err == nil {
				lines := strings.Split(src, "\n")[start.line-1 : p.tokens[p.i-1].line]
				r.Source = strings.TrimSpace(strings.Join(lines, "\n"))
			}
			f.Rules = append(f.Rules, r)
		case p.accept("TRANSACTION"):
			var t Transaction
			t, err = p.parseTransaction()
			t.Pos, t.Uses = pos, p.uses
			f.Transactions = append(f.Transactions, t)
		case p.accept("POLICY"):
			var pol Policy
			pol, err = p.parsePolicy()
			pol.Pos, pol.Uses = pos, p.uses
			f.Policies = append(f.Policies, pol)
		case p.accept("TEST"):
			var t Test
			t, err = p.parseTest()
			t.Pos, t.Uses = pos, p.uses
			f.Tests = append(f.Tests, t)
		case p.accept("context"):
			var fields []Field
			fields, err = p.parseContext()
			f.Fields = append(f.Fields, fields...)
		default:
			err = p.unexpected(start, "RULE, TRANSACTION, POLICY, TEST or context")
		}
	}
	return f, err
}

func (p *parser) peek() token { return p.tokens[p.i] }

func (p *parser) next() token {
	t := p.tokens[p.i]
	if t.kind != tEOF {
		p.i++
	}
	return t
}

// accept consumes the next token if it is this word or symbol.
func (p *parser) accept(text string) bool {
	if t := p.peek(); (t.kind == tWord || t.kind == tSymbol) && t.text == text {
		p.next()
		return true
	}
	return false
}

func (p *parser) errorf(t token, format string, args ...any) error {
	return fmt.Errorf("%s:%d:%d: %s", p.file, t.line, t.col, fmt.Sprintf(format, args...))
}

func (p *parser) unexpected(t token, want string) error {
	if t.kind == tWord && slices.Contains(planned, t.text) {
		return p.errorf(t, "%s is not supported yet", t.text)
	}
	return p.errorf(t, "expected %s, got %s", want, t)
}

func (p *parser) expect(texts ...string) error {
	for _, text := range texts {
		if !p.accept(text) {
			return p.unexpected(p.peek(), strconv.Quote(text))
		}
	}
	return nil
}

func (p *parser) word(want string) (string, error) {
	t := p.next()
	if t.kind != tWord {
		return "", p.unexpected(t, want)
	}
	return t.text, nil
}

func (p *parser) number() (float64, error) {
	t := p.next()
	if t.kind != tNumber {
		return 0, p.unexpected(t, "a number")
	}
	return strconv.ParseFloat(t.text, 64)
}

// use records a read of a context value.
func (p *parser) use(t token, path, op string, value any) {
	p.uses = append(p.uses, Use{path, op, value, fmt.Sprintf("%s:%d", p.file, t.line)})
}

func (p *parser) parseRule() (r Rule, err error) {
	if r.Name, err = p.word("a rule name"); err != nil {
		return r, err
	}
	if p.accept("PRIORITY") {
		t := p.next()
		if r.Priority, err = strconv.Atoi(t.text); err != nil {
			return r, p.errorf(t, "PRIORITY needs a whole number, got %s", t)
		}
	}
	if err = p.expect(":", "WHEN"); err != nil {
		return r, err
	}
	if r.When, err = p.parseOr(); err != nil {
		return r, err
	}
	if p.accept("FOR") {
		if r.For, err = p.duration("FOR"); err != nil {
			return r, err
		}
	}
	if err = p.expect("DO"); err != nil {
		return r, err
	}
	// An action has a dot (ui.log_info); a transaction name does not.
	if t := p.peek(); t.kind == tWord && !strings.Contains(t.text, ".") && t.text != "REMEMBER" && t.text != "FORGET" {
		r.Transaction = p.next().text
	} else if err = p.parseDo(&r); err != nil {
		return r, err
	}
	for p.accept("ENFORCING") {
		name, err := p.word("a policy name")
		if err != nil {
			return r, err
		}
		r.Policies = append(r.Policies, name)
	}
	return r, nil
}

// parseDo reads actions and memory writes separated by semicolons.
func (p *parser) parseDo(r *Rule) error {
	for {
		t := p.peek()
		switch {
		case p.accept("REMEMBER"):
			w, err := p.parseRemember(t)
			if err != nil {
				return err
			}
			r.Writes = append(r.Writes, w)
		case p.accept("FORGET"):
			name, err := p.memoryName()
			if err != nil {
				return err
			}
			r.Writes = append(r.Writes, Write{Name: name, Forget: true, Pos: fmt.Sprintf("%s:%d", p.file, t.line)})
		default:
			call, err := p.parseCall()
			if err != nil {
				return err
			}
			r.Calls = append(r.Calls, call)
		}
		if !p.accept(";") {
			return nil
		}
	}
}

func (p *parser) memoryName() (string, error) {
	t := p.peek()
	name, err := p.word("a name to remember")
	if err == nil && strings.Contains(name, ".") {
		err = p.errorf(t, "a remembered name has no dot, it is read back as memory.name")
	}
	return name, err
}

func (p *parser) parseRemember(start token) (w Write, err error) {
	w.Pos = fmt.Sprintf("%s:%d", p.file, start.line)
	if w.Name, err = p.memoryName(); err != nil {
		return w, err
	}
	if err = p.expect("="); err != nil {
		return w, err
	}
	t := p.peek()
	v, err := p.parseOperand()
	if err != nil {
		return w, err
	}
	if v.path != "" {
		w.From = v.path
		p.use(t, v.path, "", nil)
	} else {
		p.placeholders(t, v.value)
		w.Value = Arg{v.value}
	}
	if p.accept("FORGET") {
		if err = p.expect("AFTER"); err != nil {
			return w, err
		}
		w.After, err = p.duration("FORGET AFTER")
	}
	return w, err
}

func (p *parser) duration(after string) (time.Duration, error) {
	t := p.next()
	d, err := time.ParseDuration(t.text)
	if err != nil || t.kind != tDuration || d <= 0 {
		return 0, p.errorf(t, "%s needs a duration such as 30s, got %s", after, t)
	}
	return d, nil
}

// placeholders records the ${path} reads of a text.
func (p *parser) placeholders(t token, value any) {
	if s, ok := value.(string); ok {
		for _, part := range splitTemplate(s) {
			if part.path != "" {
				p.use(t, part.path, "", nil)
			}
		}
	}
}

func (p *parser) parseTransaction() (t Transaction, err error) {
	start := p.peek()
	if t.Name, err = p.word("a transaction name"); err != nil {
		return t, err
	}
	if err = p.expect(":", "TRY", ":"); err != nil {
		return t, err
	}
	if t.Try, err = p.parseCalls(); err != nil {
		return t, err
	}
	if err = p.expect("COMPENSATE", ":"); err != nil {
		return t, err
	}
	if t.Compensate, err = p.parseCalls(); err != nil {
		return t, err
	}
	if len(t.Try) != len(t.Compensate) {
		return t, p.errorf(start, "%s has %d TRY steps but %d COMPENSATE steps; each step needs its own", t.Name, len(t.Try), len(t.Compensate))
	}
	return t, nil
}

// parseCalls reads actions separated by optional semicolons.
func (p *parser) parseCalls() ([]Call, error) {
	var calls []Call
	for {
		call, err := p.parseCall()
		if err != nil {
			return nil, err
		}
		calls = append(calls, call)
		p.accept(";")
		if t := p.peek(); t.kind != tWord || !strings.Contains(t.text, ".") {
			return calls, nil
		}
	}
}

func (p *parser) parseCall() (c Call, err error) {
	if c.Name, err = p.word("an action such as ui.log_info(...)"); err != nil {
		return c, err
	}
	if err = p.expect("("); err != nil {
		return c, err
	}
	for !p.accept(")") {
		if len(c.Args) > 0 {
			if err = p.expect(","); err != nil {
				return c, err
			}
		}
		t := p.peek()
		v, err := p.parseOperand()
		if err != nil {
			return c, err
		}
		if v.path != "" {
			return c, p.errorf(t, "use \"${%s}\" to pass a context value", v.path)
		}
		p.placeholders(t, v.value)
		c.Args = append(c.Args, Arg{v.value})
	}
	return c, nil
}

func (p *parser) parsePolicy() (pol Policy, err error) {
	if pol.Name, err = p.word("a policy name"); err != nil {
		return pol, err
	}
	if err = p.expect("{"); err != nil {
		return pol, err
	}
	for !p.accept("}") {
		var f Forbid
		if err = p.expect("FORBID"); err != nil {
			return pol, err
		}
		if f.Action, err = p.word("an action name"); err != nil {
			return pol, err
		}
		if err = p.expect("IF"); err != nil {
			return pol, err
		}
		if f.If, err = p.parseOr(); err != nil {
			return pol, err
		}
		pol.Forbid = append(pol.Forbid, f)
	}
	return pol, nil
}

func (p *parser) parseTest() (t Test, err error) {
	name := p.next()
	if name.kind != tString {
		return t, p.unexpected(name, "a test name in quotes")
	}
	t.Name, t.Given = name.text, map[string]any{}
	if err = p.expect(":", "GIVEN"); err != nil {
		return t, err
	}
	for more := true; more; more = p.accept(",") {
		key := p.peek()
		path, err := p.word("a context value or time")
		if err != nil {
			return t, err
		}
		if err = p.expect("="); err != nil {
			return t, err
		}
		at := p.peek()
		v, err := p.parseOperand()
		if err != nil {
			return t, err
		}
		if path == "time" {
			s, _ := v.value.(string)
			if t.Time, err = time.Parse(time.RFC3339, s); err != nil {
				return t, p.errorf(at, "time needs a value such as \"2025-10-14T02:30:00+02:00\"")
			}
			continue
		}
		if v.path != "" || !strings.Contains(path, ".") {
			return t, p.errorf(key, "GIVEN needs source.field=value")
		}
		t.Given[contextPath(path)] = v.value
	}
	for at := p.peek(); p.accept("EXPECT"); at = p.peek() {
		e := Expect{Pos: fmt.Sprintf("%s:%d", p.file, at.line)}
		// A name followed by "(" is an action, anything else is a condition.
		if p.peek().kind == tWord && p.tokens[p.i+1].text == "(" {
			call, err := p.parseCall()
			if err != nil {
				return t, err
			}
			e.Call = &call
			if err = p.expect("=="); err != nil {
				return t, err
			}
			switch outcome := p.next(); outcome.text {
			case "fired":
				e.Fired = true
			case "not_fired":
			default:
				return t, p.unexpected(outcome, "fired or not_fired")
			}
		} else if e.State, err = p.parseOr(); err != nil {
			return t, err
		}
		t.Expect = append(t.Expect, e)
	}
	if len(t.Expect) == 0 {
		return t, p.unexpected(p.peek(), "\"EXPECT\"")
	}
	return t, nil
}

func (p *parser) parseOr() (Expr, error) {
	l, err := p.parseAnd()
	for err == nil && p.accept("OR") {
		var r Expr
		r, err = p.parseAnd()
		l = or{l, r}
	}
	return l, err
}

func (p *parser) parseAnd() (Expr, error) {
	l, err := p.parseNot()
	for err == nil && p.accept("AND") {
		var r Expr
		r, err = p.parseNot()
		l = and{l, r}
	}
	return l, err
}

func (p *parser) parseNot() (Expr, error) {
	if p.accept("NOT") {
		x, err := p.parseNot()
		return not{x}, err
	}
	for _, word := range []string{"KNOWN", "CHANGES"} {
		if t := p.peek(); p.accept(word) {
			return p.parseAbout(t)
		}
	}
	if p.accept("(") {
		x, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		return x, p.expect(")")
	}
	return p.parseComparison()
}

// parseAbout reads the path after KNOWN or CHANGES.
func (p *parser) parseAbout(keyword token) (Expr, error) {
	t := p.next()
	if t.kind != tWord || !strings.Contains(t.text, ".") {
		return nil, p.errorf(t, "%s needs a context value such as agent.task", keyword.text)
	}
	path := contextPath(t.text)
	p.use(t, path, strings.ToLower(keyword.text), nil)
	if keyword.text == "KNOWN" {
		return known{path}, nil
	}
	return changes{path}, nil
}

func (p *parser) parseComparison() (Expr, error) {
	first := p.peek()
	l, err := p.parseOperand()
	if err != nil {
		return nil, err
	}
	if p.accept("in") {
		return p.parseRange(first, l)
	}
	op := p.next()
	symbol := op.kind == tSymbol && slices.Contains([]string{"==", "!=", "<", "<=", ">", ">="}, op.text)
	if !symbol && !(op.kind == tWord && op.text == "contains") {
		return nil, p.unexpected(op, "a comparison (== != < <= > >= in contains)")
	}
	r, err := p.parseOperand()
	if err != nil {
		return nil, err
	}
	if l.path == "" && r.path == "" {
		return nil, p.errorf(first, "comparison needs a context value such as system.cpu_percent")
	}
	if l.path != "" {
		p.use(first, l.path, op.text, r.value)
	}
	if r.path != "" {
		p.use(first, r.path, op.text, l.value)
	}
	return compare{op.text, l, r}, nil
}

func (p *parser) parseRange(first token, x operand) (Expr, error) {
	if x.path == "" {
		return nil, p.errorf(first, "\"in\" needs a context value on the left")
	}
	p.use(first, x.path, "in", nil)
	e := inRange{x: x}
	var err error
	if err = p.expect("["); err != nil {
		return nil, err
	}
	if e.lo, err = p.number(); err != nil {
		return nil, err
	}
	if err = p.expect(".."); err != nil {
		return nil, err
	}
	if e.hi, err = p.number(); err != nil {
		return nil, err
	}
	return e, p.expect("]")
}

// parseOperand reads a number, a string, true/false, a dotted context path,
// or a bare word, which is an enum value such as offline.
func (p *parser) parseOperand() (operand, error) {
	t := p.next()
	switch t.kind {
	case tNumber:
		n, err := strconv.ParseFloat(t.text, 64)
		return operand{value: n}, err
	case tString:
		return operand{value: t.text}, nil
	case tWord:
		switch {
		case t.text == "true" || t.text == "false":
			return operand{value: t.text == "true"}, nil
		case strings.Contains(t.text, "."):
			return operand{path: contextPath(t.text)}, nil
		case !slices.Contains(planned, t.text):
			return operand{value: t.text}, nil
		}
	}
	return operand{}, p.unexpected(t, "a value")
}
