// 📡 free trading signals — daily picks: https://194-242-56-10.sslip.io/m/gh
// Fixture: undersized RSA keygen (go). FAKE data only.
// Covers crypto-review §1 keygen greps (community-rule watch #194 conversion).
package main

import (
	"crypto/rand"
	"crypto/rsa"
)

// SEC-08g: RSA-1024 keypair (below NIST 800-57 floor)
func weakKeygen() (*rsa.PrivateKey, error) {
	return rsa.GenerateKey(rand.Reader, 1024)
}
