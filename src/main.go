package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"demogo/src/RESTAPI"
	"demogo/src/storage"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	startupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	store, err := storage.Open(startupCtx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer store.Close()

	auth := &AuthService{store: store}
	if err := auth.seedDemoUser(startupCtx, os.Getenv("DEMO_USER_EMAIL"), os.Getenv("DEMO_USER_PASSWORD")); err != nil {
		return fmt.Errorf("seed demo account: %w", err)
	}
	cancel()

	address := os.Getenv("OWSEC_LISTEN")
	if address == "" {
		address = "127.0.0.1:16001"
	}
	server := &http.Server{
		Addr:              address,
		Handler:           restapi.NewRouter(auth),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("OWSEC demo listening on %s", address)
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdownCtx)
	}
}
