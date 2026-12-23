package runner

import (
	"context"
	"net"
	"net/http"
	"syscall"
	"testing"
)

func TestControlPlaneBoundSockets(t *testing.T) {
	cfg, err := loadNetworkConfig(t, "lo0", "")
	if err != nil {
		t.Fatal(err)
	}
	iface, err := net.InterfaceByName(cfg.ServerInterface)
	if err != nil {
		t.Fatal(err)
	}
	tr := New(cfg).client.Transport.(*http.Transport)
	if tr.Proxy != nil || tr == http.DefaultTransport || tr.TLSClientConfig != nil && tr.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("expected a dedicated direct transport with normal TLS verification")
	}
	for _, tc := range []struct {
		network, address string
		level, option    int
	}{
		{"tcp4", "127.0.0.1:0", syscall.IPPROTO_IP, syscall.IP_BOUND_IF},
		{"tcp6", "[::1]:0", syscall.IPPROTO_IPV6, syscall.IPV6_BOUND_IF},
	} {
		t.Run(tc.network, func(t *testing.T) {
			listener, err := net.Listen(tc.network, tc.address)
			if err != nil {
				t.Fatal(err)
			}
			defer listener.Close()
			conn, err := tr.DialContext(context.Background(), "tcp", listener.Addr().String())
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			raw, err := conn.(*net.TCPConn).SyscallConn()
			if err != nil {
				t.Fatal(err)
			}
			var index int
			if e := raw.Control(func(fd uintptr) {
				index, err = syscall.GetsockoptInt(int(fd), tc.level, tc.option)
			}); e != nil {
				t.Fatal(e)
			}
			if err != nil || index != iface.Index {
				t.Fatalf("got interface %d, want %d: %v", index, iface.Index, err)
			}
		})
	}
}
