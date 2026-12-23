package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Dailen233/compiler-analysis-tool/backend/internal/api"
	"github.com/Dailen233/compiler-analysis-tool/backend/internal/webui"
)

func main() {
	addr := os.Getenv("COMPILER_ADDR")
	if addr == "" {
		addr = "127.0.0.1:8081"
	}

	var apiSrv *api.Server
	modeLabel := "API only"
	if staticFS, ok := webui.Assets(); ok {
		apiSrv = api.NewServerWithStatic(staticFS)
		modeLabel = "standalone (API + embedded Web UI)"
	} else {
		apiSrv = api.NewServer()
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           apiSrv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("Compiler Analysis Tool [%s]: http://%s", modeLabel, addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatalf("server failed: %v", err)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("graceful shutdown error: %v", err)
		}
	}
}
