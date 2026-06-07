package wireguard

import (
	"strings"
	"testing"
)

func TestGenerateKeyPair(t *testing.T) {
	kp, err := GenerateKeyPair()
	if err != nil {
		t.Fatalf("GenerateKeyPair: %v", err)
	}
	if !ValidPublicKey(kp.PublicKey) {
		t.Errorf("generated public key is not valid: %q", kp.PublicKey)
	}
	if kp.PrivateKey == kp.PublicKey {
		t.Error("private and public keys must differ")
	}
	// Two keypairs must not collide.
	kp2, _ := GenerateKeyPair()
	if kp.PublicKey == kp2.PublicKey {
		t.Error("expected distinct public keys")
	}
}

func TestValidPublicKey(t *testing.T) {
	if ValidPublicKey("not-base64!!") {
		t.Error("invalid base64 should fail")
	}
	if ValidPublicKey("dGVzdA==") { // "test" -> 4 bytes, not 32
		t.Error("short key should fail")
	}
}

func TestAllocatableHostsSkipsReserved(t *testing.T) {
	hosts, err := AllocatableHosts("10.7.0.0/24", 4096)
	if err != nil {
		t.Fatalf("AllocatableHosts: %v", err)
	}
	if len(hosts) != 253 { // 256 - network - gateway(.1) - broadcast
		t.Errorf("expected 253 usable hosts, got %d", len(hosts))
	}
	if hosts[0].String() != "10.7.0.2" {
		t.Errorf("first allocatable should be .2 (.1 reserved for server), got %s", hosts[0])
	}
	last := hosts[len(hosts)-1].String()
	if last != "10.7.0.254" {
		t.Errorf("last allocatable should be .254 (.255 broadcast), got %s", last)
	}
}

func TestFirstFreeHost(t *testing.T) {
	used := map[string]bool{"10.7.0.2": true, "10.7.0.3": true}
	got, err := FirstFreeHost("10.7.0.0/24", used, 4096)
	if err != nil {
		t.Fatalf("FirstFreeHost: %v", err)
	}
	if got.String() != "10.7.0.4" {
		t.Errorf("expected 10.7.0.4, got %s", got)
	}
}

func TestClientConfigRender(t *testing.T) {
	cfg := ClientConfig{
		AddressCIDR:     "10.7.0.2/32",
		DNS:             "1.1.1.1",
		ServerPublicKey: "SERVERKEY",
		Endpoint:        "fra1.example:51820",
	}
	out := cfg.Render()
	for _, want := range []string{
		"[Interface]", "[Peer]",
		"Address = 10.7.0.2/32",
		"PublicKey = SERVERKEY",
		"Endpoint = fra1.example:51820",
		"AllowedIPs = 0.0.0.0/0, ::/0",
		"PersistentKeepalive = 25",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered config missing %q\n---\n%s", want, out)
		}
	}
	// The private key must remain a client-side placeholder.
	if !strings.Contains(out, "<CLIENT_PRIVATE_KEY>") {
		t.Error("config must not embed a server-generated private key")
	}
}
