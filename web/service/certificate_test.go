package service

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestInspectCertificateNames(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "legacy.example"}, DNSNames: []string{"example.test", "*.example.test"}, IPAddresses: []net.IP{net.ParseIP("192.0.2.42"), net.ParseIP("2001:db8::1")}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, publicKey, privateKey)
	if err != nil {
		t.Fatal(err)
	}
	content := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	path := filepath.Join(t.TempDir(), "certificate.pem")
	if err = os.WriteFile(path, content, 0600); err != nil {
		t.Fatal(err)
	}
	for _, input := range []struct{ path, content string }{{path: path}, {content: string(content)}} {
		got, err := InspectCertificate(input.path, input.content)
		if err != nil {
			t.Fatal(err)
		}
		if len(got.DNSNames) != 2 || got.DNSNames[0] != "example.test" || len(got.IPAddresses) != 2 || got.IPAddresses[1] != "2001:db8::1" || got.CommonName != "legacy.example" {
			t.Fatalf("unexpected names: %+v", got)
		}
	}
	if _, err = InspectCertificate("", "not a certificate"); err == nil {
		t.Fatal("invalid PEM accepted")
	}
	if _, err = InspectCertificate(path, string(content)); err == nil {
		t.Fatal("ambiguous input accepted")
	}
}
