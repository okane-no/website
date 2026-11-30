package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

type fakeMailer struct {
	sent []Enquiry
	err  error
}

func (f *fakeMailer) Send(_ context.Context, _ string, e Enquiry) error {
	if f.err != nil {
		return f.err
	}
	f.sent = append(f.sent, e)
	return nil
}

func post(t *testing.T, h http.Handler, form url.Values, ip string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/kontakt", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("X-Real-Ip", ip)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func newHandler(m Mailer) *kontaktHandler {
	return &kontaktHandler{
		mailer:  m,
		to:      "hei@okane.no",
		limiter: newLimiter(5, 10*time.Minute),
		logger:  slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

func valid() url.Values {
	return url.Values{
		"navn":       {"Kari Nordmann"},
		"epost":      {"kari@example.no"},
		"virksomhet": {"Eksempel AS"},
		"arbeid":     {"Vi fører timer for hånd fra e-post inn i regnskapet."},
	}
}

func TestKontakt(t *testing.T) {
	tests := []struct {
		name     string
		form     func() url.Values
		mailErr  error
		location string
		sent     int
	}{
		{"valid enquiry is sent", valid, nil, redirectOK, 1},
		{"missing work is rejected", func() url.Values { f := valid(); f.Del("arbeid"); return f }, nil, redirectInvalid, 0},
		{"only work and email is enough", func() url.Values { return url.Values{"epost": {"kari@example.no"}, "arbeid": {"Timeføring"}} }, nil, redirectOK, 1},
		{"missing email is rejected", func() url.Values { f := valid(); f.Del("epost"); return f }, nil, redirectInvalid, 0},
		{"bad email is rejected", func() url.Values { f := valid(); f.Set("epost", "ikke-epost"); return f }, nil, redirectInvalid, 0},
		{"display name in email is rejected", func() url.Values { f := valid(); f.Set("epost", "Kari <kari@example.no>"); return f }, nil, redirectInvalid, 0},
		{"oversized answer is rejected", func() url.Values { f := valid(); f.Set("arbeid", strings.Repeat("a", 5001)); return f }, nil, redirectInvalid, 0},
		{"honeypot looks accepted but sends nothing", func() url.Values { f := valid(); f.Set("nettsted", "http://spam"); return f }, nil, redirectOK, 0},
		{"send failure is reported", valid, errors.New("graph down"), redirectFailed, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := &fakeMailer{err: tt.mailErr}
			rec := post(t, newHandler(m), tt.form(), "203.0.113.1")
			if rec.Code != http.StatusSeeOther {
				t.Fatalf("status = %d, want 303", rec.Code)
			}
			if got := rec.Header().Get("Location"); got != tt.location {
				t.Errorf("Location = %q, want %q", got, tt.location)
			}
			if len(m.sent) != tt.sent {
				t.Errorf("sent %d, want %d", len(m.sent), tt.sent)
			}
		})
	}
}

func TestKontaktRateLimit(t *testing.T) {
	m := &fakeMailer{}
	h := newHandler(m)
	for i := 0; i < 5; i++ {
		post(t, h, valid(), "203.0.113.9")
	}
	if got := post(t, h, valid(), "203.0.113.9").Header().Get("Location"); got != redirectLimited {
		t.Errorf("sixth from one address: Location = %q, want %q", got, redirectLimited)
	}
	if got := post(t, h, valid(), "203.0.113.10").Header().Get("Location"); got != redirectOK {
		t.Errorf("another address: Location = %q, want %q", got, redirectOK)
	}
	if len(m.sent) != 6 {
		t.Errorf("sent %d, want 6", len(m.sent))
	}
}

func TestLimiterWindowSlides(t *testing.T) {
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
	l := newLimiter(1, time.Minute)
	l.now = func() time.Time { return now }
	if !l.allow("a") {
		t.Fatal("first should be allowed")
	}
	if l.allow("a") {
		t.Fatal("second inside the window should be refused")
	}
	now = now.Add(61 * time.Second)
	if !l.allow("a") {
		t.Fatal("allowed again once the window has passed")
	}
}

func TestSubjectFallsBackToEmail(t *testing.T) {
	if got := (Enquiry{Email: "kari@example.no", Work: "x"}).subject(); got != "Ny henvendelse fra okane.no: kari@example.no" {
		t.Errorf("subject = %q", got)
	}
}

func TestBodyCarriesTheAnswers(t *testing.T) {
	e := Enquiry{Name: "Kari", Email: "kari@example.no", Company: "Eksempel AS", Work: "Timeføring", Systems: "Tripletex"}
	b := e.body()
	for _, want := range []string{"Kari", "kari@example.no", "Eksempel AS", "Timeføring", "Tripletex"} {
		if !strings.Contains(b, want) {
			t.Errorf("body misses %q", want)
		}
	}
	if got := e.subject(); got != "Ny henvendelse fra okane.no: Eksempel AS" {
		t.Errorf("subject = %q", got)
	}
}
