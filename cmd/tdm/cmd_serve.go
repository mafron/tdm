package main

// Implements: DES-008, SPEC-059

import (
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/mafron/tdm/internal/web"
)

// loopbackHost は既定の待ち受けアドレス。ダッシュボードは認証を持たず、
// 台帳・ADR・ソースを読める。既定で全インターフェースに開くのは、
// その事実に対して過大な既定値になる (SPEC-059)。
const loopbackHost = "127.0.0.1"

// serveAddr は待ち受けアドレスを組み立てる。IPv6 リテラルは括る必要があるため
// net.JoinHostPort に任せる。
func serveAddr(host string, port int) string {
	return net.JoinHostPort(host, strconv.Itoa(port))
}

// serveBanner は実際に bind したアドレスを告げる。以前は ":8080" を listen
// しながら "localhost" と表示しており、表示と挙動が食い違っていた。
func serveBanner(host string, port int) string {
	if host == loopbackHost {
		return fmt.Sprintf("TDM web server listening on http://localhost:%d\n", port)
	}
	return fmt.Sprintf(
		"TDM web server listening on http://%s — reachable beyond this machine, and it has no authentication\n",
		serveAddr(host, port),
	)
}

func cmdServe(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	port := fs.Int("port", 8080, "HTTP port")
	host := fs.String("host", loopbackHost, "bind address (0.0.0.0 exposes the dashboard to the network)")
	root := fs.String("root", "", "repository root")
	if err := fs.Parse(args); err != nil {
		return exitError
	}

	rootDir, cfg, err := resolveConfig(*root)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm serve: %v\n", err)
		return exitError
	}

	srv, err := web.NewServer(rootDir, cfg)
	if err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm serve: %v\n", err)
		return exitError
	}

	addr := serveAddr(*host, *port)
	_, _ = fmt.Fprint(out, serveBanner(*host, *port))
	httpSrv := &http.Server{
		Addr:         addr,
		Handler:      srv,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	if err := httpSrv.ListenAndServe(); err != nil {
		_, _ = fmt.Fprintf(errOut, "tdm serve: %v\n", err)
		return exitError
	}
	return exitOK
}
