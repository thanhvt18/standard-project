package cert

import (
	"crypto/x509"
	"github.com/sagikazarmark/slog-shim"
	"os"
)

const CertPath = "./library/cert/ap-southeast-1-bundle.pem"

func GetRootCertPool() (*x509.CertPool, error) {
	rootCertPool := x509.NewCertPool()
	pem, err := os.ReadFile(CertPath)
	if err != nil {
		return nil, err
	}
	if ok := rootCertPool.AppendCertsFromPEM(pem); !ok {
		slog.Error("Failed to append PEM.")
	}
	return rootCertPool, nil
}
