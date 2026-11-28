// Package singbox owns the generated sing-box configuration and process.
package singbox

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const (
	DefaultCertFile = "/etc/mj-ui/tls.crt"
	DefaultKeyFile  = "/etc/mj-ui/tls.key"
)

// Config deliberately retains the complete JSON document. This keeps new
// sing-box top-level fields usable without a panel release for every schema
// addition, while the panel still owns the inbounds array.
type Config struct {
	Data map[string]interface{}
}

func (c *Config) UnmarshalJSON(data []byte) error {
	var raw map[string]interface{}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if raw == nil {
		raw = map[string]interface{}{}
	}
	c.Data = raw
	return nil
}

func (c Config) MarshalJSON() ([]byte, error) { return json.Marshal(c.Data) }

func (c *Config) AddInbound(inbound map[string]interface{}) {
	if c.Data == nil {
		c.Data = map[string]interface{}{}
	}
	inbounds, _ := c.Data["inbounds"].([]interface{})
	c.Data["inbounds"] = append(inbounds, inbound)
}

func (c *Config) Equals(other *Config) bool {
	if c == nil || other == nil {
		return c == other
	}
	a, _ := json.Marshal(c)
	b, _ := json.Marshal(other)
	return bytes.Equal(a, b)
}

func GetBinaryName() string {
	if runtime.GOOS == "windows" {
		return "sing-box.exe"
	}
	return "sing-box"
}

func GetBinaryPath() string { return filepath.Join("bin", GetBinaryName()) }
func GetConfigPath() string { return filepath.Join("bin", "config.json") }

// Check validates a candidate before replacing the currently running process.
func Check(config *Config) error {
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	if err := os.MkdirAll("bin", 0755); err != nil {
		return err
	}
	f, err := os.CreateTemp("bin", ".candidate-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	out, err := exec.Command(GetBinaryPath(), "check", "-c", f.Name()).CombinedOutput()
	if err != nil {
		return fmt.Errorf("sing-box 配置检查失败: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}

type Process struct {
	cmd     *exec.Cmd
	version string
	config  *Config
	lines   []string
	exitErr error
	mu      sync.Mutex
}

func NewProcess(config *Config) *Process {
	return &Process{config: config, version: "Unknown", lines: make([]string, 0, 100)}
}

func (p *Process) IsRunning() bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.cmd != nil && p.cmd.Process != nil && p.cmd.ProcessState == nil
}

func (p *Process) GetErr() error      { p.mu.Lock(); defer p.mu.Unlock(); return p.exitErr }
func (p *Process) GetConfig() *Config { return p.config }

func (p *Process) GetResult() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.lines) == 0 && p.exitErr != nil {
		return p.exitErr.Error()
	}
	return strings.Join(p.lines, "\n")
}

func (p *Process) GetVersion() string { p.mu.Lock(); defer p.mu.Unlock(); return p.version }

func (p *Process) appendLine(line string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.lines) == 100 {
		copy(p.lines, p.lines[1:])
		p.lines = p.lines[:99]
	}
	p.lines = append(p.lines, line)
}

func (p *Process) refreshVersion() {
	data, err := exec.Command(GetBinaryPath(), "version").CombinedOutput()
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		p.version = "Unknown"
		return
	}
	line := strings.TrimSpace(strings.Split(string(data), "\n")[0])
	p.version = line
}

func (p *Process) Start() error {
	if p.IsRunning() {
		return errors.New("sing-box is already running")
	}
	data, err := json.MarshalIndent(p.config, "", "  ")
	if err != nil {
		return fmt.Errorf("generate sing-box config: %w", err)
	}
	if err = os.MkdirAll(filepath.Dir(GetConfigPath()), 0755); err != nil {
		return err
	}
	if err = os.WriteFile(GetConfigPath(), data, fs.FileMode(0600)); err != nil {
		return fmt.Errorf("write sing-box config: %w", err)
	}
	if err = os.Chmod(GetConfigPath(), 0600); err != nil {
		return fmt.Errorf("protect sing-box config: %w", err)
	}
	cmd := exec.Command(GetBinaryPath(), "run", "-c", GetConfigPath())
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return err
	}
	if output, err := exec.Command(GetBinaryPath(), "check", "-c", GetConfigPath()).CombinedOutput(); err != nil {
		return fmt.Errorf("sing-box 配置检查失败: %s: %w", strings.TrimSpace(string(output)), err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动 sing-box 失败: %w", err)
	}
	p.mu.Lock()
	p.cmd = cmd
	p.exitErr = nil
	p.mu.Unlock()
	read := func(scanner *bufio.Scanner) {
		for scanner.Scan() {
			p.appendLine(scanner.Text())
		}
	}
	go read(bufio.NewScanner(stdout))
	go read(bufio.NewScanner(stderr))
	go func() {
		err := cmd.Wait()
		p.mu.Lock()
		if err != nil {
			p.exitErr = err
		}
		p.mu.Unlock()
	}()
	p.refreshVersion()
	return nil
}

func (p *Process) Stop() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cmd == nil || p.cmd.Process == nil || p.cmd.ProcessState != nil {
		return errors.New("sing-box is not running")
	}
	return p.cmd.Process.Kill()
}
