package lang

import (
	"fmt"
	"slices"
	"strings"
)

// Type describes the values of one context field.
type Type struct {
	Kind     string   // "number", "string" or "bool"
	Enum     []string // allowed strings, empty means any
	Ranged   bool
	Min, Max float64
}

// Field is a context value declared in a context block.
type Field struct {
	Path string
	Type Type
	Pos  string
}

// Check reports why a value does not fit the type.
func (t Type) Check(value any) error {
	switch v := value.(type) {
	case float64:
		if t.Kind == "number" {
			if t.Ranged && (v < t.Min || v > t.Max) {
				return fmt.Errorf("%s is outside [%s..%s]", Format(v), Format(t.Min), Format(t.Max))
			}
			return nil
		}
	case string:
		if t.Kind == "string" {
			if len(t.Enum) > 0 && !slices.Contains(t.Enum, v) {
				return fmt.Errorf("%q is not one of %s", v, strings.Join(t.Enum, ", "))
			}
			return nil
		}
	case bool:
		if t.Kind == "bool" {
			return nil
		}
	}
	return fmt.Errorf("%s is not a %s", Format(value), t.Kind)
}

// CheckUse rejects a comparison that can never work for this type.
func (t Type) CheckUse(u Use) error {
	switch u.Op {
	case "", "known", "changes":
		return nil
	case "==", "!=":
	case "contains":
		if _, ok := u.Value.(string); t.Kind != "string" || (u.Value != nil && !ok) {
			return fmt.Errorf("%s: \"contains\" works only with text", u.Path)
		}
		return nil
	default:
		if t.Kind != "number" {
			return fmt.Errorf("%s is a %s, %q works only with numbers", u.Path, t.Kind, u.Op)
		}
	}
	if u.Value == nil {
		return nil
	}
	// A constant outside the declared range is a valid threshold.
	t.Ranged = false
	if err := t.Check(u.Value); err != nil {
		return fmt.Errorf("%s: %w", u.Path, err)
	}
	return nil
}

// parseContext reads: context Name { group: { field: Type, ... } ... }
func (p *parser) parseContext() ([]Field, error) {
	if _, err := p.word("a context name"); err != nil {
		return nil, err
	}
	if err := p.expect("{"); err != nil {
		return nil, err
	}
	var fields []Field
	for !p.accept("}") {
		group, err := p.word("a source name")
		if err != nil {
			return nil, err
		}
		if err := p.expect(":", "{"); err != nil {
			return nil, err
		}
		for !p.accept("}") {
			start := p.peek()
			name, err := p.word("a field name")
			if err != nil {
				return nil, err
			}
			if err := p.expect(":"); err != nil {
				return nil, err
			}
			t, err := p.parseType()
			if err != nil {
				return nil, err
			}
			fields = append(fields, Field{group + "." + name, t, fmt.Sprintf("%s:%d", p.file, start.line)})
			p.accept(",")
		}
		p.accept(",")
	}
	return fields, nil
}

// parseType reads String, Bool, Int, Float [in [a..b]] or Enum("a","b"), with an
// optional "?" that marks a value the source may leave out.
func (p *parser) parseType() (t Type, err error) {
	start := p.peek()
	name, err := p.word("a type")
	if err != nil {
		return t, err
	}
	switch name {
	case "String":
		t.Kind = "string"
	case "Bool":
		t.Kind = "bool"
	case "Int", "Float":
		t.Kind = "number"
		if p.accept("in") {
			t.Ranged = true
			if err = p.expect("["); err != nil {
				return t, err
			}
			if t.Min, err = p.number(); err != nil {
				return t, err
			}
			if err = p.expect(".."); err != nil {
				return t, err
			}
			if t.Max, err = p.number(); err != nil {
				return t, err
			}
			if err = p.expect("]"); err != nil {
				return t, err
			}
		}
	case "Enum":
		t.Kind = "string"
		if err = p.expect("("); err != nil {
			return t, err
		}
		for !p.accept(")") {
			v := p.next()
			if v.kind != tString {
				return t, p.unexpected(v, "a quoted value")
			}
			t.Enum = append(t.Enum, v.text)
			p.accept(",")
		}
	default:
		return t, p.errorf(start, "unknown type %q", name)
	}
	p.accept("?")
	return t, nil
}
