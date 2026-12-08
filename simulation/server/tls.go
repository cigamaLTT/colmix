package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"strconv"
	"time"
)

// Kết nối giữa máy và server được mã hóa bằng TLS, và máy kiểm tra đúng là server của mình rồi mới gửi khóa.
//
// Chỉ các máy của ta nối vào đây, nên không cần mua chứng chỉ: server tự lập một "nơi cấp chứng chỉ" (CA) riêng.
//   - CA tạo đúng một lần, nằm trong database. Chứng chỉ của CA đi kèm trong mã cài đặt, máy giữ trong flash.
//   - Chứng chỉ của server do CA ký, tạo lại mỗi lần bật. Đổi địa chỉ server thì các máy vẫn tin CA cũ.

// authority trả về CA của server này. Chưa có thì tạo.
func (s *Store) authority() (*x509.Certificate, *ecdsa.PrivateKey, error) {
	var certBytes, keyBytes []byte
	if err := s.db.QueryRow(`SELECT cert, key FROM authority`).Scan(&certBytes, &keyBytes); err == nil {
		cert, err1 := x509.ParseCertificate(certBytes)
		key, err2 := x509.ParseECPrivateKey(keyBytes)
		return cert, key, errors.Join(err1, err2)
	}
	template := &x509.Certificate{
		Subject:               pkix.Name{CommonName: "COLMIX"},
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	cert, key, err := issue(template, nil, nil)
	if err != nil {
		return nil, nil, err
	}
	keyBytes, err = x509.MarshalECPrivateKey(key)
	if err == nil {
		_, err = s.db.Exec(`INSERT INTO authority (cert, key) VALUES (?, ?)`, cert.Raw, keyBytes)
	}
	return cert, key, err
}

// serverTLS tạo chứng chỉ cho địa chỉ mà các máy sẽ nối tới.
func (s *Store) serverTLS(host string) (*tls.Config, error) {
	ca, caKey, err := s.authority()
	if err != nil {
		return nil, err
	}
	template := &x509.Certificate{
		Subject:     pkix.Name{CommonName: host},
		KeyUsage:    x509.KeyUsageDigitalSignature,
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	if ip := net.ParseIP(host); ip != nil {
		template.IPAddresses = []net.IP{ip}
	} else {
		template.DNSNames = []string{host}
	}
	cert, key, err := issue(template, ca, caKey)
	if err != nil {
		return nil, err
	}
	return &tls.Config{
		Certificates: []tls.Certificate{{Certificate: [][]byte{cert.Raw}, PrivateKey: key}},
		MinVersion:   tls.VersionTLS12, // ESP32 chưa bật TLS 1.3
	}, nil
}

// issue tạo khóa mới và chứng chỉ cho khóa đó. parent nil thì tự ký, dùng cho CA.
func issue(template, parent *x509.Certificate, parentKey *ecdsa.PrivateKey) (*x509.Certificate, *ecdsa.PrivateKey, error) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, nil, err
	}
	template.SerialNumber, err = rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	if err != nil {
		return nil, nil, err
	}
	template.NotBefore = time.Now().Add(-24 * time.Hour) // phòng đồng hồ hai bên lệch nhau
	template.NotAfter = template.NotBefore.AddDate(20, 0, 0)
	if parent == nil {
		parent, parentKey = template, key
	}
	raw, err := x509.CreateCertificate(rand.Reader, template, parent, &key.PublicKey, parentKey)
	if err != nil {
		return nil, nil, err
	}
	cert, err := x509.ParseCertificate(raw)
	return cert, key, err
}

// setupCode tạo "mã cài đặt": mọi thứ một máy cần để nối tới server, dán một lần vào máy.
// Có khóa của máy trong đó nên chỉ hiện đúng một lần, server không lưu lại.
func (s *Store) setupCode(id, key string) (string, error) {
	ca, _, err := s.authority()
	if err != nil {
		return "", err
	}
	_, port, _ := net.SplitHostPort(env("MQTT_ADDR", defaultMQTT))
	number, _ := strconv.Atoi(env("MQTT_PORT", port))
	text, err := json.Marshal(map[string]any{
		"id": id, "key": key, "host": mqttHost(), "port": number,
		"ca": string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: ca.Raw})),
	})
	return string(text), err
}

const defaultMQTT = "localhost:8883"

// mqttHost là địa chỉ các máy dùng để nối tới server. Máy thật thì phải đặt thành địa chỉ trong mạng nội bộ
// (ví dụ 192.168.1.10) hoặc tên miền.
func mqttHost() string { return env("MQTT_HOST", "127.0.0.1") }
