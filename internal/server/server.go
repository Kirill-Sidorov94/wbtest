package server

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"
	"log"
)

const (
	shutdownTimeout = 15 * time.Second
)

type router interface {
	http.Handler
}

type Options struct {
	Router router
	Port   string
}

type Server struct {
	engine *http.Server
}

func New(o *Options) *Server {
	httpsrv := &http.Server{
		Addr:    o.Port,
		Handler: o.Router,
	}

	return &Server{engine: httpsrv}
}

func (s *Server) Run(ctx context.Context) error {
	log.Printf("server.Run(): starting server on %s", s.engine.Addr)

	runCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	wg.Add(1)

	go func() {
		defer wg.Done()
		<-runCtx.Done()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		if err := s.Shutdown(shutdownCtx); err != nil {
			log.Printf("server.Run(): %v", err)
		}
	}()

	if err := s.engine.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		cancel()
		wg.Wait()
		return err
	}

	wg.Wait()
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
	log.Println("server.Shutdown(): starting server shutdown...")
	if err := s.engine.Shutdown(ctx); err != nil {
		return err
	}

	log.Println("server.Shutdown(): server gracefully stopped")
	return nil
}
