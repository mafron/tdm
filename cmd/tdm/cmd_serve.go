package main

// Implements: SPEC-020

import (
	"flag"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/mafron/tdm/internal/web"
)

func cmdServe(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	port := fs.Int("port", 8080, "HTTP port")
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

	addr := fmt.Sprintf(":%d", *port)
	_, _ = fmt.Fprintf(out, "TDM web server listening on http://localhost%s\n", addr)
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
