package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"sms/adapters"
	"sms/application"
	"sms/domain"
)

func main() {
	path := flag.String("config", "config.json", "JSON configuration file")
	flag.Parse()
	if err := run(*path); err != nil {
		log.Fatal(err)
	}
}

func run(path string) (err error) {
	cfg, err := loadConfig(path)
	if err != nil {
		return fmt.Errorf("configuration: %w", err)
	}
	const ownerOnly = 0600
	file, err := os.OpenFile(cfg.AuditFile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, ownerOnly)
	if err != nil {
		return fmt.Errorf("audit: %w", err)
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	metrics := new(adapters.Metrics)
	service := application.Service{
		Parser: domain.Parser{}, MaxText: cfg.MaxText,
		Audit:   adapters.Audit{Logger: log.New(file, "", log.LstdFlags|log.LUTC)},
		Metrics: metrics,
	}
	server := http.Server{
		Addr: cfg.Address, Handler: adapters.Routes(service, metrics, cfg.MaxBody),
		ReadHeaderTimeout: time.Duration(cfg.Read) * time.Second,
		ReadTimeout:       time.Duration(cfg.Read) * time.Second,
		WriteTimeout:      time.Duration(cfg.Write) * time.Second,
		IdleTimeout:       time.Duration(cfg.Idle) * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	done := make(chan error, 1)
	go func() { done <- server.ListenAndServe() }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		deadline, cancel := context.WithTimeout(context.Background(), time.Duration(cfg.Shutdown)*time.Second)
		defer cancel()
		if err := server.Shutdown(deadline); err != nil {
			return errors.Join(err, server.Close())
		}
		if err := <-done; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	}
}
