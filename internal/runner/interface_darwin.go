package runner

import (
	"fmt"
	"net"
	"syscall"
	"time"
)

func interfaceDialer(name string) (*net.Dialer, error) {
	if _, err := net.InterfaceByName(name); err != nil {
		return nil, err
	}
	return &net.Dialer{Timeout: 8 * time.Second, Control: func(network, _ string, conn syscall.RawConn) error {
		// Interface indices may change after a disconnect. Never fall back to
		// the default route if the configured interface disappears.
		iface, err := net.InterfaceByName(name)
		if err != nil {
			return err
		}
		level, option := syscall.IPPROTO_IP, syscall.IP_BOUND_IF
		switch network {
		case "tcp4":
		case "tcp6":
			level, option = syscall.IPPROTO_IPV6, syscall.IPV6_BOUND_IF
		default:
			return fmt.Errorf("unsupported control plane network %q", network)
		}
		var bindErr error
		if err := conn.Control(func(fd uintptr) {
			bindErr = syscall.SetsockoptInt(int(fd), level, option, iface.Index)
		}); err != nil {
			return err
		}
		return bindErr
	}}, nil
}
