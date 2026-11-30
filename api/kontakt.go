package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Enquiry is one submitted contact form.
type Enquiry struct {
	Name    string
	Email   string
	Company string
	Phone   string
	Work    string
	Systems string
}

// Mailer delivers an enquiry as an email to the given address.
type Mailer interface {
	Send(ctx context.Context, to string, e Enquiry) error
}

// The form is a plain HTML form, so every answer is a redirect back to a page on the site. That way it
// works without JavaScript and the static site needs no client code to show the outcome.
const (
	redirectOK      = "/takk"
	redirectInvalid = "/din-agent?feil=skjema#skjema"
	redirectFailed  = "/din-agent?feil=sending#skjema"
	redirectLimited = "/din-agent?feil=grense#skjema"
)

type kontaktHandler struct {
	mailer  Mailer
	to      string
	limiter *limiter
	logger  *slog.Logger
}

func (h *kontaktHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 32<<10)
	if err := r.ParseForm(); err != nil {
		http.Redirect(w, r, redirectInvalid, http.StatusSeeOther)
		return
	}

	// The honeypot field is hidden from people; a filled one is a bot. It gets the same answer as a real
	// submission so it learns nothing.
	if r.PostFormValue("nettsted") != "" {
		h.logger.Info("honeypot filled, dropped")
		http.Redirect(w, r, redirectOK, http.StatusSeeOther)
		return
	}

	if !h.limiter.allow(clientIP(r)) {
		http.Redirect(w, r, redirectLimited, http.StatusSeeOther)
		return
	}

	e := Enquiry{
		Name:    field(r, "navn", 200),
		Email:   field(r, "epost", 200),
		Company: field(r, "virksomhet", 200),
		Phone:   field(r, "telefon", 50),
		Work:    field(r, "arbeid", 5000),
		Systems: field(r, "systemer", 2000),
	}
	if !e.valid() {
		http.Redirect(w, r, redirectInvalid, http.StatusSeeOther)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	if err := h.mailer.Send(ctx, h.to, e); err != nil {
		h.logger.Error("send failed", "err", err)
		http.Redirect(w, r, redirectFailed, http.StatusSeeOther)
		return
	}
	h.logger.Info("enquiry sent", "company", e.Company)
	http.Redirect(w, r, redirectOK, http.StatusSeeOther)
}

func (e Enquiry) valid() bool {
	if e.Work == "" {
		return false
	}
	addr, err := mail.ParseAddress(e.Email)
	// ParseAddress also accepts "Name <a@b>", which would let a visitor smuggle a display name into Reply-To
	return err == nil && addr.Address == e.Email
}

// field returns a trimmed form value, or "" when it is longer than max runes so an oversized answer fails
// validation instead of being cut silently.
func field(r *http.Request, name string, max int) string {
	v := strings.TrimSpace(r.PostFormValue(name))
	if utf8.RuneCountInString(v) > max {
		return ""
	}
	return v
}

func (e Enquiry) subject() string {
	who := e.Company
	if who == "" {
		who = e.Name
	}
	if who == "" {
		who = e.Email
	}
	return "Ny henvendelse fra okane.no: " + who
}

func (e Enquiry) body() string {
	var b strings.Builder
	if e.Name != "" {
		fmt.Fprintf(&b, "Navn: %s\n", e.Name)
	}
	fmt.Fprintf(&b, "E-post: %s\n", e.Email)
	if e.Company != "" {
		fmt.Fprintf(&b, "Virksomhet: %s\n", e.Company)
	}
	if e.Phone != "" {
		fmt.Fprintf(&b, "Telefon: %s\n", e.Phone)
	}
	fmt.Fprintf(&b, "\nHva vil dere automatisere?\n%s\n", e.Work)
	if e.Systems != "" {
		fmt.Fprintf(&b, "\nSystemer dere bruker i dag:\n%s\n", e.Systems)
	}
	b.WriteString("\nSendt fra skjemaet på okane.no/din-agent. Svar på denne e-posten for å svare avsenderen.\n")
	return b.String()
}

// clientIP is the visitor's address as ingress-nginx reports it. The service is only reachable through the
// ingress, so the header can be trusted.
func clientIP(r *http.Request) string {
	if ip := r.Header.Get("X-Real-Ip"); ip != "" {
		return ip
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limiter allows n submissions per address in a sliding window. It lives in memory, which is enough to stop
// one visitor or a simple script flooding the inbox; it resets when the pod restarts.
type limiter struct {
	mu     sync.Mutex
	n      int
	window time.Duration
	seen   map[string][]time.Time
	now    func() time.Time
}

func newLimiter(n int, window time.Duration) *limiter {
	return &limiter{n: n, window: window, seen: map[string][]time.Time{}, now: time.Now}
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	recent := l.seen[key][:0]
	for _, t := range l.seen[key] {
		if now.Sub(t) < l.window {
			recent = append(recent, t)
		}
	}
	if len(recent) >= l.n {
		l.seen[key] = recent
		return false
	}
	l.seen[key] = append(recent, now)
	return true
}
