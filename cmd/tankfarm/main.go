package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tankfarm/internal/config"
	"tankfarm/internal/console"
)

func main() {
	addr := flag.String("addr", "", "listen address")
	dataDir := flag.String("data", "", "data directory")
	webDir := flag.String("web", "web", "web directory")
	flag.Parse()
	cfg := config.Default()
	if *addr != "" {
		cfg = cfg.WithAddr(*addr)
	}
	if *dataDir != "" {
		cfg = cfg.WithDataDir(*dataDir)
	}
	cfg.WebDir = *webDir
	svc, err := console.BuildServices(cfg)
	if err != nil {
		log.Fatalf("build services: %v", err)
	}
	if err := svc.Restore(); err != nil {
		log.Printf("restore skipped: %v", err)
	}
	server := console.NewServer(cfg.Addr, svc)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Printf("server exited: %v", err)
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
	svc.Bus.Close()
}
