package model

import (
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

func TestSingBoxInboundRejectsInvalidJSON(t *testing.T) {
	_, err := (&Inbound{Protocol: Shadowsocks, Settings: `{not-json`}).GenSingBoxInboundConfig()
	if err == nil {
		t.Fatal("invalid JSON was accepted")
	}
}
