package discovery

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"sync"
	"time"
)

const maxScanHosts = 1024

type fingerprint struct {
	id, name, path, header string
	port                   int
}

var catalog = []fingerprint{
	{"jellyfin", "Jellyfin", "/web", "X-Jellyfin-Version", 8096},
	{"plex", "Plex", "/web", "X-Plex-Protocol", 32400},
	{"sonarr", "Sonarr", "", "", 8989},
	{"radarr", "Radarr", "", "", 7878},
	{"prowlarr", "Prowlarr", "", "", 9696},
	{"qbittorrent", "qBittorrent", "", "", 8080},
}

type Result struct {
	ID, Name, URL, Icon, DefinitionID string
}

type Discovery struct {
	cidr   string
	client *http.Client
}

func New(cidr string) *Discovery {
	transport := &http.Transport{
		DialContext:           (&net.Dialer{Timeout: 750 * time.Millisecond}).DialContext,
		DisableKeepAlives:     true,
		ResponseHeaderTimeout: time.Second,
	}
	return &Discovery{cidr: cidr, client: &http.Client{
		Transport: transport, Timeout: 1500 * time.Millisecond,
		CheckRedirect: func(next *http.Request, via []*http.Request) error {
			first := via[0].URL
			if len(via) >= 4 || next.URL.Scheme != first.Scheme || next.URL.Host != first.Host {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}}
}

func (discovery *Discovery) Scan(ctx context.Context) ([]Result, bool, error) {
	addresses, capped, err := targets(discovery.cidr)
	if err != nil {
		return nil, false, err
	}
	ctx, cancel := context.WithTimeout(ctx, 40*time.Second)
	defer cancel()

	type job struct {
		host netip.Addr
		port int
	}
	jobs := make(chan job)
	var workers sync.WaitGroup
	var mu sync.Mutex
	found := []Result{}
	for range min(48, len(addresses)*len(catalog)) {
		workers.Go(func() {
			for task := range jobs {
				if service, ok := discovery.probe(ctx, task.host, task.port); ok {
					mu.Lock()
					found = append(found, service)
					mu.Unlock()
				}
			}
		})
	}
schedule:
	for _, address := range addresses {
		for _, definition := range catalog {
			select {
			case jobs <- job{address, definition.port}:
			case <-ctx.Done():
				break schedule
			}
		}
	}
	close(jobs)
	workers.Wait()
	sort.Slice(found, func(i, j int) bool { return found[i].ID < found[j].ID })
	return found, capped || ctx.Err() != nil, nil
}

func (discovery *Discovery) probe(ctx context.Context, host netip.Addr, port int) (Result, bool) {
	base := fmt.Sprintf("http://%s:%d", host, port)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/", nil)
	if err != nil {
		return Result{}, false
	}
	response, err := discovery.client.Do(request)
	if err != nil {
		return Result{}, false
	}
	defer response.Body.Close()
	if response.StatusCode < 200 || response.StatusCode >= 500 {
		return Result{}, false
	}
	body, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
	def, matched := identify(port, response.Header, strings.ToLower(string(body)))
	if !matched {
		return Result{}, false
	}
	return Result{
		ID: fmt.Sprintf("%s-%s-%d", def.id, host, port), Name: def.name,
		URL: base + def.path, Icon: base + "/favicon.ico",
		DefinitionID: def.id,
	}, true
}

func identify(port int, headers http.Header, body string) (fingerprint, bool) {
	match := func(def fingerprint) bool {
		return (def.header != "" && headers.Get(def.header) != "") || strings.Contains(body, def.id)
	}
	for _, def := range catalog {
		if def.port == port && match(def) {
			return def, true
		}
	}
	for _, def := range catalog {
		if match(def) {
			return def, true
		}
	}
	return fingerprint{}, false
}

func targets(cidr string) ([]netip.Addr, bool, error) {
	if cidr == "" {
		prefix, err := detectPrefix()
		if err != nil {
			return nil, false, err
		}
		cidr = prefix.String()
	}

	prefix, err := netip.ParsePrefix(cidr)
	if err != nil || !prefix.Addr().Is4() {
		return nil, false, errors.New("SCAN_CIDR must be an IPv4 subnet")
	}
	prefix = prefix.Masked()
	hostCount := uint64(1) << (32 - prefix.Bits())
	start, end := uint64(0), hostCount
	if prefix.Bits() <= 30 {
		start, end = 1, hostCount-1
	}
	routerSpace := netip.MustParsePrefix("100.64.0.0/10")
	base := prefix.Addr().As4()
	first := uint64(base[0])<<24 | uint64(base[1])<<16 | uint64(base[2])<<8 | uint64(base[3])
	addresses := make([]netip.Addr, 0, min(uint64(maxScanHosts), end-start))
	for offset := start; offset < end && len(addresses) < maxScanHosts; offset++ {
		value := first + offset
		address := netip.AddrFrom4([4]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)})
		if !address.IsPrivate() && !address.IsLoopback() && !address.IsLinkLocalUnicast() && !routerSpace.Contains(address) {
			return nil, false, errors.New("Discovery requires a local IPv4 subnet")
		}
		addresses = append(addresses, address)
	}
	return addresses, end-start > maxScanHosts, nil
}

func detectPrefix() (netip.Prefix, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return netip.Prefix{}, errors.New("Could not determine a local subnet. Set SCAN_CIDR")
	}
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addresses, _ := iface.Addrs()
		for _, address := range addresses {
			prefix, err := netip.ParsePrefix(address.String())
			if err == nil && prefix.Addr().Is4() && (prefix.Addr().IsPrivate() || prefix.Addr().IsLinkLocalUnicast()) {
				return prefix, nil
			}
		}
	}
	return netip.Prefix{}, errors.New("Could not determine a local subnet. Set SCAN_CIDR")
}
