// Package engine loads a COPX project and runs its rules.
package engine

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"copx/internal/lang"
)

const (
	tick = time.Second
	// The ticker is not exact: without this allowance a 2s interval or FOR
	// would now and then take 3s.
	slack = tick / 10
)

// step is one action call, ready to run.
type step struct {
	name     string
	args     []lang.Arg
	do       action
	resource string
}

type rule struct {
	lang.Rule
	steps  []step
	undo   []step // undo[i] compensates steps[i]; empty without a transaction
	forbid []lang.Forbid
	watch  []string // paths this rule uses with CHANGES

	state  string // what the rule did last tick, see RuleState
	detail string

	since     time.Time // when the condition became true
	fired     bool
	last      string // arguments of the last run while the rule stayed active
	lastError string
}

// Engine is a loaded project.
type Engine struct {
	rules   []*rule
	sources []*source
	tests   []lang.Test
	schema  map[string]lang.Type
	state   map[string]any
	log     *slog.Logger
	// record, when set, receives actions instead of running them (tests).
	record func(call string)
	memory
	now    time.Time // of the current evaluation
	events []Event
}

// Rules returns the number of loaded rules.
func (e *Engine) Rules() int { return len(e.rules) }

// Tick refreshes the sources that are due and then evaluates every rule.
func (e *Engine) Tick(now time.Time) {
	for _, s := range e.sources {
		if s.next.Sub(now) > slack {
			continue
		}
		s.next = now.Add(s.every)
		data, err := s.read()
		if err != nil {
			e.log.Error("source failed, keeping previous values", "source", s.name, "error", err)
			continue
		}
		e.log.Debug("source updated", "source", s.name, "data", data)
		for key := range e.state {
			if strings.HasPrefix(key, s.name+".") {
				delete(e.state, key)
			}
		}
		e.store(s.name, data)
	}
	e.state["time.local.hour"] = float64(now.Hour())
	e.evaluate(now)
}

// store flattens nested objects into dotted paths and drops values that do not
// match their declared type.
func (e *Engine) store(prefix string, data map[string]any) {
	for key, value := range data {
		path := prefix + "." + key
		switch v := value.(type) {
		case map[string]any:
			e.store(path, v)
		case float64, string, bool:
			if t, ok := e.schema[path]; ok {
				if err := t.Check(v); err != nil {
					e.log.Error("source returned a wrong value, ignoring it", "value", path, "error", err)
					continue
				}
			}
			e.state[path] = v
		}
	}
}

func (e *Engine) get(path string) (any, bool) {
	if watched, ok := strings.CutPrefix(path, lang.ChangedPrefix); ok {
		return e.changed[watched], true
	}
	v, ok := e.state[path]
	return v, ok
}

// evaluate runs the active rules. When two of them use the same resource, only
// the one with the higher priority runs.
func (e *Engine) evaluate(now time.Time) {
	e.now = now
	e.notice()
	taken := map[string]string{} // resource -> rule that holds it
	for _, r := range e.rules {
		if !e.active(r, now) {
			r.fired = false
			continue
		}
		if winner := r.conflict(taken); winner != "" {
			if r.fired {
				e.log.Debug("overridden", "rule", r.Name, "by", winner)
			}
			r.fired = false
			r.state, r.detail = "overridden", "by "+winner
			continue
		}
		r.state, r.detail = "on", ""
		for _, resource := range r.resources() {
			taken[resource] = r.Name
		}
		e.remember(r)
		e.run(r)
	}
	e.commit(now)
}

// resources are what the rule changes: two rules writing the same memory
// conflict like two actions on the same device.
func (r *rule) resources() []string {
	var out []string
	for _, s := range r.steps {
		if s.resource != "" {
			out = append(out, s.resource)
		}
	}
	for _, w := range r.Writes {
		out = append(out, "memory."+w.Name)
	}
	return out
}

func (r *rule) conflict(taken map[string]string) string {
	for _, resource := range r.resources() {
		if winner, ok := taken[resource]; ok {
			return winner
		}
	}
	return ""
}

// active: the condition has been true for long enough and no policy forbids it.
func (e *Engine) active(r *rule, now time.Time) bool {
	if e.eval(r, r.When) != lang.True {
		r.since = time.Time{}
		r.state, r.detail = "off", ""
		return false
	}
	if r.since.IsZero() {
		r.since = now
	}
	if left := r.For - now.Sub(r.since); left > slack {
		r.state, r.detail = "waiting", left.Round(time.Second).String()+" left"
		return false
	}
	// A policy that cannot be evaluated forbids: better not to act.
	for _, f := range r.forbid {
		if e.eval(r, f.If) != lang.False {
			r.state, r.detail = "blocked", "policy forbids "+f.Action
			return false
		}
	}
	return true
}

func (e *Engine) eval(r *rule, x lang.Expr) lang.Truth {
	result, err := x.Eval(e.get)
	if err != nil && err.Error() != r.lastError {
		r.lastError = err.Error()
		e.log.Warn("condition cannot be evaluated", "rule", r.Name, "at", r.Pos, "error", err)
	}
	return result
}

func (e *Engine) render(args []lang.Arg) []any {
	out := make([]any, len(args))
	for i, a := range args {
		out[i] = a.Render(e.get)
	}
	return out
}

func callKey(name string, args []any) string { return fmt.Sprintf("%s %q", name, args) }

// run runs the steps when the rule becomes active, and again only when the
// rendered arguments change or a value it watches with CHANGES does. A failed run is not repeated until then.
func (e *Engine) run(r *rule) {
	args := make([][]any, len(r.steps))
	for i, s := range r.steps {
		args[i] = e.render(s.args)
	}
	key := fmt.Sprintf("%q", args)
	for _, path := range r.watch {
		key += fmt.Sprintf(" %d", e.version[path])
	}
	if r.fired && key == r.last {
		return
	}
	r.fired, r.last = true, key

	for i, s := range r.steps {
		e.event(r.Name, callText(s.name, args[i]))
		if err := e.perform(s, args[i]); err != nil {
			e.event(r.Name, "failed: "+s.name)
			e.log.Error("action failed", "rule", r.Name, "action", s.name, "error", err)
			e.compensate(r, i)
			return
		}
	}
}

// compensate undoes the first done steps of a transaction, newest first.
func (e *Engine) compensate(r *rule, done int) {
	if len(r.undo) == 0 {
		return
	}
	for i := done - 1; i >= 0; i-- {
		s := r.undo[i]
		args := e.render(s.args)
		e.event(r.Name, "undo: "+callText(s.name, args))
		if err := e.perform(s, args); err != nil {
			e.log.Error("compensation failed", "rule", r.Name, "action", s.name, "error", err)
		}
	}
}

func (e *Engine) perform(s step, args []any) error {
	if e.record != nil {
		e.record(callKey(s.name, args))
		return nil
	}
	return s.do(args)
}

// Run ticks every second until ctx is done. observe, when not nil, gets the
// state after every tick.
func (e *Engine) Run(ctx context.Context, observe func(Snapshot)) {
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for ctx.Err() == nil {
		e.Tick(time.Now())
		if observe != nil {
			observe(e.Snapshot())
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
}
