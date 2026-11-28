package service

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const dnsMarker = "# managed by m-ui\n"

var dnsMu sync.Mutex

type DNSStatus struct {
	Available bool     `json:"available"`
	Reason    string   `json:"reason"`
	Current   string   `json:"current"`
	Servers   []string `json:"servers"`
}
type SystemDNSService struct {
	ResolvPath string
	ConfigPath string
	Run        func(string, ...string) (string, error)
}

func NewSystemDNSService() *SystemDNSService {
	return &SystemDNSService{ResolvPath: "/etc/resolv.conf", ConfigPath: "/etc/systemd/resolved.conf.d/90-m-ui.conf", Run: func(name string, args ...string) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
		return string(out), err
	}}
}
func (s *SystemDNSService) supported() error {
	target, err := os.Readlink(s.ResolvPath)
	if err != nil {
		return fmt.Errorf("仅支持由 systemd-resolved 管理的 /etc/resolv.conf")
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(s.ResolvPath), target)
	}
	target = filepath.Clean(target)
	if target != "/run/systemd/resolve/stub-resolv.conf" && target != "/run/systemd/resolve/resolv.conf" {
		return fmt.Errorf("当前系统 DNS 不由支持的 systemd-resolved 配置管理")
	}
	if _, err = s.Run("systemctl", "is-active", "--quiet", "systemd-resolved.service"); err != nil {
		return fmt.Errorf("systemd-resolved 未运行")
	}
	return nil
}
func (s *SystemDNSService) readConfig() ([]byte, error) {
	info, err := os.Lstat(s.ConfigPath)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("DNS 配置文件不是普通文件")
	}
	data, err := os.ReadFile(s.ConfigPath)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(string(data), dnsMarker) {
		return nil, fmt.Errorf("DNS 配置文件已存在且不由面板管理")
	}
	return data, nil
}
func (s *SystemDNSService) Status() DNSStatus {
	status := DNSStatus{Servers: []string{}}
	if err := s.supported(); err != nil {
		status.Reason = err.Error()
		return status
	}
	data, err := s.readConfig()
	if err != nil {
		status.Reason = err.Error()
		return status
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "DNS=") {
			status.Servers = strings.Fields(strings.TrimPrefix(line, "DNS="))
		}
	}
	status.Current, err = s.Run("resolvectl", "dns")
	if err != nil {
		status.Reason = "无法读取当前 DNS 状态"
		return status
	}
	status.Available = true
	return status
}
func validateDNSServers(input string) ([]string, error) {
	fields := strings.FieldsFunc(input, func(r rune) bool { return r == '\n' || r == '\r' || r == ',' || r == ' ' || r == '\t' })
	if len(fields) == 0 || len(fields) > 8 {
		return nil, fmt.Errorf("请填写 1 到 8 个 DNS IP 地址")
	}
	seen := map[string]bool{}
	result := []string{}
	for _, value := range fields {
		ip := net.ParseIP(value)
		if ip == nil || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLoopback() {
			return nil, fmt.Errorf("无效的 DNS 服务器 IP：%s", value)
		}
		canonical := ip.String()
		if !seen[canonical] {
			seen[canonical] = true
			result = append(result, canonical)
		}
	}
	return result, nil
}
func atomicDNSWrite(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".m-ui-dns-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0644); err == nil {
		_, err = f.Write(data)
	}
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func (s *SystemDNSService) Save(input string) error {
	servers, err := validateDNSServers(input)
	if err != nil {
		return err
	}
	dnsMu.Lock()
	defer dnsMu.Unlock()
	if err = s.supported(); err != nil {
		return err
	}
	old, err := s.readConfig()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(s.ConfigPath), 0755); err != nil {
		return err
	}
	if err = atomicDNSWrite(s.ConfigPath, []byte(dnsMarker+"[Resolve]\nDNS="+strings.Join(servers, " ")+"\n")); err != nil {
		return err
	}
	if _, err = s.Run("systemctl", "restart", "systemd-resolved.service"); err != nil {
		var restoreErr error
		if old == nil {
			restoreErr = os.Remove(s.ConfigPath)
		} else {
			restoreErr = atomicDNSWrite(s.ConfigPath, old)
		}
		_, restartErr := s.Run("systemctl", "restart", "systemd-resolved.service")
		if restoreErr != nil || restartErr != nil {
			return fmt.Errorf("应用 DNS 失败，恢复配置或重启也失败：%v；%v", restoreErr, restartErr)
		}
		return fmt.Errorf("应用 DNS 失败，已恢复原配置：%v", err)
	}
	return nil
}
