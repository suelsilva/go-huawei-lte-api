package huaweilteapi

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"testing"
)

func TestEncodePasswordBase64(t *testing.T) {
	pwd := "mypassword123"
	got := EncodePassword("admin", pwd, 0, "token123")
	expected := base64.StdEncoding.EncodeToString([]byte(pwd))
	if got != expected {
		t.Fatalf("expected %s, got %s", expected, got)
	}
}

func TestEncodePasswordSHA256(t *testing.T) {
	username := "admin"
	password := "aBj8AarA"
	token := "dummy_csrf_token_123"

	// Calculate manually
	h1 := sha256.Sum256([]byte(password))
	h1Hex := hex.EncodeToString(h1[:])
	b64H1 := base64.StdEncoding.EncodeToString([]byte(h1Hex))
	combined := username + b64H1 + token
	h2 := sha256.Sum256([]byte(combined))
	h2Hex := hex.EncodeToString(h2[:])
	expected := base64.StdEncoding.EncodeToString([]byte(h2Hex))

	got := EncodePassword(username, password, 4, token)
	if got != expected {
		t.Fatalf("expected %s, got %s", expected, got)
	}
}

func TestEncodePasswordEmpty(t *testing.T) {
	if got := EncodePassword("admin", "", 4, "token"); got != "" {
		t.Fatalf("expected empty string, got %s", got)
	}
}
