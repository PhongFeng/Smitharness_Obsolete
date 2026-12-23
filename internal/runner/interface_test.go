package runner

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadNetworkConfig(t *testing.T, iface, proxy string) (Config, error) {
	t.Helper()
	t.Setenv("SMITHARNESS_RUNNER_TOKEN", strings.Repeat("a", 64))
	dir := t.TempDir()
	path := filepath.Join(dir, "runner.json")
	data, err := json.Marshal(Config{Server: "https://example.org", State: dir, ServerInterface: iface, HTTPSProxy: proxy})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return Load(path)
}

func TestControlPlaneNetworkConfig(t *testing.T) {
	const proxy = "http://127.0.0.1:1082"
	if _, err := loadNetworkConfig(t, "en1", proxy); err == nil || !strings.Contains(err.Error(), "mutually exclusive") {
		t.Fatalf("conflicting routes must be rejected: %v", err)
	}
	if _, err := loadNetworkConfig(t, "missing-interface", ""); err == nil || !strings.Contains(err.Error(), "server_interface") {
		t.Fatalf("invalid interface must not fall back to default routing: %v", err)
	}
	cfg, err := loadNetworkConfig(t, "", "")
	if err != nil {
		t.Fatal(err)
	}
	if New(cfg).client.Transport != nil {
		t.Fatal("unconfigured Runner should use the default transport")
	}
	cfg, err = loadNetworkConfig(t, "", proxy)
	if err != nil {
		t.Fatal(err)
	}
	tr := New(cfg).client.Transport.(*http.Transport)
	got, err := tr.Proxy(&http.Request{})
	if err != nil || got == nil || got.String() != proxy {
		t.Fatalf("configured proxy was not preserved: %v, %v", got, err)
	}
}
