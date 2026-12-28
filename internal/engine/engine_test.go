package engine

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

func project(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

const manifest = `
[rules]
paths = ["rules/*.copx"]
`

func TestFiresOnChangeOnly(t *testing.T) {
	dir := project(t, map[string]string{
		"copx.toml": manifest + `
[sources.probe]
command = ["cat", "value.json"]
interval = "1s"
`,
		"value.json": `{"level": 90, "nested": {"name": "a"}}`,
		"rules/r.copx": `
RULE High: WHEN probe.level > 75 DO ui.show_alert("level ${probe.level} ${probe.nested.name}")
RULE Also: WHEN probe.level > 50 DO ui.log_info("also")
`,
	})
	var out strings.Builder
	e, err := Load(dir, &out, quiet)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	step := func(value string) string {
		if err := os.WriteFile(filepath.Join(dir, "value.json"), []byte(value), 0o644); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		now = now.Add(time.Second)
		e.Tick(now)
		return out.String()
	}
	high := `{"level": 90, "nested": {"name": "a"}}`
	if got := step(high); !strings.Contains(got, "level 90 a") || !strings.Contains(got, "also") {
		t.Fatalf("first tick: %q", got)
	}
	if got := step(high); got != "" {
		t.Errorf("same value must not fire again: %q", got)
	}
	if got := step(`{"level": 91, "nested": {"name": "a"}}`); !strings.Contains(got, "level 91") || strings.Contains(got, "also") {
		t.Errorf("changed message must fire, unchanged must not: %q", got)
	}
	step(`{"level": 1}`)
	if got := step(high); !strings.Contains(got, "also") {
		t.Errorf("must fire again after being false: %q", got)
	}
}

// The plugin runs in the project directory, wherever copx was started from.
func TestCommandActionRunsInProjectDirectory(t *testing.T) {
	dir := project(t, map[string]string{
		"copx.toml": manifest + `
[actions."home.light"]
command = ["./light.sh"]
`,
		"light.sh":     "#!/bin/sh\necho \"$1 $2\" > result\n",
		"rules/r.copx": `RULE L: WHEN time.local.hour in [0..23] DO home.light("kitchen", 0.5)`,
	})
	e, err := Load(dir, io.Discard, quiet)
	if err != nil {
		t.Fatal(err)
	}
	e.Tick(time.Now())
	got, err := os.ReadFile(filepath.Join(dir, "result"))
	if err != nil || string(got) != "kitchen 0.5\n" {
		t.Fatalf("result = %q, %v", got, err)
	}
}

func TestLoadRejectsMistakes(t *testing.T) {
	rule := func(body string) map[string]string {
		return map[string]string{"copx.toml": manifest, "rules/r.copx": body}
	}
	for want, files := range map[string]map[string]string{
		`unknown context value "system.cpu"`: rule(`RULE A: WHEN system.cpu > 1 DO ui.log_info("x")`),
		`unknown context value "system.fan"`: rule(`RULE A: WHEN time.local.hour > 1 DO ui.log_info("${system.fan}")`),
		`unknown action "ui.nope"`:           rule(`RULE A: WHEN random.value > 1 DO ui.nope()`),
		"takes 1 argument(s), got 0":         rule(`RULE A: WHEN random.value > 1 DO ui.log_info()`),
		"is already defined":                 rule("RULE A: WHEN random.value > 1 DO ui.restore_display()\nRULE A: WHEN random.value > 1 DO ui.restore_display()"),
		"no rules found":                     {"copx.toml": manifest},
		`unknown setting "engine`:            {"copx.toml": manifest + "[engine]\nresolve = \"x\"\n"},
		`there is no source "nbp_gold"`: {
			"copx.toml":    manifest + "[policies]\nrefresh_interval.nbp_gold = \"5m\"\n",
			"rules/r.copx": `RULE A: WHEN random.value > 1 DO ui.restore_display()`,
		},
	} {
		_, err := Load(project(t, files), io.Discard, quiet)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want %q", err, want)
		}
	}
}

