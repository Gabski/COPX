package engine

import (
	"fmt"
	"maps"
	"time"

	"copx/internal/lang"
)

// TestResult is the outcome of one TEST block; it passed when Failures is empty.
type TestResult struct {
	Name, Pos string
	Failures  []string
}

// RunTests evaluates every TEST block against its GIVEN values only: no source
// is read and no action runs. Conditions after EXPECT see the memory as the
// rules left it. The values are assumed to hold long enough for
// every FOR to pass.
func (e *Engine) RunTests() []TestResult {
	var longest time.Duration
	for _, r := range e.rules {
		longest = max(longest, r.For)
	}
	var results []TestResult
	for _, t := range e.tests {
		// Every condition counts as true since start, and is evaluated once,
		// after the longest FOR.
		start := time.Unix(0, 0)
		for _, r := range e.rules {
			r.since, r.fired, r.last, r.lastError = start, false, "", ""
		}
		e.state = maps.Clone(t.Given)
		e.memory = newMemory(e.watched)
		if !t.Time.IsZero() {
			e.state["time.local.hour"] = float64(t.Time.Hour())
		}
		fired := map[string]bool{}
		e.record = func(call string) { fired[call] = true }
		e.evaluate(start.Add(longest))

		result := TestResult{Name: t.Name, Pos: t.Pos}
		for _, x := range t.Expect {
			if x.Call == nil {
				if holds, _ := x.State.Eval(e.get); holds != lang.True {
					result.Failures = append(result.Failures, fmt.Sprintf("condition at %s does not hold", x.Pos))
				}
				continue
			}
			args := e.render(x.Call.Args)
			if got := fired[callKey(x.Call.Name, args)]; got != x.Fired {
				want := "not_fired"
				if x.Fired {
					want = "fired"
				}
				result.Failures = append(result.Failures, fmt.Sprintf("%s %q: expected %s", x.Call.Name, args, want))
			}
		}
		results = append(results, result)
	}
	e.record, e.state, e.memory, e.events = nil, map[string]any{}, newMemory(e.watched), nil
	return results
}
