package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/doITmagic/romana/v2/internal/mcp"
	"github.com/doITmagic/romana/v2/internal/verifica"
)

const versiune = "2.0.0-proba"

// serveste ascultă pe adresele date până la Ctrl+C sau SIGTERM, apoi lasă cererile începute să se termine.
func serveste(v *verifica.Verificator, asculta, gazde string) error {
	ctx, gata := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer gata()
	jurnal := slog.New(slog.NewTextHandler(os.Stderr, nil))
	adrese := lista(asculta)
	if len(adrese) == 0 {
		return errors.New("lipsește adresa de ascultat")
	}
	srv := &http.Server{
		Handler:           mcp.Nou(v, append(adrese, lista(gazde)...), versiune, jurnal).Rute(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	oprit := make(chan error, len(adrese))
	for _, a := range adrese {
		l, err := net.Listen("tcp", a)
		if err != nil {
			return errors.Join(fmt.Errorf("ascultarea pe %s: %w", a, err), srv.Close())
		}
		jurnal.Info("ascult", "adresa", "http://"+a+"/mcp")
		go func() { oprit <- srv.Serve(l) }()
	}
	select {
	case err := <-oprit:
		return errors.Join(err, srv.Close())
	case <-ctx.Done():
	}
	inchidere, anuleaza := context.WithTimeout(context.Background(), 10*time.Second)
	defer anuleaza()
	return srv.Shutdown(inchidere)
}

func lista(s string) []string {
	var out []string
	for _, x := range strings.Split(s, ",") {
		if x = strings.ToLower(strings.TrimSpace(x)); x != "" {
			out = append(out, x)
		}
	}
	return out
}
