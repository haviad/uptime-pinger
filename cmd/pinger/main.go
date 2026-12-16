// Command pinger serves the Uptime Pinger API and web page.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/haviad/uptime-pinger/internal/api"
	"github.com/haviad/uptime-pinger/internal/checker"
	"github.com/haviad/uptime-pinger/internal/hub"
	"github.com/haviad/uptime-pinger/internal/monitor"
	"github.com/haviad/uptime-pinger/internal/ratelimit"
	"github.com/haviad/uptime-pinger/internal/store"
	"github.com/haviad/uptime-pinger/web"
)

func main() {
	var (
		port         = env("PORT", "8080")
		workers      = envInt("WORKERS", 32)
		timeout      = envDuration("CHECK_TIMEOUT", 5*time.Second)
		interval     = envDuration("CHECK_INTERVAL", 30*time.Second)
		maxTargets   = envInt("MAX_TARGETS", 2000)
		checksPerSec = envInt("MAX_CHECKS_PER_SEC", 200) // 0 = unlimited
		writeRate    = envInt("WRITE_RATE_PER_SEC", 2)
		writeBurst   = envInt("WRITE_BURST", 10)
		allowPrivate = env("ALLOW_PRIVATE", "false") == "true"
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	var outbound checker.Waiter
	if checksPerSec > 0 {
		outbound = ratelimit.New(float64(checksPerSec), checksPerSec)
	}

	st, h := store.New(maxTargets), hub.New()
	pool := checker.NewPool(checker.NewHTTP(timeout, allowPrivate), workers, outbound)
	mon := monitor.New(st, h, pool, interval)

	apiSrv := &api.Server{
		Store:   st,
		Hub:     h,
		Check:   mon.Check,
		Limiter: ratelimit.NewKeyed(float64(writeRate), writeBurst),
		Static:  http.FileServerFS(web.Files()),
	}
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           apiSrv.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		// No WriteTimeout: it would cut the SSE stream.
		// Request contexts end with ctx, so SSE handlers stop on shutdown.
		BaseContext: func(net.Listener) context.Context { return ctx },
	}

	monDone := make(chan struct{})
	go func() { mon.Run(ctx); close(monDone) }()

	go func() {
		log.Printf("listening on :%s (workers=%d timeout=%s interval=%s)", port, workers, timeout, interval)
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}()

	<-ctx.Done()
	log.Print("shutting down")
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		log.Printf("shutdown: %v", err)
	}
	<-monDone
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 0 {
		log.Fatalf("%s must be a non-negative integer, got %q", key, v)
	}
	return n
}

func envDuration(key string, def time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil || d <= 0 {
		log.Fatalf("%s must be a positive duration like 5s, got %q", key, v)
	}
	return d
}
