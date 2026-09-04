package huaweilteapi

import (
	"os"
	"testing"
)

func shouldRunLiveTests() bool {
	return os.Getenv("MODEM_LIVE_TEST") == "1"
}

func getLiveClient(t *testing.T) *Client {
	if !shouldRunLiveTests() {
		t.Skip("skipping live modem test; set MODEM_LIVE_TEST=1 to run")
	}

	gateway := os.Getenv("MODEM_GATEWAY")
	if gateway == "" {
		gateway = "http://192.168.8.1/"
	}
	user := os.Getenv("MODEM_USER")
	if user == "" {
		user = "admin"
	}
	pass := os.Getenv("MODEM_PASS")
	if pass == "" {
		pass = "aBj8AarA"
	}

	client, err := NewClient(gateway, user, pass)
	if err != nil {
		t.Fatalf("failed to connect/authenticate with live modem at %s: %v", gateway, err)
	}
	return client
}

func TestLiveModemConnectionAndAuth(t *testing.T) {
	client := getLiveClient(t)
	defer client.Close()

	loginState, err := client.User.StateLogin()
	if err != nil {
		t.Fatalf("failed to query StateLogin: %v", err)
	}
	t.Logf("Live Login State: %+v", loginState)

	if state, ok := loginState["State"].(string); !ok || state != "0" {
		t.Errorf("expected login State '0', got %v", loginState["State"])
	}
}

func TestLiveModemDeviceInformation(t *testing.T) {
	client := getLiveClient(t)
	defer client.Close()

	info, err := client.Device.Information()
	if err != nil {
		t.Fatalf("failed to get device information: %v", err)
	}
	t.Logf("Device Info: Name=%v, Hardware=%v, Software=%v, IMEI=%v",
		info["DeviceName"], info["HardwareVersion"], info["SoftwareVersion"], info["Imei"])

	if name, ok := info["DeviceName"].(string); !ok || name == "" {
		t.Errorf("expected non-empty DeviceName, got %v", info["DeviceName"])
	}
}

func TestLiveModemSignal(t *testing.T) {
	client := getLiveClient(t)
	defer client.Close()

	signal, err := client.Device.Signal()
	if err != nil {
		t.Fatalf("failed to get device signal: %v", err)
	}
	t.Logf("Signal: RSRP=%v, RSSI=%v, SINR=%v, CellID=%v, Band=%v",
		signal["rsrp"], signal["rssi"], signal["sinr"], signal["cell_id"], signal["band"])

	if rssi, ok := signal["rssi"].(string); !ok || rssi == "" {
		t.Errorf("expected non-empty rssi, got %v", signal["rssi"])
	}
}

func TestLiveModemCurrentPLMN(t *testing.T) {
	client := getLiveClient(t)
	defer client.Close()

	plmn, err := client.Net.CurrentPLMN()
	if err != nil {
		t.Fatalf("failed to get current PLMN: %v", err)
	}
	t.Logf("Current PLMN: FullName=%v, Numeric=%v, Rat=%v",
		plmn["FullName"], plmn["Numeric"], plmn["Rat"])

	if num, ok := plmn["Numeric"].(string); !ok || num == "" {
		t.Errorf("expected non-empty Numeric PLMN, got %v", plmn["Numeric"])
	}
}

func TestLiveModemMonitoringStatus(t *testing.T) {
	client := getLiveClient(t)
	defer client.Close()

	status, err := client.Monitoring.Status()
	if err != nil {
		t.Fatalf("failed to get monitoring status: %v", err)
	}
	t.Logf("Monitoring Status: ConnectionStatus=%v, SignalIcon=%v, PrimaryDNS=%v",
		status["ConnectionStatus"], status["SignalIcon"], status["PrimaryDns"])

	if connStatus, ok := status["ConnectionStatus"].(string); !ok || connStatus == "" {
		t.Errorf("expected non-empty ConnectionStatus, got %v", status["ConnectionStatus"])
	}
}

func TestLiveModemTrafficStatistics(t *testing.T) {
	client := getLiveClient(t)
	defer client.Close()

	stats, err := client.Monitoring.TrafficStatistics()
	if err != nil {
		t.Fatalf("failed to get traffic statistics: %v", err)
	}
	t.Logf("Traffic Stats: TotalDownload=%v bytes, TotalUpload=%v bytes",
		stats["TotalDownload"], stats["TotalUpload"])
}

func TestLiveModemConfigGlobal(t *testing.T) {
	client := getLiveClient(t)
	defer client.Close()

	cfg, err := client.ConfigGlobal.Config()
	if err != nil {
		t.Fatalf("failed to get config global: %v", err)
	}
	t.Logf("Config Global returned successfully (%d keys)", len(cfg))
}
