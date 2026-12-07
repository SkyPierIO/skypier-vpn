package vpn

import (
	"context"
	"slices"
	"testing"

	"github.com/SkyPierIO/skypier-vpn/pkg/utils"
	"github.com/libp2p/go-libp2p/core/protocol"
)

// A Client must not accept Tunnels; only a Node that asks for them does.
func TestOnlyANodeAcceptsTunnels(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	host, idht, err := StartNode(ctx, utils.InnerConfig{}, generateMockPrivateKey(), "0", "0")
	if err != nil {
		t.Fatalf("StartNode: %v", err)
	}
	defer host.Close()
	defer idht.Close()

	const tunnel = protocol.ID("/skypier/1.0")
	if slices.Contains(host.Mux().Protocols(), tunnel) {
		t.Fatalf("a freshly started host already accepts %s", tunnel)
	}

	AcceptTunnels(host)
	if !slices.Contains(host.Mux().Protocols(), tunnel) {
		t.Fatalf("host does not accept %s after AcceptTunnels", tunnel)
	}
}
