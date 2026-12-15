package ecosystem

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	telemetry "github.com/abdulsalamalkhatib96/laravel-go-telemetry"
	"log/slog"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

// Exercise the public OTLP client with an ephemeral client identity. A
// collector that requires a certificate must reject a server-only client.
func TestCollectorMutualTLS(t *testing.T) {
	t.Setenv("OTEL_RESOURCE_ATTRIBUTES", "")
	t.Setenv("OTEL_SDK_DISABLED", "false")
	pub, key, err := ed25519.GenerateKey(rand.Reader)
	check(t, err)
	now := time.Now()
	leaf := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "fixture"}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}
	der, err := x509.CreateCertificate(rand.Reader, leaf, leaf, pub, key)
	check(t, err)
	cert, err := x509.ParseCertificate(der)
	check(t, err)
	clients := x509.NewCertPool()
	clients.AddCert(cert)
	var calls atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if len(r.TLS.VerifiedChains) == 0 || !r.TLS.PeerCertificates[0].Equal(cert) || r.URL.Path != "/v1/logs" {
			t.Error("unexpected client or route")
		}
		calls.Add(1)
		w.Header().Set("Content-Type", "application/x-protobuf")
		w.WriteHeader(200)
	}))
	server.TLS = &tls.Config{ClientAuth: tls.RequireAndVerifyClientCert, ClientCAs: clients, MinVersion: tls.VersionTLS12}
	server.StartTLS()
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	for _, authenticated := range []bool{false, true} {
		cfg := &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12}
		if authenticated {
			cfg.Certificates = []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}
		}
		tel, err := telemetry.New(t.Context(), telemetry.Config{Service: "consumer", Logs: "otlp", Metrics: "none", Endpoint: server.URL, TLS: cfg, Timeout: time.Second})
		check(t, err)
		slog.New(tel.LogHandler(nil)).Info("fixture")
		err = tel.Shutdown(t.Context())
		if (err == nil) != authenticated {
			t.Fatalf("client certificate=%v, shutdown error=%v", authenticated, err)
		}
	}
	if calls.Load() != 1 {
		t.Fatal("unexpected number of requests", calls.Load())
	}
}
