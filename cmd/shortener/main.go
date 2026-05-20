package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"

	"github.com/DABronskikh/go-musthave-shortener/internal"
)

const (
	defaultHost = "localhost"
	defaultPort = "8080"
)

func main() {
	if err := execute(net.JoinHostPort(defaultHost, defaultPort)); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}

func execute(addr string) error {
	mux := http.NewServeMux()
	ctx := context.Background()

	h := internal.NewServer(mux, ctx)
	h.Init()

	server := &http.Server{
		Addr:    addr,
		Handler: h,
	}
	return server.ListenAndServe()
}
