package service

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSystemDNS(t *testing.T) {
	dir := t.TempDir()
	resolv := filepath.Join(dir, "resolv.conf")
	if err := os.Symlink("/run/systemd/resolve/stub-resolv.conf", resolv); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(dir, "resolved.conf.d", "90-m-ui.conf")
	failRestart := false
	svc := &SystemDNSService{ResolvPath: resolv, ConfigPath: config, Run: func(name string, args ...string) (string, error) {
		if name == "resolvectl" {
			return "Global: 9.9.9.9\n", nil
		}
		if len(args) > 0 && args[0] == "restart" && failRestart {
			failRestart = false
			return "", errors.New("restart failed")
		}
		return "", nil
	}}
	status := svc.Status()
	if !status.Available || !strings.Contains(status.Current, "9.9.9.9") {
		t.Fatalf("unexpected status: %+v", status)
	}
	if err := svc.Save("8.8.8.8\n1.1.1.1\n8.8.8.8"); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(config)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(before), "DNS=8.8.8.8 1.1.1.1\n") {
		t.Fatal(string(before))
	}
	status = svc.Status()
	if len(status.Servers) != 2 {
		t.Fatalf("unexpected servers: %+v", status)
	}
	failRestart = true
	if err := svc.Save("9.9.9.9"); err == nil {
		t.Fatal("expected failure")
	}
	after, err := os.ReadFile(config)
	if err != nil || string(before) != string(after) {
		t.Fatal("failed to restore previous DNS configuration")
	}
	if err := svc.Save("8.8.8.8\nDNS=evil"); err == nil {
		t.Fatal("accepted injected config")
	}
	if err := svc.Save("127.0.0.53"); err == nil {
		t.Fatal("accepted local resolver loop")
	}
	if err := os.WriteFile(config, []byte("[Resolve]\nDNS=9.9.9.9\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := svc.Save("8.8.8.8"); err == nil {
		t.Fatal("overwrote unmanaged config")
	}
}
