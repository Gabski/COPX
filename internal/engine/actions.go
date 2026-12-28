package engine

import (
	"context"
	"fmt"
	"io"

	"copx/internal/lang"
)

type action func(args []any) error

type builtinAction struct {
	params   string // one letter per argument: s = string, n = number
	resource string // actions on the same resource conflict
	line     func(args []any) (tag, color, text string)
}

const (
	red   = "\033[91m"
	blue  = "\033[94m"
	green = "\033[92m"
	reset = "\033[0m"
)

var builtinActions = map[string]builtinAction{
	"ui.set_theme": {"s", "theme", func(a []any) (string, string, string) {
		return "UI", green, "Theme set to " + a[0].(string)
	}},
	"ui.show_alert": {"s", "", func(a []any) (string, string, string) {
		return "ALERT", red, a[0].(string)
	}},
	"ui.log_info": {"s", "", func(a []any) (string, string, string) {
		return "INFO", blue, a[0].(string)
	}},
	"ui.dim_display": {"n", "display", func(a []any) (string, string, string) {
		return "UI", green, fmt.Sprintf("Dimming display to %.0f%%", a[0].(float64)*100)
	}},
	"ui.restore_display": {"", "display", func([]any) (string, string, string) {
		return "UI", green, "Display restored"
	}},
	"ops.set_mode": {"s", "mode", func(a []any) (string, string, string) {
		return "OPS", green, "Mode set to " + a[0].(string)
	}},
	"ops.restore_mode": {"", "mode", func([]any) (string, string, string) {
		return "OPS", green, "Mode restored"
	}},
}

func (b builtinAction) check(args []lang.Arg) error {
	if len(args) != len(b.params) {
		return fmt.Errorf("takes %d argument(s), got %d", len(b.params), len(args))
	}
	for i, a := range args {
		switch a.Value.(type) {
		case string:
			if b.params[i] == 's' {
				continue
			}
		case float64:
			if b.params[i] == 'n' {
				continue
			}
		}
		return fmt.Errorf("argument %d has the wrong type", i+1)
	}
	return nil
}

func (b builtinAction) writingTo(out io.Writer) action {
	return func(args []any) error {
		tag, color, text := b.line(args)
		_, err := fmt.Fprintf(out, "%s[%s] %s%s\n", color, tag, text, reset)
		return err
	}
}

// commandAction runs a program with the rule arguments appended to its own.
func commandAction(dir string, argv []string, out io.Writer) action {
	return func(args []any) error {
		full := append([]string{}, argv...)
		for _, a := range args {
			full = append(full, lang.Format(a))
		}
		ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
		defer cancel()
		cmd := command(ctx, dir, full)
		cmd.Stdout, cmd.Stderr = out, out
		return cmd.Run()
	}
}
