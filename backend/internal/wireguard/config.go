package wireguard

import (
	"fmt"
	"net/netip"
	"strings"
)

// ClientConfig holds everything needed to render a wg-quick config for a client.
// PrivateKey is left as a placeholder for the client to fill in locally.
type ClientConfig struct {
	AddressCIDR     string // e.g. "10.7.0.2/32"
	DNS             string // e.g. "1.1.1.1"
	ServerPublicKey string
	Endpoint        string // host:port
	AllowedIPs      string // "0.0.0.0/0, ::/0" for full tunnel
	KeepaliveSec    int
}

// Render returns a wg-quick compatible configuration string. The PrivateKey
// line is a placeholder the client replaces with its own generated key.
func (c ClientConfig) Render() string {
	allowed := c.AllowedIPs
	if allowed == "" {
		allowed = "0.0.0.0/0, ::/0"
	}
	keepalive := c.KeepaliveSec
	if keepalive == 0 {
		keepalive = 25
	}
	var b strings.Builder
	b.WriteString("[Interface]\n")
	b.WriteString("# Replace <CLIENT_PRIVATE_KEY> with the key generated on THIS device.\n")
	b.WriteString("PrivateKey = <CLIENT_PRIVATE_KEY>\n")
	fmt.Fprintf(&b, "Address = %s\n", c.AddressCIDR)
	fmt.Fprintf(&b, "DNS = %s\n\n", c.DNS)
	b.WriteString("[Peer]\n")
	fmt.Fprintf(&b, "PublicKey = %s\n", c.ServerPublicKey)
	fmt.Fprintf(&b, "Endpoint = %s\n", c.Endpoint)
	fmt.Fprintf(&b, "AllowedIPs = %s\n", allowed)
	fmt.Fprintf(&b, "PersistentKeepalive = %d\n", keepalive)
	return b.String()
}

// AllocatableHosts returns usable host addresses within cidr, excluding the
// network address, the broadcast address (for IPv4), and the gateway (.1 /
// first host, reserved for the server). Results are ordered ascending.
//
// The set is bounded by limit to avoid materializing huge ranges.
func AllocatableHosts(cidr string, limit int) ([]netip.Addr, error) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil {
		return nil, fmt.Errorf("invalid subnet %q: %w", cidr, err)
	}
	prefix = prefix.Masked()
	network := prefix.Addr()

	// Gateway / server address is the first host (network + 1).
	gateway := network.Next()

	var hosts []netip.Addr
	addr := gateway.Next() // first allocatable client address
	for prefix.Contains(addr) && len(hosts) < limit {
		// For IPv4, skip the broadcast (all-ones host) address.
		if prefix.Addr().Is4() && isBroadcast(prefix, addr) {
			break
		}
		hosts = append(hosts, addr)
		addr = addr.Next()
	}
	return hosts, nil
}

// FirstFreeHost returns the lowest allocatable host not present in used.
func FirstFreeHost(cidr string, used map[string]bool, scan int) (netip.Addr, error) {
	hosts, err := AllocatableHosts(cidr, scan)
	if err != nil {
		return netip.Addr{}, err
	}
	for _, h := range hosts {
		if !used[h.String()] {
			return h, nil
		}
	}
	return netip.Addr{}, fmt.Errorf("no free addresses in %s", cidr)
}

func isBroadcast(p netip.Prefix, a netip.Addr) bool {
	if !a.Is4() {
		return false
	}
	bits := p.Bits()
	if bits >= 31 {
		return false // /31, /32 have no broadcast convention here
	}
	b := a.As4()
	hostBits := 32 - bits
	// All host bits set => broadcast.
	mask := uint32(1)<<uint(hostBits) - 1
	v := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
	netv := v &^ mask
	return (v & mask) == mask && netv == v&^mask
}
