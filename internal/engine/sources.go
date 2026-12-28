package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"

	"copx/internal/lang"
)

const (
	commandTimeout  = 10 * time.Second
	defaultInterval = time.Minute
	goldURL         = "https://api.nbp.pl/api/cenyzlota?format=json"
)

type source struct {
	name  string
	every time.Duration
	next  time.Time
	read  func() (map[string]any, error)
}

var (
	number = lang.Type{Kind: "number"}
	text   = lang.Type{Kind: "string"}
)

// builtinTypes lists what each built-in source provides, so that a mistake in a
// rule fails at load time.
var builtinTypes = map[string]map[string]lang.Type{
	"system": {
		"cpu_percent": number, "memory_percent": number, "battery": number,
		"memory_used": text, "memory_total": text,
		"network": {Kind: "string", Enum: []string{"online", "offline"}},
	},
	"gold":   {"price": number, "timestamp": text, "last_update": text},
	"random": {"value": number, "range": text},
}

// builtinSource returns the reader of a built-in source. used holds the paths
// read by the rules: the network is probed only when a rule asks for it.
func builtinSource(name string, used map[string]bool) func() (map[string]any, error) {
	switch name {
	case "system":
		cpu.Percent(0, false) // the first call only sets the starting point
		return func() (map[string]any, error) { return readSystem(used["system.network"]) }
	case "gold":
		return func() (map[string]any, error) { return readGold(goldURL) }
	default:
		return func() (map[string]any, error) {
			return map[string]any{"value": float64(rand.IntN(100) + 1), "range": "1-100"}, nil
		}
	}
}

func readSystem(probeNetwork bool) (map[string]any, error) {
	memory, err := mem.VirtualMemory()
	if err != nil {
		return nil, err
	}
	load, err := cpu.Percent(0, false)
	if err != nil {
		return nil, err
	}
	gb := func(b uint64) string { return fmt.Sprintf("%.1fGB", float64(b)/(1<<30)) }
	round := func(f float64) float64 { return math.Round(f*10) / 10 }
	data := map[string]any{
		"cpu_percent":    round(load[0]),
		"memory_percent": round(memory.UsedPercent),
		"memory_used":    gb(memory.Used),
		"memory_total":   gb(memory.Total),
	}
	if percent, ok := readBattery("/sys/class/power_supply/BAT*/capacity"); ok {
		data["battery"] = percent
	}
	if probeNetwork {
		data["network"] = "offline"
		if conn, err := net.DialTimeout("tcp", "8.8.8.8:443", time.Second); err == nil {
			conn.Close()
			data["network"] = "online"
		}
	}
	return data, nil
}

// readBattery works on Linux only; elsewhere the value is simply missing.
func readBattery(pattern string) (float64, bool) {
	files, _ := filepath.Glob(pattern)
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		if percent, err := strconv.ParseFloat(strings.TrimSpace(string(data)), 64); err == nil {
			return percent, true
		}
	}
	return 0, false
}

func readGold(url string) (map[string]any, error) {
	client := http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	// NBP rejects Go's default HTTP/1.1 client name with 403.
	req.Header.Set("User-Agent", "COPX/0.1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NBP answered %s", resp.Status)
	}
	var prices []struct {
		Date  string  `json:"data"`
		Price float64 `json:"cena"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&prices); err != nil {
		return nil, err
	}
	if len(prices) == 0 {
		return nil, fmt.Errorf("NBP returned no price")
	}
	return map[string]any{
		"price":       prices[0].Price,
		"timestamp":   prices[0].Date,
		"last_update": time.Now().Format(time.DateTime),
	}, nil
}

// command builds a plugin process that runs inside the project directory.
func command(ctx context.Context, dir string, argv []string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Dir = dir
	cmd.WaitDelay = time.Second
	return cmd
}

// commandSource runs a program that prints one JSON object.
func commandSource(dir string, argv []string) func() (map[string]any, error) {
	return func() (map[string]any, error) {
		ctx, cancel := context.WithTimeout(context.Background(), commandTimeout)
		defer cancel()
		cmd := command(ctx, dir, argv)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		out, err := cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		}
		var object map[string]any
		if err := json.Unmarshal(out, &object); err != nil {
			return nil, fmt.Errorf("output is not a JSON object: %w", err)
		}
		return object, nil
	}
}
