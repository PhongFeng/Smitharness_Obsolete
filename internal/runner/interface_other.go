//go:build !darwin

package runner

import (
	"errors"
	"net"
)

func interfaceDialer(string) (*net.Dialer, error) {
	return nil, errors.New("binding the control plane connection to an interface requires macOS")
}
