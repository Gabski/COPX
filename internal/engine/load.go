package engine

import (
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/BurntSushi/toml"

	"copx/internal/lang"
)

type config struct {
	Project  struct{ Name, Version string }
	Rules    struct{ Paths []string }
	Contexts struct{ Paths []string }
	Tests    struct{ Paths []string }
	// Refresh intervals by source name.
	Policies struct {
		RefreshInterval map[string]string `toml:"refresh_interval"`
	}
	Sources map[string]struct {
		Command  []string
		Interval string
	}
	Actions map[string]struct {
		Command []string
		// Actions with the same resource conflict with each other.
		Resource string
	}
}

type loader struct {
	dir        string
	cfg        config
	out        io.Writer
	file       lang.File
	schema     map[string]lang.Type
	actions    map[string]action // declared in copx.toml
	remembered map[string]bool   // names some rule writes with REMEMBER
}

// Load reads copx.toml and every .copx file it lists. Actions write to out.
func Load(dir string, out io.Writer, log *slog.Logger) (*Engine, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	l := &loader{dir: dir, out: out, schema: map[string]lang.Type{}, actions: map[string]action{}, remembered: map[string]bool{}}
	meta, err := toml.DecodeFile(filepath.Join(dir, "copx.toml"), &l.cfg)
	if err != nil {
		return nil, fmt.Errorf("copx.toml: %w", err)
	}
	if unknown := meta.Undecoded(); len(unknown) > 0 {
		return nil, fmt.Errorf("copx.toml: unknown setting %q", unknown[0].String())
	}
	for name, a := range l.cfg.Actions {
		if len(a.Command) == 0 {
			return nil, fmt.Errorf("copx.toml: action %q has no command", name)
		}
		l.actions[name] = commandAction(dir, a.Command, out)
	}
	if err := l.readFiles(); err != nil {
		return nil, err
	}
	if err := l.buildSchema(); err != nil {
		return nil, err
	}

	e := &Engine{state: map[string]any{}, schema: l.schema, log: log}
	used := map[string]bool{}
	if e.rules, err = l.rules(used); err != nil {
		return nil, err
	}
	var watched []string
	for _, r := range e.rules {
		for _, path := range r.watch {
			if !slices.Contains(watched, path) {
				watched = append(watched, path)
			}
		}
	}
	e.memory = newMemory(watched)
	if e.tests, err = l.tests(); err != nil {
		return nil, err
	}
	e.sources, err = l.sources(used)
	return e, err
}

// readFiles parses the files of all three path lists into one set of declarations.
func (l *loader) readFiles() error {
	seen := map[string]bool{}
	for _, pattern := range slices.Concat(l.cfg.Contexts.Paths, l.cfg.Rules.Paths, l.cfg.Tests.Paths) {
		files, err := filepath.Glob(filepath.Join(l.dir, pattern))
		if err != nil {
			return fmt.Errorf("copx.toml: path %q: %w", pattern, err)
		}
		for _, file := range files {
			if seen[file] {
				continue
			}
			seen[file] = true
			src, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			shown, err := filepath.Rel(l.dir, file)
			if err != nil {
				return err
			}
			f, err := lang.Parse(shown, string(src))
			if err != nil {
				return err
			}
			l.file.Rules = append(l.file.Rules, f.Rules...)
			l.file.Transactions = append(l.file.Transactions, f.Transactions...)
			l.file.Policies = append(l.file.Policies, f.Policies...)
			l.file.Tests = append(l.file.Tests, f.Tests...)
			l.file.Fields = append(l.file.Fields, f.Fields...)
		}
	}
	return nil
}

func (l *loader) plugin(name string) bool {
	_, ok := l.cfg.Sources[name]
	return ok
}

// buildSchema joins the types of built-in sources with the context blocks.
func (l *loader) buildSchema() error {
	l.schema["time.local.hour"] = number
	for name, fields := range builtinTypes {
		if !l.plugin(name) {
			for field, t := range fields {
				l.schema[name+"."+field] = t
			}
		}
	}
	declared := map[string]bool{}
	for _, f := range l.file.Fields {
		if declared[f.Path] {
			return fmt.Errorf("%s: %q is already declared", f.Pos, f.Path)
		}
		declared[f.Path] = true
		known, ok := l.schema[f.Path]
		if !ok {
			l.schema[f.Path] = f.Type
		} else if known.Kind != f.Type.Kind {
			return fmt.Errorf("%s: %q is a %s, not a %s", f.Pos, f.Path, known.Kind, f.Type.Kind)
		}
	}
	return l.memoryTypes()
}

