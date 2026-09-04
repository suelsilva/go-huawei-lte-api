package huaweilteapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

var csrfRegex = regexp.MustCompile(`name="csrf_token"\s+content="([^"]+)"`)

// Session represents a stateful HTTP session to the Huawei LTE modem.
type Session struct {
	baseURL        string
	httpClient     *http.Client
	tokens         []string
	mu             sync.Mutex
	timeout        time.Duration
	encryptionKey  map[string]any
	rsaPaddingType int
}

// SessionOption allows configuring a Session.
type SessionOption func(*Session)

// WithTimeout sets a custom HTTP timeout.
func WithTimeout(d time.Duration) SessionOption {
	return func(s *Session) {
		s.timeout = d
		s.httpClient.Timeout = d
	}
}

// WithHTTPClient allows passing a custom *http.Client.
func WithHTTPClient(client *http.Client) SessionOption {
	return func(s *Session) {
		s.httpClient = client
	}
}

// NewSession creates and initializes a new Session connected to the modem gateway URL.
func NewSession(rawURL string, opts ...SessionOption) (*Session, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid modem URL: %w", err)
	}

	// Clean URL (remove user/pass from URL path if present)
	cleanURL := fmt.Sprintf("%s://%s", parsed.Scheme, parsed.Host)
	if !strings.HasSuffix(cleanURL, "/") {
		cleanURL += "/"
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create cookie jar: %w", err)
	}

	s := &Session{
		baseURL: cleanURL,
		httpClient: &http.Client{
			Jar:     jar,
			Timeout: 10 * time.Second,
		},
		tokens: make([]string, 0),
	}

	for _, opt := range opts {
		opt(s)
	}

	if err := s.InitializeTokens(); err != nil {
		return nil, fmt.Errorf("failed to initialize session tokens: %w", err)
	}

	return s, nil
}

// BaseURL returns the clean base URL of the modem.
func (s *Session) BaseURL() string {
	return s.baseURL
}

// InitializeTokens fetches initial session cookies and anti-CSRF verification tokens.
func (s *Session) InitializeTokens() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.tokens = make([]string, 0)

	// Step 1: Attempt to parse token from root homepage HTML
	req, err := http.NewRequest(http.MethodGet, s.baseURL, nil)
	if err != nil {
		return err
	}
	resp, err := s.httpClient.Do(req)
	if err == nil {
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()

		matches := csrfRegex.FindAllStringSubmatch(string(body), -1)
		for _, m := range matches {
			if len(m) > 1 && m[1] != "" {
				s.tokens = append(s.tokens, m[1])
			}
		}
	}

	// Step 2: If no tokens found in HTML, query webserver endpoints
	if len(s.tokens) == 0 {
		token, err := s.fetchTokenFromAPI()
		if err == nil && token != "" {
			s.tokens = append(s.tokens, token)
		}
	}

	return nil
}

func (s *Session) fetchTokenFromAPI() (string, error) {
	// Try /api/webserver/SesTokInfo first
	u := s.buildURL("webserver/SesTokInfo", "api")
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}

	resp, err := s.httpClient.Do(req)
	if err == nil {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		val, parseErr := ParseXMLResponse(body)
		if parseErr == nil {
			if m, ok := val.(map[string]any); ok {
				if tok, ok := m["TokInfo"].(string); ok && tok != "" {
					return tok, nil
				}
			}
		}
	}

	// Fallback to /api/webserver/token
	u = s.buildURL("webserver/token", "api")
	req, err = http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return "", err
	}
	resp, err = s.httpClient.Do(req)
	if err == nil {
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		val, parseErr := ParseXMLResponse(body)
		if parseErr == nil {
			if m, ok := val.(map[string]any); ok {
				if tok, ok := m["token"].(string); ok && tok != "" {
					return tok, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no csrf token could be discovered")
}

func (s *Session) buildURL(endpoint, prefix string) string {
	if prefix == "" {
		prefix = "api"
	}
	endpoint = strings.TrimPrefix(endpoint, "/")
	return fmt.Sprintf("%s%s/%s", s.baseURL, prefix, endpoint)
}

func (s *Session) popToken() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.tokens) == 0 {
		return ""
	}
	if len(s.tokens) > 1 {
		tok := s.tokens[0]
		s.tokens = s.tokens[1:]
		return tok
	}
	// If only 1 token left, keep using it until server provides new ones
	return s.tokens[0]
}

func (s *Session) peekToken() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.tokens) == 0 {
		return ""
	}
	return s.tokens[0]
}

func (s *Session) updateTokensFromHeaders(h http.Header, refreshCSRF bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	tok1 := h.Get("__RequestVerificationTokenone")
	tok2 := h.Get("__RequestVerificationTokentwo")
	tok := h.Get("__RequestVerificationToken")

	if refreshCSRF || tok1 != "" || tok != "" {
		s.tokens = make([]string, 0)
	}

	if tok1 != "" {
		s.tokens = append(s.tokens, tok1)
		if tok2 != "" {
			s.tokens = append(s.tokens, tok2)
		}
		return
	}

	if tok != "" {
		s.tokens = append(s.tokens, tok)
	}
}

// Get performs a GET request to the specified endpoint.
func (s *Session) Get(endpoint string, params url.Values, prefix string) (map[string]any, error) {
	return s.getWithRetry(endpoint, params, prefix, true)
}

