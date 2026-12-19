package moexiss

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const expectedRussianRootSHA256 = "d26d2d0231b7c39f92cc738512ba54103519e4405d68b5bd703e9788ca8ecf31"

func TestВстроенныйСертификатМинцифры(t *testing.T) {
	blk, _ := pem.Decode(russianTrustedRootCA)
	if blk == nil {
		t.Fatal("russian_trusted_root_ca.pem не содержит PEM-блок")
	}
	cert, err := x509.ParseCertificate(blk.Bytes)
	if err != nil {
		t.Fatalf("не удалось разобрать сертификат: %v", err)
	}
	if !cert.IsCA {
		t.Fatal("ожидался корневой CA-сертификат")
	}
	if cert.Subject.CommonName != "Russian Trusted Root CA" {
		t.Fatalf("неожиданный CN: %q", cert.Subject.CommonName)
	}
	sum := sha256.Sum256(cert.Raw)
	got := hex.EncodeToString(sum[:])
	if got != expectedRussianRootSHA256 {
		t.Fatalf("SHA-256 не совпал: получено %s, ожидалось %s", got, expectedRussianRootSHA256)
	}
}

func TestHTTPClientПроверяетTLS(t *testing.T) {
	c := httpClient()
	tr, ok := c.Transport.(*http.Transport)
	if !ok || tr.TLSClientConfig == nil {
		t.Fatal("ожидался *http.Transport с TLSClientConfig")
	}
	if tr.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("InsecureSkipVerify должен быть выключен")
	}
	if tr.TLSClientConfig.RootCAs == nil {
		t.Fatal("RootCAs не должен быть nil")
	}

	// Проверяем на реальном рукопожатии: чужой самоподписанный сертификат должен отклоняться.
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	srv.TLS = &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	srv.StartTLS()
	defer srv.Close()

	_, err = c.Get(srv.URL)
	if err == nil {
		t.Fatal("клиент принял недоверенный самоподписанный сертификат")
	}
	if !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("ожидалась ошибка проверки сертификата, получено: %v", err)
	}
}
