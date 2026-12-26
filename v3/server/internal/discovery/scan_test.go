package discovery

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
)

func TestDiscoveryMatchesLocalFixture(t *testing.T) {
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/web", http.StatusFound)
			return
		}
		w.Header().Set("X-Jellyfin-Version", "fixture")
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer fixture.Close()
	host, err := netip.ParseAddrPort(strings.TrimPrefix(fixture.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	discovery := New("127.0.0.1/32")
	item, ok := discovery.probe(t.Context(), host.Addr(), int(host.Port()))
	if !ok || item.DefinitionID != "jellyfin" {
		t.Fatal("local service fixture was not detected")
	}
	targets, capped, err := targets("10.0.0.0/8")
	if err != nil || !capped || len(targets) != maxScanHosts {
		t.Fatal("discovery did not obey its host limit")
	}
}
