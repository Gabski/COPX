package engine

import (
	"time"

	"copx/internal/lang"
)

// memory keeps what rules REMEMBER and notices what CHANGES. It lives as long
// as the program runs.
type memory struct {
	pending []write
	expires map[string]time.Time // only for values with FORGET AFTER

	watched  []string // paths used with CHANGES
	previous map[string]any
	version  map[string]int // counts the changes of a watched path
	changed  map[string]bool
}

type write struct {
	path   string
	forget bool
	value  any
	after  time.Duration
}

func newMemory(watched []string) memory {
	return memory{
		expires: map[string]time.Time{}, watched: watched,
		previous: map[string]any{}, version: map[string]int{}, changed: map[string]bool{},
	}
}

// notice marks the watched values that are new or different since last time.
func (e *Engine) notice() {
	for _, path := range e.watched {
		value, ok := e.state[path]
		before, had := e.previous[path]
		e.changed[path] = ok && (!had || before != value)
		if e.changed[path] {
			e.version[path]++
		}
		if ok {
			e.previous[path] = value
		} else {
			delete(e.previous, path)
		}
	}
}

// remember queues the writes of an active rule. They take effect after all
// rules were evaluated, so the order of rules does not matter.
func (e *Engine) remember(r *rule) {
	for _, w := range r.Writes {
		queued := write{path: "memory." + w.Name, forget: w.Forget, after: w.After}
		if !w.Forget {
			if w.From != "" {
				value, ok := e.get(w.From)
				if !ok {
					continue
				}
				queued.value = value
			} else {
				queued.value = w.Value.Render(e.get)
			}
			if t, ok := e.schema[queued.path]; ok {
				if err := t.Check(queued.value); err != nil {
					e.log.Error("cannot remember", "rule", r.Name, "value", queued.path, "error", err)
					continue
				}
			}
		}
		e.pending = append(e.pending, queued)
	}
}

// commit applies the queued writes and then forgets what has expired. An active
// rule writes on every tick, so FORGET AFTER counts from the last time it did.
func (e *Engine) commit(now time.Time) {
	for _, w := range e.pending {
		delete(e.expires, w.path)
		if w.forget {
			if _, ok := e.state[w.path]; ok {
				e.event("", "forgot "+w.path)
				delete(e.state, w.path)
			}
			continue
		}
		if old, ok := e.state[w.path]; !ok || old != w.value {
			e.log.Debug("remembered", "value", w.path, "as", lang.Format(w.value))
			e.event("", "remembered "+w.path+" = "+lang.Format(w.value))
		}
		e.state[w.path] = w.value
		if w.after > 0 {
			e.expires[w.path] = now.Add(w.after)
		}
	}
	e.pending = nil

	for path, at := range e.expires {
		if at.Sub(now) <= slack {
			e.log.Debug("forgotten", "value", path)
			e.event("", "forgot "+path)
			delete(e.state, path)
			delete(e.expires, path)
		}
	}
}
