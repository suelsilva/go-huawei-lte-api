package api

import (
	"net/url"
)

// Session defines the interface required by API groups to communicate with the modem.
type Session interface {
	Get(endpoint string, params url.Values, prefix string) (map[string]any, error)
	PostGet(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool) (map[string]any, error)
	PostSet(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool) (string, error)
	PostFile(endpoint string, files map[string][]byte, data map[string]string, prefix string) (string, error)
	Login(username, password string, forceNewLogin bool) error
}

// ApiGroup is the base struct embedded by all API group implementations.
type ApiGroup struct {
	Session Session
}

// NewApiGroup creates a base ApiGroup.
func NewApiGroup(s Session) ApiGroup {
	return ApiGroup{Session: s}
}

// XMLParam represents a single key-value parameter in an ordered sequence.
type XMLParam struct {
	Key   string
	Value any
}

// XMLParams is an ordered list of XML parameters that preserves insertion order.
type XMLParams []XMLParam

