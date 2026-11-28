package service

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"os"
)

const maxCertificateBytes = 1024 * 1024

type CertificateNames struct {
	DNSNames    []string `json:"dnsNames"`
	IPAddresses []string `json:"ipAddresses"`
	CommonName  string   `json:"commonName"`
}

// InspectCertificate returns only names from the first certificate in a PEM
// chain. It deliberately does not open or return any private key material.
func InspectCertificate(path, content string) (*CertificateNames, error) {
	if (path == "") == (content == "") {
		return nil, errors.New("请提供证书路径或 PEM 内容")
	}
	var data []byte
	if path != "" {
		info, err := os.Stat(path)
		if err != nil {
			return nil, fmt.Errorf("无法读取证书文件: %w", err)
		}
		if !info.Mode().IsRegular() || info.Size() > maxCertificateBytes {
			return nil, errors.New("证书文件必须是小于 1 MiB 的普通文件")
		}
		file, err := os.Open(path)
		if err != nil {
			return nil, fmt.Errorf("无法读取证书文件: %w", err)
		}
		defer file.Close()
		data, err = io.ReadAll(io.LimitReader(file, maxCertificateBytes+1))
		if err != nil {
			return nil, errors.New("无法读取证书文件")
		}
	} else {
		data = []byte(content)
	}
	if len(data) > maxCertificateBytes {
		return nil, errors.New("证书内容不能超过 1 MiB")
	}
	for len(data) > 0 {
		var block *pem.Block
		block, data = pem.Decode(data)
		if block == nil {
			break
		}
		if block.Type != "CERTIFICATE" {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			return nil, errors.New("证书 PEM 无效")
		}
		result := &CertificateNames{DNSNames: cert.DNSNames, IPAddresses: []string{}, CommonName: cert.Subject.CommonName}
		if result.DNSNames == nil {
			result.DNSNames = []string{}
		}
		for _, ip := range cert.IPAddresses {
			result.IPAddresses = append(result.IPAddresses, ip.String())
		}
		return result, nil
	}
	return nil, errors.New("未找到有效的 PEM 证书")
}
