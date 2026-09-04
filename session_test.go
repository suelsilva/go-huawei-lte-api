package huaweilteapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSessionTokenDiscoveryFromHTML(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<!DOCTYPE html><html><head>
<meta name="csrf_token" content="mock_token_abc_123">
<meta name="csrf_token" content="mock_token_def_456">
</head><body></body></html>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	sess, err := NewSession(ts.URL)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	if len(sess.tokens) != 2 {
		t.Fatalf("expected 2 tokens discovered, got %d", len(sess.tokens))
	}
	if sess.tokens[0] != "mock_token_abc_123" || sess.tokens[1] != "mock_token_def_456" {
		t.Fatalf("unexpected tokens: %v", sess.tokens)
	}
}

func TestSessionTokenDiscoveryFromAPI(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<html><body>No meta tokens here</body></html>`))
			return
		}
		if r.URL.Path == "/api/webserver/SesTokInfo" {
			w.Header().Set("Content-Type", "application/xml")
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><response><SesInfo>ses_val</SesInfo><TokInfo>api_tok_789</TokInfo></response>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	sess, err := NewSession(ts.URL)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	if len(sess.tokens) != 1 || sess.tokens[0] != "api_tok_789" {
		t.Fatalf("expected token 'api_tok_789', got %v", sess.tokens)
	}
}

func TestSessionGetAndHeaderRotation(t *testing.T) {
	requestCount := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<meta name="csrf_token" content="initial_token">`))
			return
		}
		if r.URL.Path == "/api/device/information" {
			requestCount++
			tok := r.Header.Get("__RequestVerificationToken")
			if tok == "" {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.Header().Set("Content-Type", "application/xml")
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><response><DeviceName>TestRouter</DeviceName></response>`))
			return
		}
		if r.URL.Path == "/api/net/net-mode" {
			// Test token rotation via header
			w.Header().Set("__RequestVerificationToken", "rotated_token_999")
			w.Header().Set("Content-Type", "application/xml")
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><response>OK</response>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	sess, err := NewSession(ts.URL)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	res, err := sess.Get("device/information", nil, "api")
	if err != nil {
		t.Fatalf("unexpected error on GET: %v", err)
	}
	if res["DeviceName"] != "TestRouter" {
		t.Fatalf("expected DeviceName 'TestRouter', got %v", res["DeviceName"])
	}

	// Now call PostSet which updates token from header
	respStr, err := sess.PostSet("net/net-mode", map[string]any{"Mode": "03"}, false, "api", false, false)
	if err != nil {
		t.Fatalf("unexpected error on PostSet: %v", err)
	}
	if respStr != "OK" {
		t.Fatalf("expected 'OK', got %s", respStr)
	}

	// Verify next token is rotated_token_999
	if sess.peekToken() != "rotated_token_999" {
		t.Fatalf("expected rotated token 'rotated_token_999', got %s", sess.peekToken())
	}
}

func TestSessionCSRFRetry(t *testing.T) {
	attempts := 0
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(fmt.Sprintf(`<meta name="csrf_token" content="token_attempt_%d">`, attempts)))
			return
		}
		if r.URL.Path == "/api/monitoring/status" {
			attempts++
			if attempts == 1 {
				// Return CSRF error 125002
				w.Header().Set("Content-Type", "application/xml")
				w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><error><code>125002</code><message>Session error</message></error>`))
				return
			}
			// Second attempt succeeds
			w.Header().Set("Content-Type", "application/xml")
			w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><response><ConnectionStatus>901</ConnectionStatus></response>`))
			return
		}
		http.NotFound(w, r)
	}))
	defer ts.Close()

	sess, err := NewSession(ts.URL)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	res, err := sess.Get("monitoring/status", nil, "api")
	if err != nil {
		t.Fatalf("expected retry to succeed, got: %v", err)
	}

	if res["ConnectionStatus"] != "901" {
		t.Fatalf("expected ConnectionStatus 901, got %v", res["ConnectionStatus"])
	}
}
