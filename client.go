package main

import (
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"fmt"
	"net/http"
	"time"
)

//go:embed certificates/root-ca.pem
var rootCerificate []byte

func newHTTPClient() (*http.Client, error) {
	certPool, err := x509.SystemCertPool()

	if err != nil || certPool == nil {
		certPool = x509.NewCertPool()
	}

	if !certPool.AppendCertsFromPEM(rootCerificate) {
		return nil, fmt.Errorf("Не удалось загрузить сертификат")
	}

	transport := http.DefaultTransport.(*http.Transport).Clone()

	transport.TLSClientConfig = &tls.Config{
		RootCAs:    certPool,
		MinVersion: tls.VersionTLS12,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
		CheckRedirect: func(
			req *http.Request,
			via []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	return client, nil

}
