package api

import (
	"net/url"
	"testing"
)

type mockSession struct {
	lastEndpoint string
	lastPrefix   string
	lastData     any
}

func (m *mockSession) Get(endpoint string, params url.Values, prefix string) (map[string]any, error) {
	m.lastEndpoint = endpoint
	m.lastPrefix = prefix
	return map[string]any{"endpoint": endpoint, "prefix": prefix}, nil
}

func (m *mockSession) PostGet(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool) (map[string]any, error) {
	m.lastEndpoint = endpoint
	m.lastPrefix = prefix
	m.lastData = data
	return map[string]any{"endpoint": endpoint, "data": data}, nil
}

func (m *mockSession) PostSet(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool) (string, error) {
	m.lastEndpoint = endpoint
	m.lastPrefix = prefix
	m.lastData = data
	return "OK", nil
}

func (m *mockSession) PostFile(endpoint string, files map[string][]byte, data map[string]string, prefix string) (string, error) {
	m.lastEndpoint = endpoint
	m.lastPrefix = prefix
	return "OK", nil
}

func (m *mockSession) Login(username, password string, forceNewLogin bool) error {
	m.lastEndpoint = "user/login"
	return nil
}

func TestAPINetEndpoints(t *testing.T) {
	mock := &mockSession{}
	net := NewNet(mock)

	_, err := net.CurrentPLMN()
	if err != nil || mock.lastEndpoint != "net/current-plmn" {
		t.Fatalf("expected net/current-plmn, got %s", mock.lastEndpoint)
	}

	_, err = net.SetRegister("1", "72405", "7")
	if err != nil || mock.lastEndpoint != "net/register" {
		t.Fatalf("expected net/register, got %s", mock.lastEndpoint)
	}
	m, ok := mock.lastData.(map[string]any)
	if !ok || m["Plmn"] != "72405" || m["Rat"] != "7" {
		t.Fatalf("unexpected payload in SetRegister: %+v", mock.lastData)
	}

	_, err = net.Reconnect()
	if err != nil || mock.lastEndpoint != "net/reconnect" {
		t.Fatalf("expected net/reconnect, got %s", mock.lastEndpoint)
	}
}

func TestAPIDeviceEndpoints(t *testing.T) {
	mock := &mockSession{}
	dev := NewDevice(mock)

	_, err := dev.Information()
	if err != nil || mock.lastEndpoint != "device/information" {
		t.Fatalf("expected device/information, got %s", mock.lastEndpoint)
	}

	_, err = dev.Signal()
	if err != nil || mock.lastEndpoint != "device/signal" {
		t.Fatalf("expected device/signal, got %s", mock.lastEndpoint)
	}

	_, err = dev.Reboot()
	if err != nil || mock.lastEndpoint != "device/control" {
		t.Fatalf("expected device/control, got %s", mock.lastEndpoint)
	}
}

func TestAPISmsEndpoints(t *testing.T) {
	mock := &mockSession{}
	sms := NewSMS(mock)

	_, err := sms.SMSCount()
	if err != nil || mock.lastEndpoint != "sms/sms-count" {
		t.Fatalf("expected sms/sms-count, got %s", mock.lastEndpoint)
	}

	_, err = sms.DeleteSMS(10)
	if err != nil || mock.lastEndpoint != "sms/delete-sms" {
		t.Fatalf("expected sms/delete-sms, got %s", mock.lastEndpoint)
	}
}
