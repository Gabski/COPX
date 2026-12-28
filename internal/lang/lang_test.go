package lang

import (
	"strings"
	"testing"
	"time"
)

var state = map[string]any{
	"system.memory_percent": 90.0,
	"system.cpu_percent":    5.0,
	"system.network":        "online",
	"system.memory_used":    "7GB",
	"time.local.hour":       23.0,
}

func get(path string) (any, bool) {
	v, ok := state[path]
	return v, ok
}

func parseOne(t *testing.T, condition string) Rule {
	t.Helper()
	f, err := Parse("t.copx", "RULE T: WHEN "+condition+` DO ui.log_info("x")`)
	if err != nil {
		t.Fatal(err)
	}
	return f.Rules[0]
}

func TestConditions(t *testing.T) {
	for condition, want := range map[string]Truth{
		"system.memory_percent > 75":                                  True,
		"ctx.system.memory_percent > 75":                              True,
		"system.network == online":                                    True,
		`system.network contains "LINE"`:                              True,
		`system.network contains "off"`:                               False,
		`system.battery contains "x"`:                                 Unknown,
		`system.network == "online"`:                                  True,
		"system.network != online":                                    False,
		"system.network != online AND system.cpu_percent > 80":        False,
		"system.memory_percent > 75 AND system.cpu_percent > 80":      False,
		"system.cpu_percent > 80 OR system.memory_percent > 75":       True,
		"NOT (system.cpu_percent > 80 OR system.memory_percent > 95)": True,
		"time.local.hour in [21..6]":                                  True,
		"time.local.hour in [6..21]":                                  False,
		"system.battery < 10":                                         Unknown,
		"NOT system.battery < 10":                                     Unknown,
		"system.battery < 10 OR system.memory_percent > 75":           True,
		"system.battery < 10 AND system.cpu_percent > 80":             False,
	} {
		got, err := parseOne(t, condition).When.Eval(get)
		if err != nil || got != want {
			t.Errorf("%s = %v, %v; want %v", condition, got, err, want)
		}
	}
}

func TestTypeMismatchIsReported(t *testing.T) {
	got, err := parseOne(t, "system.memory_used > 5").When.Eval(get)
	if got != Unknown || err == nil {
		t.Fatalf("got %v, %v; want Unknown and an error", got, err)
	}
}

func TestEveryRuleOfAFileIsParsed(t *testing.T) {
	f, err := Parse("t.copx", `
# comment
RULE A PRIORITY 80:
  WHEN system.memory_percent > 75
  DO ui.show_alert("Memory: ${system.memory_percent}% (${ctx.system.memory_used}) DO (not a keyword)")

RULE B:
  WHEN system.cpu_percent > 80  // comment
  DO ui.dim_display(0.3)
`)
	if err != nil {
		t.Fatal(err)
	}
	rules := f.Rules
	if len(rules) != 2 || rules[0].Priority != 80 || rules[1].Priority != 0 {
		t.Fatalf("unexpected rules: %+v", rules)
	}
	want := "Memory: 90% (7GB) DO (not a keyword)"
	if got := rules[0].Calls[0].Args[0].Render(get); got != want {
		t.Errorf("message = %q, want %q", got, want)
	}
	if got := rules[1].Calls[0].Args[0].Render(get); got != 0.3 {
		t.Errorf("number argument = %v", got)
	}
}

func TestUnsupportedSyntaxFails(t *testing.T) {
	const ok = "RULE A: WHEN a.b > 1 "
	for src, want := range map[string]string{
		"SLO latency < 250":                                 "SLO is not supported yet",
		ok + "WITHIN 30s DO ui.log_info()":                  "WITHIN is not supported yet",
		ok + "FOR 30 DO ui.log_info()":                      "FOR needs a duration",
		"TRANSACTION X: TRY: a.b() a.c() COMPENSATE: a.d()": "each step needs its own",
		ok + "DO ui.log_info() WITH retry":                  "WITH is not supported yet",
		ok + "DO ui.log_info() ui.log_info()":               "expected RULE, TRANSACTION",
		ok + `DO ui.log_info("open`:                         "unterminated string",
		"RULE A: WHEN a.b = 1 DO ui.log_info()":             "expected a comparison",
		"RULE A: WHEN 1 == 1 DO ui.log_info()":              "needs a context value",
		"RULE A PRIORITY high: WHEN a.b > 1 DO x":           "whole number",
	} {
		_, err := Parse("t.copx", src)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: error = %v, want %q", src, err, want)
		}
	}
}

func TestMemorySyntax(t *testing.T) {
	f, err := Parse("t.copx", `
RULE A: WHEN CHANGES talk.message AND NOT KNOWN memory.note
  DO REMEMBER note = talk.message; REMEMBER seen = true FORGET AFTER 1m30s; FORGET old; ui.log_info("x")
`)
	if err != nil {
		t.Fatal(err)
	}
	r := f.Rules[0]
	if len(r.Writes) != 3 || len(r.Calls) != 1 || r.Writes[0].From != "talk.message" ||
		r.Writes[1].After != 90*time.Second || !r.Writes[2].Forget {
		t.Fatalf("unexpected rule: %+v", r)
	}
}
