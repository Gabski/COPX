package engine

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"copx/internal/lang"
)

const eventLimit = 100

// Snapshot is what a running program looks like at one moment.
type Snapshot struct {
	Rules   []RuleState `json:"rules"`
	Context []Value     `json:"context"`
	Memory  []Value     `json:"memory"`
	Events  []Event     `json:"events"` // newest first
}

// RuleState tells what one rule is doing. State is "on", "off", "waiting",
// "overridden" or "blocked".
type RuleState struct {
	Name     string `json:"name"`
	Priority int    `json:"priority"`
	State    string `json:"state"`
	Detail   string `json:"detail"`
	Source   string `json:"source"`
}

// Value is one context or memory value.
type Value struct {
	Name     string  `json:"name"`
	Value    string  `json:"value"`
	ForgetIn float64 `json:"forgetIn"` // seconds, 0 when it is not expiring
}

// Event is something the program did.
type Event struct {
	At   string `json:"at"`
	Rule string `json:"rule"`
	Text string `json:"text"`
}

func (e *Engine) event(rule, text string) {
	e.events = append(e.events, Event{e.now.Format(time.TimeOnly), rule, text})
	if len(e.events) > eventLimit {
		e.events = e.events[len(e.events)-eventLimit:]
	}
}

func callText(name string, args []any) string {
	parts := make([]string, len(args))
	for i, a := range args {
		if s, ok := a.(string); ok {
			parts[i] = fmt.Sprintf("%q", s)
		} else {
			parts[i] = lang.Format(a)
		}
	}
	return name + "(" + strings.Join(parts, ", ") + ")"
}

// Snapshot copies the current state, so it can be read from another goroutine.
func (e *Engine) Snapshot() Snapshot {
	s := Snapshot{Rules: []RuleState{}, Context: []Value{}, Memory: []Value{}, Events: slices.Clone(e.events)}
	slices.Reverse(s.Events)
	for _, r := range e.rules {
		s.Rules = append(s.Rules, RuleState{r.Name, r.Priority, r.state, r.detail, r.Source})
	}
	for _, path := range slices.Sorted(maps.Keys(e.state)) {
		value := Value{Name: path, Value: lang.Format(e.state[path])}
		if at, ok := e.expires[path]; ok {
			value.ForgetIn = max(at.Sub(e.now).Seconds(), 0)
		}
		if name, ok := strings.CutPrefix(path, "memory."); ok {
			value.Name = name
			s.Memory = append(s.Memory, value)
		} else {
			s.Context = append(s.Context, value)
		}
	}
	return s
}
