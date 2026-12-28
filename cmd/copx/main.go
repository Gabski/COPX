// Command copx runs COPX programs.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"copx/internal/engine"
	"copx/internal/ui"
)

const usage = `Usage: copx <command> <project-dir> [flags]

Commands:
  run       run a program (-v verbose, -t seconds, -ui live view, -port 7777)
  validate  check the rules and configuration
  test      run the TEST blocks
  status    tell whether the program is running
  stop      stop the running program`

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	command := args[0]
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	verbose := flags.Bool("v", false, "verbose logging")
	seconds := flags.Int("t", 0, "run time in seconds (0 = until stopped)")
	live := flags.Bool("ui", false, "serve a live view in the browser")
	port := flags.Int("port", 7777, "port of the live view")

	// Flags may stand before or after the directory.
	var dirs []string
	for rest := args[1:]; ; {
		if err := flags.Parse(rest); err != nil {
			return err
		}
		if flags.NArg() == 0 {
			break
		}
		dirs = append(dirs, flags.Arg(0))
		rest = flags.Args()[1:]
	}
	if len(dirs) != 1 {
		return errors.New(usage)
	}
	dir := dirs[0]
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}

	level := slog.LevelInfo
	if *verbose {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: level}))

	switch command {
	case "validate":
		e, err := engine.Load(dir, stderr, log)
		if err != nil {
			return err
		}
		fmt.Fprintf(stdout, "✓ %d rules are valid\n", e.Rules())
	case "test":
		e, err := engine.Load(dir, io.Discard, log)
		if err != nil {
			return err
		}
		return report(stdout, e.RunTests())
	case "run":
		if engine.Running(dir) != nil {
			return errors.New("a COPX program is already running here, use 'copx stop' first")
		}
		e, err := engine.Load(dir, stderr, log)
		if err != nil {
			return err
		}
		if err := engine.WritePID(dir); err != nil {
			return err
		}
		defer engine.RemovePID(dir)

		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		if *seconds > 0 {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, time.Duration(*seconds)*time.Second)
			defer cancel()
		}
		var observe func(engine.Snapshot)
		if *live {
			path, err := filepath.Abs(dir)
			if err != nil {
				return err
			}
			server, url, err := ui.Start(*port, filepath.Base(path))
			if err != nil {
				return fmt.Errorf("live view: %w (try another -port)", err)
			}
			defer server.Close()
			observe = server.Publish
			fmt.Fprintln(stdout, "Live view:", url)
		}
		log.Info("running, Ctrl+C to stop", "rules", e.Rules())
		e.Run(ctx, observe)
	case "status":
		if engine.Running(dir) != nil {
			fmt.Fprintln(stdout, "COPX program is running")
		} else {
			fmt.Fprintln(stdout, "No COPX program is running")
		}
	case "stop":
		stopped, err := engine.Stop(dir, 5*time.Second)
		if err != nil {
			return err
		}
		if stopped {
			fmt.Fprintln(stdout, "COPX program stopped")
		} else {
			fmt.Fprintln(stdout, "No running COPX program found")
		}
	default:
		return errors.New(usage)
	}
	return nil
}

func report(out io.Writer, results []engine.TestResult) error {
	if len(results) == 0 {
		return errors.New("no tests found, list them under [tests] paths in copx.toml")
	}
	failed := 0
	for _, r := range results {
		if len(r.Failures) == 0 {
			fmt.Fprintf(out, "✓ %s\n", r.Name)
			continue
		}
		failed++
		fmt.Fprintf(out, "✗ %s (%s)\n", r.Name, r.Pos)
		for _, f := range r.Failures {
			fmt.Fprintf(out, "    %s\n", f)
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d tests failed", failed, len(results))
	}
	return nil
}