func (s *Session) getWithRetry(endpoint string, params url.Values, prefix string, canRetry bool) (map[string]any, error) {
	finalURL := s.buildURL(endpoint, prefix)
	if len(params) > 0 {
		finalURL += "?" + params.Encode()
	}

	req, err := http.NewRequest(http.MethodGet, finalURL, nil)
	if err != nil {
		return nil, err
	}

	tok := s.peekToken()
	if tok != "" {
		req.Header.Set("__RequestVerificationToken", tok)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	parsed, err := s.processResponseData(resp, body)
	if err != nil {
		if canRetry && IsCSRFOrTokenError(err) {
			_ = s.InitializeTokens()
			return s.getWithRetry(endpoint, params, prefix, false)
		}
		return nil, err
	}

	if m, ok := parsed.(map[string]any); ok {
		return m, nil
	}
	if str, ok := parsed.(string); ok {
		return map[string]any{"response": str}, nil
	}
	return map[string]any{}, nil
}

// PostGet performs a POST request and expects a structured map response.
func (s *Session) PostGet(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool) (map[string]any, error) {
	res, err := s.postWithRetry(endpoint, data, refreshCSRF, prefix, isEncrypted, isJSON, true)
	if err != nil {
		return nil, err
	}
	if m, ok := res.(map[string]any); ok {
		return m, nil
	}
	if str, ok := res.(string); ok {
		return map[string]any{"response": str}, nil
	}
	return map[string]any{}, nil
}

// PostSet performs a POST request and expects a simple string response (e.g. "OK").
func (s *Session) PostSet(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool) (string, error) {
	res, err := s.postWithRetry(endpoint, data, refreshCSRF, prefix, isEncrypted, isJSON, true)
	if err != nil {
		return "", err
	}
	if str, ok := res.(string); ok {
		return str, nil
	}
	if m, ok := res.(map[string]any); ok {
		if r, ok := m["response"].(string); ok {
			return r, nil
		}
	}
	return "OK", nil
}

func (s *Session) postWithRetry(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool, canRetry bool) (any, error) {
	finalURL := s.buildURL(endpoint, prefix)

	var bodyData []byte
	var err error
	if data != nil {
		if isJSON {
			bodyData, err = json.Marshal(data)
		} else {
			bodyData, err = BuildRequestXML(data)
		}
		if err != nil {
			return nil, fmt.Errorf("failed to encode request data: %w", err)
		}
	}

	if isEncrypted && len(bodyData) > 0 {
		encData, err := s.encryptData(bodyData)
		if err != nil {
			return nil, fmt.Errorf("failed to encrypt payload: %w", err)
		}
		bodyData = []byte(encData)
	}

	req, err := http.NewRequest(http.MethodPost, finalURL, bytes.NewReader(bodyData))
	if err != nil {
		return nil, err
	}

	if isEncrypted {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8;enc")
		req.Header.Set("encrypt_transmit", "encrypt_transmit")
	} else if isJSON {
		req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	} else {
		req.Header.Set("Content-Type", "application/xml")
	}

	tok := s.popToken()
	if tok != "" {
		req.Header.Set("__RequestVerificationToken", tok)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	s.updateTokensFromHeaders(resp.Header, refreshCSRF)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	parsed, err := s.processResponseData(resp, body)
	if err != nil {
		if canRetry && IsCSRFOrTokenError(err) {
			_ = s.InitializeTokens()
			return s.postWithRetry(endpoint, data, refreshCSRF, prefix, isEncrypted, isJSON, false)
		}
		return nil, err
	}

	return parsed, nil
}

// PostFile uploads files via multipart/form-data.
func (s *Session) PostFile(endpoint string, files map[string][]byte, data map[string]string, prefix string) (string, error) {
	finalURL := s.buildURL(endpoint, prefix)

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	for k, v := range data {
		_ = w.WriteField(k, v)
	}

	tok := s.peekToken()
	if tok != "" {
		_ = w.WriteField("csrf_token", tok)
	}

	for filename, content := range files {
		part, err := w.CreateFormFile("file", filename)
		if err != nil {
			return "", err
		}
		if _, err := part.Write(content); err != nil {
			return "", err
		}
	}
	_ = w.Close()

	req, err := http.NewRequest(http.MethodPost, finalURL, &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	return strings.ToLower(string(body)), nil
}

func (s *Session) processResponseData(resp *http.Response, body []byte) (any, error) {
	contentType := resp.Header.Get("Content-Type")
	trimmed := bytes.TrimSpace(body)

	isJSON := strings.Contains(contentType, "application/json") ||
		(len(trimmed) > 0 && (trimmed[0] == '{' || trimmed[0] == '['))

	if isJSON {
		var result any
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}
		return result, nil
	}

	return ParseXMLResponse(body)
}

func (s *Session) encryptData(data []byte) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.encryptionKey == nil {
		res, err := s.getWithRetry("webserver/publickey", nil, "api", true)
		if err != nil {
			return "", fmt.Errorf("could not fetch publickey: %w", err)
		}
		s.encryptionKey = res

		stateLogin, err := s.getWithRetry("user/state-login", nil, "api", true)
		if err == nil {
			if pad, ok := stateLogin["rsapadingtype"].(string); ok {
				if p, err := strconv.Atoi(pad); err == nil {
					s.rsaPaddingType = p
				}
			}
		}
	}

	n, _ := s.encryptionKey["encpubkeyn"].(string)
	e, _ := s.encryptionKey["encpubkeye"].(string)
	if n == "" || e == "" {
		return "", fmt.Errorf("public key components missing (encpubkeyn/encpubkeye)")
	}

	return RSAEncrypt(e, n, data, s.rsaPaddingType)
}

// Close releases any idle connections.
func (s *Session) Close() error {
	s.httpClient.CloseIdleConnections()
	return nil
}

// Context returns a background context.
func (s *Session) Context() context.Context {
	return context.Background()
}