func TestExampleProject(t *testing.T) {
	e, err := Load("../..", io.Discard, quiet)
	if err != nil {
		t.Fatal(err)
	}
	if e.Rules() != 8 {
		t.Errorf("loaded %d rules, want 8", e.Rules())
	}
	for _, r := range e.RunTests() {
		if len(r.Failures) > 0 {
			t.Errorf("%s: %v", r.Name, r.Failures)
		}
	}
}

func TestReadGold(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, `[{"data":"2026-12-28","cena":512.34}]`)
	}))
	defer server.Close()
	got, err := readGold(server.URL)
	if err != nil || got["price"] != 512.34 || got["timestamp"] != "2026-12-28" {
		t.Fatalf("got %v, %v", got, err)
	}
}

// probe returns a project whose only source is value.json, and a function that
// writes new values and ticks the engine one second later.
func probe(t *testing.T, rules, extra string) (step func(value string) string) {
	t.Helper()
	dir := project(t, map[string]string{
		"copx.toml":    manifest + "[sources.probe]\ncommand = [\"cat\", \"value.json\"]\ninterval = \"1s\"\n" + extra,
		"value.json":   "{}",
		"rules/r.copx": rules,
	})
	var out strings.Builder
	e, err := Load(dir, &out, quiet)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	return func(value string) string {
		if err := os.WriteFile(filepath.Join(dir, "value.json"), []byte(value), 0o644); err != nil {
			t.Fatal(err)
		}
		out.Reset()
		now = now.Add(time.Second)
		e.Tick(now)
		return out.String()
	}
}

func TestHigherPriorityWinsAConflict(t *testing.T) {
	step := probe(t, `
RULE Dark PRIORITY 10: WHEN probe.night == true DO ui.set_theme("dark")
RULE Contrast PRIORITY 90: WHEN probe.glare == true DO ui.set_theme("contrast")
`, "")
	for i, c := range []struct{ value, want, not string }{
		{`{"night": true, "glare": true}`, "contrast", "dark"},
		{`{"night": true, "glare": false}`, "dark", "contrast"},
		{`{"night": true, "glare": true}`, "contrast", "dark"},
	} {
		got := step(c.value)
		if !strings.Contains(got, c.want) || strings.Contains(got, c.not) {
			t.Errorf("tick %d: %q, want only %s", i, got, c.want)
		}
	}
}

func TestForWaitsUntilTheConditionHasHeld(t *testing.T) {
	step := probe(t, `RULE A: WHEN probe.on == true FOR 2s DO ui.log_info("held")`, "")
	for i, c := range []struct {
		value string
		fires bool
	}{
		{`{"on": true}`, false}, {`{"on": true}`, false}, {`{"on": true}`, true},
		{`{"on": false}`, false}, {`{"on": true}`, false},
	} {
		if got := step(c.value); (got != "") != c.fires {
			t.Errorf("tick %d: %q, fires want %v", i, got, c.fires)
		}
	}
}

func TestFailedTransactionIsCompensated(t *testing.T) {
	step := probe(t, `
TRANSACTION T:
  TRY:        ops.set_mode("a"); ui.dim_display(0.3); home.fail()
  COMPENSATE: ops.restore_mode(); ui.restore_display(); ui.log_info("never")
RULE A: WHEN probe.on == true DO T
`, "[actions.\"home.fail\"]\ncommand = [\"false\"]\n")
	got := step(`{"on": true}`)
	order := []string{"Mode set to a", "Dimming", "Display restored", "Mode restored"}
	at := -1
	for _, line := range order {
		next := strings.Index(got, line)
		if next <= at {
			t.Fatalf("want %v in this order, got %q", order, got)
		}
		at = next
	}
	if strings.Contains(got, "never") {
		t.Errorf("the failed step must not be compensated: %q", got)
	}
	if got := step(`{"on": true}`); got != "" {
		t.Errorf("a failed transaction must not loop: %q", got)
	}
}

