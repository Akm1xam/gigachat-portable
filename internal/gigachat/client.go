package gigachat

import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"fmt"
	"net/http"
	"time"
)

//go:embed certificates/root-ca.pem
var rootCertificate []byte

func newHTTPClient(timeout time.Duration) (*http.Client, error) {
	certPool, err := x509.SystemCertPool()

	if err != nil || certPool == nil {
		certPool = x509.NewCertPool()
	}

	if !certPool.AppendCertsFromPEM(rootCertificate) {
		return nil, fmt.Errorf("Не удалось загрузить сертификат")
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()

	transport.TLSClientConfig = &tls.Config{
		RootCAs:    certPool,
		MinVersion: tls.VersionTLS12,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   timeout,
		CheckRedirect: func(
			req *http.Request,
			via []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	return client, nil

}
