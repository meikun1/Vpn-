// Package wireguard handles WireGuard keypair generation, config rendering,
// and tunnel-IP allocation within a server's subnet.
//
// IMPORTANT: In production the *private* key is generated on the client and
// never sent to the server. The keypair helper here is used for server/node
// keys and for tests; the API only ever stores client public keys.
package wireguard

import (
	"crypto/rand"
	"encoding/base64"

	"golang.org/x/crypto/curve25519"
)

// KeyPair holds base64-encoded Curve25519 keys as used by WireGuard.
type KeyPair struct {
	PrivateKey string
	PublicKey  string
}

// GenerateKeyPair returns a new WireGuard-compatible keypair.
func GenerateKeyPair() (KeyPair, error) {
	var priv [32]byte
	if _, err := rand.Read(priv[:]); err != nil {
		return KeyPair{}, err
	}
	// Clamp per Curve25519 / WireGuard convention.
	priv[0] &= 248
	priv[31] &= 127
	priv[31] |= 64

	pub, err := curve25519.X25519(priv[:], curve25519.Basepoint)
	if err != nil {
		return KeyPair{}, err
	}
	return KeyPair{
		PrivateKey: base64.StdEncoding.EncodeToString(priv[:]),
		PublicKey:  base64.StdEncoding.EncodeToString(pub),
	}, nil
}

// ValidPublicKey reports whether s is a syntactically valid 32-byte base64 key.
func ValidPublicKey(s string) bool {
	b, err := base64.StdEncoding.DecodeString(s)
	return err == nil && len(b) == 32
}
