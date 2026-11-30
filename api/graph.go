package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// graphMailer sends through Microsoft Graph as one Microsoft 365 mailbox. okane.no's mail is in Microsoft 365,
// where SMTP login is off by default, so an app registration with Mail.Send is the supported way to send.
type graphMailer struct {
	cfg  graphConfig
	http *http.Client

	mu      sync.Mutex
	token   string
	expires time.Time
}

type graphConfig struct {
	TenantID     string
	ClientID     string
	ClientSecret string
	// The mailbox the email is sent as. Exchange should restrict the app to this one mailbox.
	Sender string
}

func newGraphMailer(cfg graphConfig) *graphMailer {
	return &graphMailer{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

type graphAddress struct {
	EmailAddress struct {
		Address string `json:"address"`
		Name    string `json:"name,omitempty"`
	} `json:"emailAddress"`
}

func address(addr, name string) graphAddress {
	var a graphAddress
	a.EmailAddress.Address = addr
	a.EmailAddress.Name = name
	return a
}

func (g *graphMailer) Send(ctx context.Context, to string, e Enquiry) error {
	token, err := g.accessToken(ctx)
	if err != nil {
		return fmt.Errorf("token: %w", err)
	}

	msg := map[string]any{
		"message": map[string]any{
			"subject":      e.subject(),
			"body":         map[string]string{"contentType": "Text", "content": e.body()},
			"toRecipients": []graphAddress{address(to, "")},
			// Replying in Outlook answers the visitor, not the form
			"replyTo": []graphAddress{address(e.Email, e.Name)},
		},
		"saveToSentItems": false,
	}
	body, err := json.Marshal(msg)
	if err != nil {
		return err
	}

	endpoint := "https://graph.microsoft.com/v1.0/users/" + url.PathEscape(g.cfg.Sender) + "/sendMail"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := g.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return fmt.Errorf("sendMail: status %d: %s", resp.StatusCode, b)
	}
	return nil
}

// accessToken returns a cached client-credentials token, fetching a new one a minute before it expires.
func (g *graphMailer) accessToken(ctx context.Context) (string, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.token != "" && time.Now().Before(g.expires) {
		return g.token, nil
	}

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {g.cfg.ClientID},
		"client_secret": {g.cfg.ClientSecret},
		"scope":         {"https://graph.microsoft.com/.default"},
	}
	endpoint := "https://login.microsoftonline.com/" + url.PathEscape(g.cfg.TenantID) + "/oauth2/v2.0/token"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := g.http.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<10))
		return "", fmt.Errorf("status %d: %s", resp.StatusCode, b)
	}

	var tr struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tr); err != nil {
		return "", err
	}
	g.token = tr.AccessToken
	g.expires = time.Now().Add(time.Duration(tr.ExpiresIn)*time.Second - time.Minute)
	return g.token, nil
}

// logMailer logs the enquiry instead of sending it, for previews without Microsoft 365 credentials.
type logMailer struct{ logger *slog.Logger }

func (m logMailer) Send(_ context.Context, to string, e Enquiry) error {
	m.logger.Info("dry run: would send", "to", to, "subject", e.subject(), "body", e.body())
	return nil
}
