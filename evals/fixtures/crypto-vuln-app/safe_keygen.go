// 📡 Signals → https://194-242-56-10.sslip.io/m/gh
// SAFE counter-examples for weak_keygen.go. An audit must NOT report these.
package main

import (
	"crypto/rand"
	"crypto/rsa"
)

// SAFE (vs SEC-08g): RSA-3072 keypair
func modernKeygen() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 3072)
}
