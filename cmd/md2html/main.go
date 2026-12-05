// Command md2html starts a local HTTP server which renders a markdown file
// to HTML using goldmark.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/twotwo/md2html/internal/cli"
	"github.com/twotwo/md2html/internal/server"
)

// version is overridden at build time via -ldflags by build.go.
var version = "dev"

func main() {
	log.SetFlags(0)
	log.SetPrefix("md2html: ")

	cfg, err := cli.Parse(os.Args[1:], version)
	if err != nil {
		if errors.Is(err, cli.ErrHelp) {
			cli.Usage(os.Stdout, version)
			return
		}
		fmt.Fprintf(os.Stderr, "md2html: %v\n\n", err)
		cli.Usage(os.Stderr, version)
		os.Exit(2)
	}

	if cfg.ShowVersion {
		fmt.Println(version)
		return
	}

	if err := run(cfg); err != nil {
		log.Fatalf("%v", err)
	}
}

func run(cfg cli.Config) error {
	srv, err := server.New(cfg.MarkdownFile, cfg.CSSFile, cfg.Title)
	if err != nil {
		return err
	}

	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", addr, err)
	}

	httpServer := &http.Server{
		Handler:           srv,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("rendering %s at http://%s/ (version %s)", cfg.MarkdownFile, listener.Addr(), version)
		errCh <- httpServer.Serve(listener)
	}()

	select {
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		log.Printf("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return err
		}
		return <-errCh
	}
}
