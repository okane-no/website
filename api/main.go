// Command api receives the contact form on okane.no and emails each enquiry to hei@okane.no.
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	var mailer Mailer
	if os.Getenv("MAIL_DRY_RUN") == "true" {
		// For local previews: the enquiry is logged and nothing is sent
		mailer = logMailer{logger}
	} else {
		cfg := graphConfig{
			TenantID:     os.Getenv("GRAPH_TENANT_ID"),
			ClientID:     os.Getenv("GRAPH_CLIENT_ID"),
			ClientSecret: os.Getenv("GRAPH_CLIENT_SECRET"),
			Sender:       os.Getenv("MAIL_SENDER"),
		}
		if cfg.TenantID == "" || cfg.ClientID == "" || cfg.ClientSecret == "" || cfg.Sender == "" {
			// Fail at start rather than accept enquiries that can never be delivered
			logger.Error("missing GRAPH_TENANT_ID, GRAPH_CLIENT_ID, GRAPH_CLIENT_SECRET or MAIL_SENDER")
			os.Exit(1)
		}
		mailer = newGraphMailer(cfg)
	}

	to := os.Getenv("MAIL_TO")
	if to == "" {
		to = "hei@okane.no"
	}

	mux := http.NewServeMux()
	mux.Handle("POST /api/kontakt", &kontaktHandler{
		mailer:  mailer,
		to:      to,
		limiter: newLimiter(5, 10*time.Minute),
		logger:  logger,
	})
	mux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	logger.Info("listening", "addr", addr, "dryRun", os.Getenv("MAIL_DRY_RUN") == "true")
	if err := srv.ListenAndServe(); err != nil {
		logger.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