// memoryTypes gives each remembered name the type of what is written to it.
func (l *loader) memoryTypes() error {
	if l.plugin("memory") {
		return fmt.Errorf("copx.toml: \"memory\" is what rules remember, give the source another name")
	}
	for _, r := range l.file.Rules {
		for _, w := range r.Writes {
			if w.Forget {
				continue
			}
			l.remembered[w.Name] = true
			path := "memory." + w.Name
			var written lang.Type
			switch v := w.Value.Value.(type) {
			case float64:
				written = lang.Type{Kind: "number"}
			case bool:
				written = lang.Type{Kind: "bool"}
			case string:
				written = lang.Type{Kind: "string"}
				if known, ok := l.schema[path]; ok && !strings.Contains(v, "${") {
					if err := known.Check(v); err != nil {
						return fmt.Errorf("%s: %s: %w", w.Pos, path, err)
					}
				}
			default: // copied from another value
				written = lang.Type{Kind: l.schema[w.From].Kind}
			}
			if written.Kind == "" {
				continue
			}
			if known, ok := l.schema[path]; !ok {
				l.schema[path] = written
			} else if known.Kind != written.Kind {
				return fmt.Errorf("%s: %q is a %s, not a %s", w.Pos, path, known.Kind, written.Kind)
			}
		}
	}
	return nil
}

// provided tells whether something can give the path a value.
func (l *loader) provided(path string) error {
	root, field, _ := strings.Cut(path, ".")
	_, typed := l.schema[path]
	switch {
	case root == "memory":
		if l.remembered[field] {
			return nil
		}
		return fmt.Errorf("nothing does REMEMBER %s, so %q is always missing", field, path)
	case l.plugin(root):
		// A plugin source without a context block may return any field.
		described := slices.ContainsFunc(l.file.Fields, func(f lang.Field) bool { return strings.HasPrefix(f.Path, root+".") })
		if typed || !described {
			return nil
		}
	case path == "time.local.hour":
		return nil
	case builtinTypes[root] != nil:
		if _, ok := builtinTypes[root][field]; ok {
			return nil
		}
	case typed:
		return fmt.Errorf("%q is declared, but there is no source %q", path, root)
	}
	return fmt.Errorf("unknown context value %q", path)
}

func (l *loader) checkUses(uses []lang.Use, used map[string]bool) error {
	for _, u := range uses {
		if err := l.provided(u.Path); err != nil {
			return fmt.Errorf("%s: %w", u.Pos, err)
		}
		if t, ok := l.schema[u.Path]; ok {
			if err := t.CheckUse(u); err != nil {
				return fmt.Errorf("%s: %w", u.Pos, err)
			}
		}
		used[u.Path] = true
	}
	return nil
}

func (l *loader) step(c lang.Call, pos string) (step, error) {
	s := step{name: c.Name, args: c.Args}
	if run, ok := l.actions[c.Name]; ok {
		s.do, s.resource = run, l.cfg.Actions[c.Name].Resource
		return s, nil
	}
	builtin, ok := builtinActions[c.Name]
	if !ok {
		return s, fmt.Errorf("%s: unknown action %q", pos, c.Name)
	}
	if err := builtin.check(c.Args); err != nil {
		return s, fmt.Errorf("%s: %s %w", pos, c.Name, err)
	}
	s.do, s.resource = builtin.writingTo(l.out), builtin.resource
	return s, nil
}

func (l *loader) steps(calls []lang.Call, pos string) ([]step, error) {
	steps := make([]step, len(calls))
	for i, c := range calls {
		var err error
		if steps[i], err = l.step(c, pos); err != nil {
			return nil, err
		}
	}
	return steps, nil
}

// byName indexes declarations and rejects two with the same name.
func byName[T any](kind string, items []T, key func(T) (name, pos string)) (map[string]T, error) {
	out := map[string]T{}
	for _, item := range items {
		name, pos := key(item)
		if first, ok := out[name]; ok {
			_, firstPos := key(first)
			return nil, fmt.Errorf("%s: %s %q is already defined at %s", pos, kind, name, firstPos)
		}
		out[name] = item
	}
	return out, nil
}

