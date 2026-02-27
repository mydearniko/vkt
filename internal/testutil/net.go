package testutil

import (
	"net"
	"strconv"
	"testing"
)

func SplitHostPort(t *testing.T, addr net.Addr) (string, int) {
	t.Helper()

	host, portRaw, err := net.SplitHostPort(addr.String())
	if err != nil {
		t.Fatal(err)
	}

	port, err := strconv.Atoi(portRaw)
	if err != nil {
		t.Fatal(err)
	}

	return host, port
}
