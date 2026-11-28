package model

import (
	"net"
	"testing"
	"x-ui/singbox"
)

func TestSingBoxInboundUsesPanelCertificateForTLSProtocols(t *testing.T) {
	inbound := &Inbound{Port: 443, Protocol: Trojan, Tag: "inbound-443", Settings: `{"users":[{"password":"secret"}]}`}
	config, err := inbound.GenSingBoxInboundConfig()
	if err != nil {
		t.Fatal(err)
	}
	if config["type"] != "trojan" || config["listen_port"] != 443 {
		t.Fatalf("panel fields were not added: %#v", config)
	}
	tls, ok := config["tls"].(map[string]interface{})
	if !ok || tls["certificate_path"] != singbox.DefaultCertFile || tls["key_path"] != singbox.DefaultKeyFile {
		t.Fatalf("unexpected TLS defaults: %#v", config["tls"])
	}
}

func TestDefaultInboundListen(t *testing.T) {
	publicIP := net.ParseIP("8.8.8.8")
	tests := []struct {
		name     string
		protocol Protocol
		settings map[string]interface{}
		publicIP net.IP
		want     string
	}{
		{"anytls public interface", AnyTLS, nil, publicIP, "8.8.8.8"},
		{"anytls behind nat", AnyTLS, nil, nil, "0.0.0.0"},
		{"unauthenticated socks stays local", "socks", nil, publicIP, "127.0.0.1"},
		{"unauthenticated http stays local", Http, map[string]interface{}{"users": []interface{}{}}, nil, "127.0.0.1"},
		{"empty password stays local", Mixed, map[string]interface{}{"users": []interface{}{map[string]interface{}{"username": "alice", "password": ""}}}, publicIP, "127.0.0.1"},
		{"authenticated mixed", Mixed, map[string]interface{}{"users": []interface{}{map[string]interface{}{"username": "alice", "password": "secret"}}}, publicIP, "8.8.8.8"},
		{"direct stays local", Dokodemo, nil, publicIP, "127.0.0.1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := defaultInboundListen(tt.protocol, tt.settings, tt.publicIP); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAnyTLSListenDefaultsAndExplicitAddress(t *testing.T) {
	for _, listen := range []string{"", "127.0.0.1", "::1", "0.0.0.0"} {
		inbound := &Inbound{Port: 443, Protocol: AnyTLS, Listen: listen, Settings: `{}`}
		config, err := inbound.GenSingBoxInboundConfig()
		if err != nil {
			t.Fatal(err)
		}
		got, ok := config["listen"].(string)
		if !ok || got == "" {
			t.Fatalf("listen %q was omitted", listen)
		}
		if listen == "" && (got == "127.0.0.1" || got == "::1") {
			t.Fatalf("default AnyTLS listen is loopback: %q", got)
		}
		if listen != "" && got != listen {
			t.Fatalf("explicit listen %q changed to %q", listen, got)
		}
	}
}

func TestSingBoxInboundRejectsInvalidJSON(t *testing.T) {
	_, err := (&Inbound{Protocol: Shadowsocks, Settings: `{not-json`}).GenSingBoxInboundConfig()
	if err == nil {
		t.Fatal("invalid JSON was accepted")
	}
}
