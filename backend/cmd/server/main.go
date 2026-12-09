package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"time"

	"sii.local/announcement/internal/adapters/inbound/httpapi"
	"sii.local/announcement/internal/adapters/outbound/extractor"
	"sii.local/announcement/internal/adapters/outbound/sqlite"
	"sii.local/announcement/internal/usecase/eventflow"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	db := flag.String("db", "events.sqlite", "SQLite file")
	publicBase := flag.String("public-base", "http://127.0.0.1:5173", "public frontend origin for announcement links")
	flag.Parse()
	if err := serve(*addr, *db, *publicBase); err != nil {
		log.Fatal(err)
	}
}

func serve(addr, path, publicBase string) error {
	origin, err := url.Parse(publicBase)
	if err != nil || origin.Hostname() == "" || (origin.Scheme != "https" && origin.Scheme != "http") || origin.User != nil || origin.RawQuery != "" || origin.Fragment != "" || strings.Trim(origin.Path, "/") != "" {
		return errors.New("public-base must be an absolute HTTP(S) origin")
	}
	store, err := sqlite.Open(path)
	if err != nil {
		return err
	}
	defer store.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	server := &http.Server{
		Addr: addr, Handler: httpapi.New(eventflow.New(store, extractor.Extract, origin.Scheme+"://"+origin.Host)),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second,
		WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second,
	}
	stopped := make(chan error, 1)
	log.Printf("event API listening on %s", addr)
	go func() { stopped <- server.ListenAndServe() }()
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