func (l *loader) rules(used map[string]bool) ([]*rule, error) {
	if len(l.file.Rules) == 0 {
		return nil, fmt.Errorf("no rules found in %v", l.cfg.Rules.Paths)
	}
	if _, err := byName("rule", l.file.Rules, func(r lang.Rule) (string, string) { return r.Name, r.Pos }); err != nil {
		return nil, err
	}
	transactions, err := byName("transaction", l.file.Transactions, func(t lang.Transaction) (string, string) { return t.Name, t.Pos })
	if err != nil {
		return nil, err
	}
	policies, err := byName("policy", l.file.Policies, func(p lang.Policy) (string, string) { return p.Name, p.Pos })
	if err != nil {
		return nil, err
	}
	for _, t := range l.file.Transactions {
		if err := l.checkUses(t.Uses, used); err != nil {
			return nil, err
		}
		if _, err := l.steps(slices.Concat(t.Try, t.Compensate), t.Pos); err != nil {
			return nil, err
		}
	}
	for _, p := range l.file.Policies {
		if err := l.checkUses(p.Uses, used); err != nil {
			return nil, err
		}
		for _, f := range p.Forbid {
			if _, builtin := builtinActions[f.Action]; !builtin && l.actions[f.Action] == nil {
				return nil, fmt.Errorf("%s: unknown action %q", p.Pos, f.Action)
			}
		}
	}

	var rules []*rule
	for _, parsed := range l.file.Rules {
		r := &rule{Rule: parsed}
		if err := l.checkUses(r.Uses, used); err != nil {
			return nil, err
		}
		calls, pos := r.Calls, r.Pos
		for _, w := range r.Writes {
			if !l.remembered[w.Name] {
				return nil, fmt.Errorf("%s: nothing does REMEMBER %s", w.Pos, w.Name)
			}
		}
		uses := r.Uses
		if r.Transaction != "" {
			t, ok := transactions[r.Transaction]
			if !ok {
				return nil, fmt.Errorf("%s: unknown transaction %q", r.Pos, r.Transaction)
			}
			calls, pos = t.Try, t.Pos
			if r.undo, err = l.steps(t.Compensate, t.Pos); err != nil {
				return nil, err
			}
		}
		if r.steps, err = l.steps(calls, pos); err != nil {
			return nil, err
		}
		for _, name := range r.Policies {
			p, ok := policies[name]
			if !ok {
				return nil, fmt.Errorf("%s: unknown policy %q", r.Pos, name)
			}
			uses = slices.Concat(uses, p.Uses)
			for _, f := range p.Forbid {
				if slices.ContainsFunc(r.steps, func(s step) bool { return s.name == f.Action }) {
					r.forbid = append(r.forbid, f)
				}
			}
		}
		for _, u := range uses {
			if u.Op == "changes" {
				r.watch = append(r.watch, u.Path)
			}
		}
		rules = append(rules, r)
	}
	// Highest priority first; equal priorities keep file order.
	slices.SortStableFunc(rules, func(a, b *rule) int { return b.Priority - a.Priority })
	return rules, nil
}

func (l *loader) tests() ([]lang.Test, error) {
	for _, t := range l.file.Tests {
		for _, path := range slices.Sorted(maps.Keys(t.Given)) {
			if err := l.provided(path); err != nil {
				return nil, fmt.Errorf("%s: %w", t.Pos, err)
			}
			if typ, ok := l.schema[path]; ok {
				if err := typ.Check(t.Given[path]); err != nil {
					return nil, fmt.Errorf("%s: %s: %w", t.Pos, path, err)
				}
			}
		}
		if err := l.checkUses(t.Uses, map[string]bool{}); err != nil {
			return nil, err
		}
		for _, expect := range t.Expect {
			if expect.Call == nil {
				continue
			}
			if _, err := l.step(*expect.Call, expect.Pos); err != nil {
				return nil, err
			}
		}
	}
	return l.file.Tests, nil
}

func (l *loader) sources(used map[string]bool) ([]*source, error) {
	intervals := l.cfg.Policies.RefreshInterval
	for name := range intervals {
		if !l.plugin(name) && builtinTypes[name] == nil {
			return nil, fmt.Errorf("copx.toml: refresh_interval.%s: there is no source %q", name, name)
		}
	}

	var sources []*source
	add := func(name, interval string, read func() (map[string]any, error)) error {
		every := defaultInterval
		if interval != "" {
			var err error
			if every, err = time.ParseDuration(interval); err != nil || every <= 0 {
				return fmt.Errorf("copx.toml: source %q: bad interval %q", name, interval)
			}
		}
		sources = append(sources, &source{name: name, every: every, read: read})
		return nil
	}

	for name, s := range l.cfg.Sources {
		if len(s.Command) == 0 || name == "time" {
			return nil, fmt.Errorf("copx.toml: source %q needs a command and cannot be called \"time\"", name)
		}
		interval := s.Interval
		if interval == "" {
			interval = intervals[name]
		}
		if err := add(name, interval, commandSource(l.dir, s.Command)); err != nil {
			return nil, err
		}
	}

	// A built-in source runs only when a rule reads from it.
	for name := range builtinTypes {
		reads := func(path string) bool { return strings.HasPrefix(path, name+".") }
		if l.plugin(name) || !slices.ContainsFunc(slices.Collect(maps.Keys(used)), reads) {
			continue
		}
		if err := add(name, intervals[name], builtinSource(name, used)); err != nil {
			return nil, err
		}
	}
	slices.SortFunc(sources, func(a, b *source) int { return strings.Compare(a.name, b.name) })
	return sources, nil
}
