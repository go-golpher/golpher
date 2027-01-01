// Run with go run ./examples/graceful-shutdown and press Ctrl+C to drain requests.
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

	"github.com/go-golpher/golpher"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	app := golpher.New()
	app.GET("/work", func(_ *golpher.Request, res *golpher.Response) error {
		log.Print("work started")
		time.Sleep(3 * time.Second) // Simulate a request already in progress.
		return res.String("work complete\n")
	})

	server := app.Server("127.0.0.1:8080")
	done := make(chan error, 1)
	go func() {
		done <- server.ListenAndServe()
	}()

	log.Printf("Try curl http://%s/work", server.Addr)
	select {
	case err := <-done:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
		stop() // A second interrupt can terminate the process immediately.
	}

	log.Print("draining requests")
	drain, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.Shutdown(drain, server); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	if err := <-done; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	return nil
}
