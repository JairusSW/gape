package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"math/big"
	"net"
	"time"
)

type CertBundle struct {
	Cert *x509.Certificate
	DER  []byte
	Key  *ecdsa.PrivateKey
}

func issueCert(tmpl, parent *x509.Certificate, signerKey *ecdsa.PrivateKey) (CertBundle, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return CertBundle{}, err
	}
	if parent == nil {
		parent = tmpl
		signerKey = priv
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, parent, &priv.PublicKey, signerKey)
	if err != nil {
		return CertBundle{}, err
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return CertBundle{}, err
	}
	return CertBundle{Cert: cert, DER: der, Key: priv}, nil
}

func assert(cond bool, msg string) {
	if !cond {
		panic("assertion failed: " + msg)
	}
}

func main() {
	now := time.Now().Add(-time.Minute)

	// 1. Root CA
	rootTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "Go-APE Root CA", Organization: []string{"Go-APE PKI"}},
		NotBefore:             now,
		NotAfter:              now.Add(24 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}
	root, err := issueCert(rootTmpl, nil, nil)
	assert(err == nil, "issue root CA")

	// 2. Intermediate CA signed by Root
	interTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(2),
		Subject:               pkix.Name{CommonName: "Go-APE Intermediate CA"},
		NotBefore:             now,
		NotAfter:              now.Add(12 * time.Hour),
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLenZero:        true,
	}
	inter, err := issueCert(interTmpl, root.Cert, root.Key)
	assert(err == nil, "issue intermediate CA")

	// 3. Leaf server cert signed by Intermediate
	leafTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(100),
		Subject:      pkix.Name{CommonName: "api.local"},
		DNSNames:     []string{"api.local", "svc.local"},
		NotBefore:    now,
		NotAfter:     now.Add(2 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leaf, err := issueCert(leafTmpl, inter.Cert, inter.Key)
	assert(err == nil, "issue leaf cert")

	// 4. Verify X.509 certificate chain
	rootPool := x509.NewCertPool()
	rootPool.AddCert(root.Cert)
	interPool := x509.NewCertPool()
	interPool.AddCert(inter.Cert)

	chains, err := leaf.Cert.Verify(x509.VerifyOptions{
		DNSName:       "api.local",
		Roots:         rootPool,
		Intermediates: interPool,
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	})
	assert(err == nil && len(chains) == 1 && len(chains[0]) == 3, "x509 3-cert chain verify")

	// Wrong hostname must fail verification
	_, err = leaf.Cert.Verify(x509.VerifyOptions{
		DNSName:       "evil.local",
		Roots:         rootPool,
		Intermediates: interPool,
	})
	assert(err != nil, "wrong DNSName rejected")

	// 5. Full TLS 1.3 handshake over net.Pipe using issued chain
	cConn, sConn := net.Pipe()
	tlsCert := tls.Certificate{
		Certificate: [][]byte{leaf.DER, inter.DER},
		PrivateKey:  leaf.Key,
	}

	srvErr := make(chan error, 1)
	go func() {
		srv := tls.Server(sConn, &tls.Config{
			MinVersion:   tls.VersionTLS13,
			Certificates: []tls.Certificate{tlsCert},
		})
		defer srv.Close()
		if err := srv.Handshake(); err != nil {
			srvErr <- err
			return
		}
		buf := make([]byte, 32)
		n, err := srv.Read(buf)
		if err != nil && err != io.EOF {
			srvErr <- err
			return
		}
		_, err = srv.Write([]byte("echo:" + string(buf[:n])))
		srvErr <- err
	}()

	cli := tls.Client(cConn, &tls.Config{
		MinVersion: tls.VersionTLS13,
		ServerName: "api.local",
		RootCAs:    rootPool,
	})
	assert(cli.Handshake() == nil, "TLS client handshake")
	state := cli.ConnectionState()
	assert(state.Version == tls.VersionTLS13 && len(state.VerifiedChains) > 0, "TLS 1.3 verified chain")

	_, err = cli.Write([]byte("ping-tls"))
	assert(err == nil, "TLS write")
	reply := make([]byte, 64)
	n, err := cli.Read(reply)
	assert(err == nil && string(reply[:n]) == "echo:ping-tls", "TLS echo")
	_ = cli.Close()
	assert(<-srvErr == nil, "TLS server clean")

	fmt.Println("OK: projects/p070_ecdsa_x509_ca")
}
