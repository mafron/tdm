package main

import (
	"net"
	"strings"
	"testing"
)

// Verifies: SPEC-059
func TestServeAddr(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		host string
		port int
		want string
	}{
		{"loopback default", loopbackHost, 8080, "127.0.0.1:8080"},
		{"explicit wildcard", "0.0.0.0", 9000, "0.0.0.0:9000"},
		// JoinHostPort が要る唯一の理由。Sprintf("%s:%d") なら壊れる。
		{"IPv6 literal is bracketed", "::1", 8080, "[::1]:8080"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := serveAddr(tc.host, tc.port); got != tc.want {
				t.Errorf("serveAddr(%q, %d) = %q, want %q", tc.host, tc.port, got, tc.want)
			}
		})
	}
}

// Verifies: SPEC-059
//
// 以前は ":8080" を listen しながら "localhost" と表示していた。表示は
// 実際に bind したアドレスを述べ、ネットワークに開くなら黙っていてはいけない。
func TestServeBanner(t *testing.T) {
	t.Parallel()

	loopback := serveBanner(loopbackHost, 8080)
	if !strings.Contains(loopback, "http://localhost:8080") {
		t.Errorf("loopback banner = %q, want it to name localhost", loopback)
	}
	if strings.Contains(loopback, "authentication") {
		t.Errorf("loopback banner should not warn about exposure, got %q", loopback)
	}

	exposed := serveBanner("0.0.0.0", 8080)
	if !strings.Contains(exposed, "0.0.0.0:8080") {
		t.Errorf("exposed banner = %q, want it to name the address actually bound", exposed)
	}
	if !strings.Contains(exposed, "no authentication") {
		t.Errorf("exposed banner must say the dashboard is unauthenticated, got %q", exposed)
	}
}

// Verifies: SPEC-059
//
// 文字列だけでなく、実際に開いたソケットで確かめる。既定のアドレスに listen
// したとき、同じホストの別インターフェース経由では届かないこと。
func TestServeAddr_defaultIsNotReachableOffLoopback(t *testing.T) {
	t.Parallel()

	ln, err := net.Listen("tcp", serveAddr(loopbackHost, 0))
	if err != nil {
		t.Fatalf("listen on the default host: %v", err)
	}
	defer func() { _ = ln.Close() }()

	addr, ok := ln.Addr().(*net.TCPAddr)
	if !ok {
		t.Fatalf("addr = %T, want *net.TCPAddr", ln.Addr())
	}
	if !addr.IP.IsLoopback() {
		t.Errorf("the default bind landed on %s, which is not a loopback address", addr.IP)
	}
	if addr.IP.IsUnspecified() {
		t.Error("the default bind is the wildcard address — the dashboard is exposed to the network")
	}
}
