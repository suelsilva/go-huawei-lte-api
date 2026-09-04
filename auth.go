package huaweilteapi

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

// DefaultUsername is the default admin username on Huawei modems.
const DefaultUsername = "admin"

// EncodePassword computes the hashed password according to passwordType.
// passwordType 4 uses double SHA-256 salted with username and CSRF token.
// passwordType 0 uses plain Base64.
func EncodePassword(username, password string, passwordType int, token string) string {
	if password == "" {
		return ""
	}

	if passwordType == 4 { // PasswordTypeSHA256
		// Step 1: sha256(password) formatted as lowercase hex
		h1 := sha256.Sum256([]byte(password))
		h1Hex := hex.EncodeToString(h1[:])

		// Step 2: base64(h1Hex)
		b64H1 := base64.StdEncoding.EncodeToString([]byte(h1Hex))

		// Step 3: username + b64H1 + token
		combined := username + b64H1 + token

		// Step 4: sha256(combined) formatted as lowercase hex
		h2 := sha256.Sum256([]byte(combined))
		h2Hex := hex.EncodeToString(h2[:])

		// Step 5: base64(h2Hex)
		return base64.StdEncoding.EncodeToString([]byte(h2Hex))
	}

	// Default / Base64 encoding
	return base64.StdEncoding.EncodeToString([]byte(password))
}

// StateLogin retrieves the current login state from the modem.
func (s *Session) StateLogin() (map[string]any, error) {
	return s.Get("user/state-login", nil, "api")
}

// StateLoginWithRetry retrieves login state with retry to handle connection resets.
func (s *Session) StateLoginWithRetry(tries int) (map[string]any, error) {
	if tries <= 0 {
		tries = 5
	}
	var lastErr error
	for i := 0; i < tries; i++ {
		res, err := s.StateLogin()
		if err == nil {
			return res, nil
		}
		lastErr = err
		time.Sleep(time.Duration(i+1) * 100 * time.Millisecond)
	}
	return nil, fmt.Errorf("state-login retries exhausted: %w", lastErr)
}

// Login authenticates against the Huawei modem using the configured or provided credentials.
func (s *Session) Login(username, password string, forceNewLogin bool) error {
	if username == "" {
		username = DefaultUsername
	}

	state, err := s.StateLoginWithRetry(5)
	if err != nil {
		// If not supported by modem model, proceed
		if IsNotSupported(err) {
			return nil
		}
		return err
	}

	// Check if already logged in
	if stateStr, ok := state["State"].(string); ok {
		if stateInt, err := strconv.Atoi(stateStr); err == nil && stateInt == 0 && !forceNewLogin {
			return nil // already logged in
		}
	}

	pwdType := 0
	if ptStr, ok := state["password_type"].(string); ok {
		if pt, err := strconv.Atoi(ptStr); err == nil {
			pwdType = pt
		}
	}

	token := s.peekToken()
	encodedPwd := EncodePassword(username, password, pwdType, token)

	payload := map[string]any{
		"Username":      username,
		"Password":      encodedPwd,
		"password_type": pwdType,
	}

	_, err = s.PostSet("user/login", payload, true, "api", false, false)
	return err
}

// Logout terminates the current authenticated session.
func (s *Session) Logout() error {
	payload := map[string]any{
		"Logout": 1,
	}
	_, err := s.PostSet("user/logout", payload, false, "api", false, false)
	if err != nil {
		if IsLoginRequired(err) || IsNotSupported(err) {
			return nil
		}
		return err
	}
	return nil
}

// IsNotSupported checks if an error represents an unsupported endpoint or feature.
func IsNotSupported(err error) bool {
	if re, ok := err.(*ResponseError); ok {
		return re.Code == ErrCodeNoSupport
	}
	return false
}