func TestPolicyForbidsAndFailsClosed(t *testing.T) {
	step := probe(t, `
POLICY P { FORBID ui.log_info IF probe.private == true }
RULE A: WHEN probe.on == true DO ui.log_info("sent") ENFORCING P
`, "")
	if got := step(`{"on": true, "private": true}`); got != "" {
		t.Errorf("forbidden action ran: %q", got)
	}
	if got := step(`{"on": true}`); got != "" {
		t.Errorf("unknown policy condition must forbid: %q", got)
	}
	if got := step(`{"on": true, "private": false}`); !strings.Contains(got, "sent") {
		t.Errorf("allowed action did not run: %q", got)
	}
}

func TestDeclaredTypesAreChecked(t *testing.T) {
	context := `context C { probe: { mode: Enum("a","b"), level: Int in [0..10] } }` + "\n"
	for rule, want := range map[string]string{
		`probe.mode == c`:          `is not one of a, b`,
		`probe.mode > 1`:           "works only with numbers",
		`probe.level == "x"`:       "is not a number",
		`probe.level contains "1"`: "works only with text",
		`probe.levle > 1`:          "unknown context value",
	} {
		_, err := Load(project(t, map[string]string{
			"copx.toml":    manifest + "[sources.probe]\ncommand = [\"true\"]\n",
			"rules/r.copx": context + "RULE A: WHEN " + rule + " DO ui.restore_display()",
		}), io.Discard, quiet)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: error = %v, want %q", rule, err, want)
		}
	}
	step := probe(t, context+`RULE A: WHEN probe.level > 5 DO ui.log_info("high")`, "")
	if got := step(`{"level": 99}`); got != "" {
		t.Errorf("a value outside the range must be ignored: %q", got)
	}
}

func TestTestBlocksReportFailures(t *testing.T) {
	e, err := Load(project(t, map[string]string{
		"copx.toml": manifest,
		"rules/r.copx": `
RULE A: WHEN random.value > 50 FOR 1m DO ui.log_info("v ${random.value}")
RULE Slow PRIORITY 9: WHEN random.value > 90 FOR 1h DO ui.set_theme("contrast")
RULE Fast PRIORITY 1: WHEN random.value > 90 DO ui.set_theme("dark")
TEST "conflict": GIVEN random.value=95 EXPECT ui.set_theme("contrast") == fired EXPECT ui.set_theme("dark") == not_fired
TEST "passes": GIVEN random.value=80 EXPECT ui.log_info("v 80") == fired
TEST "fails": GIVEN random.value=10 EXPECT ui.log_info("v 10") == fired
`,
	}), io.Discard, quiet)
	if err != nil {
		t.Fatal(err)
	}
	got := e.RunTests()
	if len(got) != 3 || len(got[0].Failures) != 0 || len(got[1].Failures) != 0 || len(got[2].Failures) != 1 {
		t.Fatalf("results = %+v", got)
	}
}

func TestPIDFile(t *testing.T) {
	dir := t.TempDir()
	if Running(dir) != nil {
		t.Fatal("nothing runs yet")
	}
	if err := WritePID(dir); err != nil {
		t.Fatal(err)
	}
	if p := Running(dir); p == nil || p.Pid != os.Getpid() {
		t.Fatalf("Running = %v", p)
	}
}

func TestExamples(t *testing.T) {
	for _, dir := range []string{"laptop-guard", "smart-home", "ai-agent", "conversation"} {
		e, err := Load("../../examples/"+dir, io.Discard, quiet)
		if err != nil {
			t.Fatal(err)
		}
		results := e.RunTests()
		if len(results) == 0 {
			t.Fatalf("%s has no tests", dir)
		}
		for _, r := range results {
			if len(r.Failures) > 0 {
				t.Errorf("%s: %s: %v", dir, r.Name, r.Failures)
			}
		}
	}
}

func TestIntervalsSurviveAnEarlyTick(t *testing.T) {
	reads := 0
	e := &Engine{log: quiet, state: map[string]any{}, memory: newMemory(nil), sources: []*source{{name: "s", every: 2 * time.Second, read: func() (map[string]any, error) {
		reads++
		return nil, nil
	}}}}
	start := time.Now()
	e.Tick(start)
	e.Tick(start.Add(2*time.Second - time.Millisecond))
	if reads != 2 {
		t.Fatalf("read %d times, want 2", reads)
	}
}

