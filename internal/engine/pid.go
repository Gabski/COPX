package engine

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/process"
)

func pidFile(dir string) string { return filepath.Join(dir, ".copx.pid") }

// WritePID records this process as the one running the project.
func WritePID(dir string) error {
	return os.WriteFile(pidFile(dir), []byte(strconv.Itoa(os.Getpid())), 0o644)
}

// RemovePID forgets the running process.
func RemovePID(dir string) { os.Remove(pidFile(dir)) }

// Running returns the process running the project, or nil. A stale PID file is removed.
func Running(dir string) *os.Process {
	data, err := os.ReadFile(pidFile(dir))
	if err != nil {
		return nil
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err == nil && alive(pid) {
		if p, err := os.FindProcess(pid); err == nil {
			return p
		}
	}
	RemovePID(dir)
	return nil
}

// alive works on every system, unlike sending signal 0.
func alive(pid int) bool {
	ok, err := process.PidExists(int32(pid))
	return pid > 0 && err == nil && ok
}

// Stop interrupts the running program and kills it if it does not exit in time.
func Stop(dir string, timeout time.Duration) (bool, error) {
	p := Running(dir)
	if p == nil {
		return false, nil
	}
	// Windows cannot send an interrupt, so the process is killed there.
	if err := p.Signal(os.Interrupt); err != nil {
		if err := p.Kill(); err != nil {
			return false, err
		}
	}
	for deadline := time.Now().Add(timeout); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if !alive(p.Pid) {
			RemovePID(dir)
			return true, nil
		}
	}
	if err := p.Kill(); err != nil {
		return false, err
	}
	RemovePID(dir)
	return true, nil
}
