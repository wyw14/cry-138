package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/wyw14/cry-138/internal/api"
	"github.com/wyw14/cry-138/internal/service"
)

func main() {
	address := flag.String("addr", "127.0.0.1:8080", "listen address")
	dataDirectory := flag.String("data", "runtime-data", "runtime data directory")
	flag.Parse()
	runtime, err := service.NewRuntime(*dataDirectory)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              *address,
		Handler:           api.NewServer(runtime).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-shutdown
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("shutdown server: %v", err)
		}
	}()
	log.Printf("H2Flow listening on %s", *address)
	err = server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	if err := runtime.Close(); err != nil {
		log.Fatal(err)
	}
}