func TestMemoryRemembersForgetsAndRecalls(t *testing.T) {
	step := probe(t, `
RULE First: WHEN probe.word == "exam" AND NOT KNOWN memory.note DO REMEMBER note = probe.text
RULE Hear: WHEN probe.word == "exam" DO REMEMBER in_mind = true FORGET AFTER 2s
RULE Recall: WHEN probe.word == "exam" AND KNOWN memory.note AND NOT KNOWN memory.in_mind
  DO ui.log_info("recall ${memory.note}")
RULE Drop: WHEN probe.word == "drop" DO FORGET note; ui.log_info("dropped")
RULE Show: WHEN KNOWN memory.note DO ui.log_info("has ${memory.note}")
`, "")
	for i, c := range []struct{ value, want string }{
		{`{"word": "exam", "text": "friday"}`, ""}, // written after the rules ran
		{`{"word": "exam", "text": "other"}`, "has friday"},
		{`{"word": "no"}`, ""},
		{`{"word": "no"}`, ""},
		{`{"word": "exam", "text": "again"}`, "recall friday"},
		{`{"word": "drop"}`, "dropped"},
		{`{"word": "no"}`, ""},
	} {
		got := step(c.value)
		if (c.want == "" && got != "") || !strings.Contains(got, c.want) {
			t.Errorf("tick %d: %q, want %q", i, got, c.want)
		}
	}
}

func TestChangesFiresOncePerChange(t *testing.T) {
	step := probe(t, `RULE A: WHEN CHANGES probe.task DO ui.log_info("switched")`, "")
	for i, c := range []struct {
		value string
		fires bool
	}{
		{`{"task": "a"}`, true}, {`{"task": "a"}`, false},
		{`{"task": "b"}`, true}, {`{"task": "c"}`, true}, // two changes in a row
		{`{"task": "c"}`, false},
	} {
		if got := step(c.value); (got != "") != c.fires {
			t.Errorf("tick %d: %q, fires want %v", i, got, c.fires)
		}
	}
}

func TestMemoryMistakes(t *testing.T) {
	for want, rules := range map[string]string{
		"nothing does REMEMBER moood": `RULE A: WHEN time.local.hour > 1 DO REMEMBER mood = calm
RULE B: WHEN memory.moood == calm DO ui.restore_display()`,
		"nothing does REMEMBER gone": `RULE A: WHEN time.local.hour > 1 DO FORGET gone`,
		"is a string, not a number": `RULE A: WHEN time.local.hour > 1 DO REMEMBER x = "a"
RULE B: WHEN time.local.hour > 2 DO REMEMBER x = 1`,
	} {
		_, err := Load(project(t, map[string]string{"copx.toml": manifest, "rules/r.copx": rules}), io.Discard, quiet)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want %q", err, want)
		}
	}
}

func TestSnapshotShowsStatesMemoryAndEvents(t *testing.T) {
	e, err := Load(project(t, map[string]string{
		"copx.toml": manifest,
		"rules/r.copx": `
RULE High PRIORITY 9: WHEN time.local.hour >= 0 DO ui.set_theme("a"); REMEMBER seen = true FORGET AFTER 1m
RULE Low: WHEN time.local.hour >= 0 DO ui.set_theme("b")
RULE Later: WHEN time.local.hour >= 0 FOR 1h DO ui.log_info("x")
`,
	}), io.Discard, quiet)
	if err != nil {
		t.Fatal(err)
	}
	e.Tick(time.Now())
	s := e.Snapshot()
	states := []string{}
	for _, r := range s.Rules {
		states = append(states, r.Name+":"+r.State)
	}
	if got := strings.Join(states, " "); got != "High:on Low:overridden Later:waiting" {
		t.Errorf("states = %s", got)
	}
	if len(s.Memory) != 1 || s.Memory[0].Name != "seen" || s.Memory[0].ForgetIn != 60 {
		t.Errorf("memory = %+v", s.Memory)
	}
	if len(s.Events) != 2 || s.Events[1].Text != `ui.set_theme("a")` || !strings.HasPrefix(s.Rules[1].Source, "RULE Low:") {
		t.Errorf("events = %+v, source = %q", s.Events, s.Rules[1].Source)
	}
}
