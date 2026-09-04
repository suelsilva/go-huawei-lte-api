package api

// ============================================================================
// DHCP Service
// ============================================================================

type Dhcp struct {
	ApiGroup
}

func NewDhcp(s Session) *Dhcp {
	return &Dhcp{ApiGroup: NewApiGroup(s)}
}

func (d *Dhcp) Settings() (map[string]any, error) {
	return d.Session.Get("dhcp/settings", nil, "api")
}

func (d *Dhcp) FeatureSwitch() (map[string]any, error) {
	return d.Session.Get("dhcp/feature-switch", nil, "api")
}

func (d *Dhcp) DhcpHostInfo() (map[string]any, error) {
	return d.Session.Get("dhcp/dhcp-host-info", nil, "api")
}

func (d *Dhcp) StaticAddrInfo() (map[string]any, error) {
	return d.Session.Get("dhcp/static-addr-info", nil, "api")
}

func (d *Dhcp) SetSettings(settings map[string]any) (string, error) {
	return d.Session.PostSet("dhcp/settings", settings, false, "api", false, false)
}

// ============================================================================
// DDNS Service
// ============================================================================

type DDns struct {
	ApiGroup
}

func NewDDns(s Session) *DDns {
	return &DDns{ApiGroup: NewApiGroup(s)}
}

func (d *DDns) GetDDNSList() (map[string]any, error) {
	return d.Session.Get("ddns/get-ddns-list", nil, "api")
}

func (d *DDns) GetStatus() (map[string]any, error) {
	return d.Session.Get("ddns/get-status", nil, "api")
}

func (d *DDns) ServerList() (map[string]any, error) {
	return d.Session.Get("ddns/serverlist", nil, "api")
}

// ============================================================================
// Diagnosis Service
// ============================================================================

type Diagnosis struct {
	ApiGroup
}

func NewDiagnosis(s Session) *Diagnosis {
	return &Diagnosis{ApiGroup: NewApiGroup(s)}
}

func (d *Diagnosis) TraceRouteResult() (map[string]any, error) {
	return d.Session.Get("diagnosis/traceroute_result", nil, "api")
}

func (d *Diagnosis) DiagnosePing() (map[string]any, error) {
	return d.Session.Get("diagnosis/diagnose_ping", nil, "api")
}

func (d *Diagnosis) SetDiagnosePing(host string) (string, error) {
	payload := map[string]any{"Host": host}
	return d.Session.PostSet("diagnosis/diagnose_ping", payload, false, "api", false, false)
}

func (d *Diagnosis) DiagnoseTraceRoute() (map[string]any, error) {
	return d.Session.Get("diagnosis/diagnose_traceroute", nil, "api")
}

func (d *Diagnosis) SetDiagnoseTraceRoute(host string) (string, error) {
	payload := map[string]any{"Host": host}
	return d.Session.PostSet("diagnosis/diagnose_traceroute", payload, false, "api", false, false)
}

func (d *Diagnosis) ActPDown() (string, error) {
	return d.Session.PostSet("diagnosis/act_pdown", map[string]any{"action": 1}, false, "api", false, false)
}

func (d *Diagnosis) TimeReboot() (map[string]any, error) {
	return d.Session.Get("diagnosis/time_reboot", nil, "api")
}

func (d *Diagnosis) WANServiceName() (map[string]any, error) {
	return d.Session.Get("diagnosis/get-wan-service-name", nil, "api")
}

// ============================================================================
// NTWK, Lan, Host, StaticRoute, SNtp, Vpn & VSim Services
// ============================================================================

type Ntwk struct {
	ApiGroup
}

func NewNtwk(s Session) *Ntwk {
	return &Ntwk{ApiGroup: NewApiGroup(s)}
}

func (n *Ntwk) LANUPnPPortMapping() (map[string]any, error) {
	return n.Session.Get("ntwk/lan_upnp_portmapping", nil, "api")
}

func (n *Ntwk) CellLock() (map[string]any, error) {
	return n.Session.Get("ntwk/celllock", nil, "api")
}

func (n *Ntwk) DualWANInfo() (map[string]any, error) {
	return n.Session.Get("ntwk/dualwaninfo", nil, "api")
}

func (n *Ntwk) LANWANConfig() (map[string]any, error) {
	return n.Session.Get("ntwk/lan_wan_config", nil, "api")
}

type Lan struct {
	ApiGroup
}

func NewLan(s Session) *Lan {
	return &Lan{ApiGroup: NewApiGroup(s)}
}

func (l *Lan) HostInfo() (map[string]any, error) {
	return l.Session.Get("lan/HostInfo", nil, "api")
}

type Host struct {
	ApiGroup
}

func NewHost(s Session) *Host {
	return &Host{ApiGroup: NewApiGroup(s)}
}

func (h *Host) Info() (map[string]any, error) {
	return h.Session.Get("host/info", nil, "api")
}

type Staticroute struct {
	ApiGroup
}

func NewStaticroute(s Session) *Staticroute {
	return &Staticroute{ApiGroup: NewApiGroup(s)}
}

func (s *Staticroute) WANPath() (map[string]any, error) {
	return s.Session.Get("staticroute/wanpath", nil, "api")
}

type SNtp struct {
	ApiGroup
}

func NewSNtp(s Session) *SNtp {
	return &SNtp{ApiGroup: NewApiGroup(s)}
}

func (s *SNtp) GetSettings() (map[string]any, error) {
	return s.Session.Get("sntp/get_settings", nil, "api")
}

func (s *SNtp) SNTPSwitch() (map[string]any, error) {
	return s.Session.Get("sntp/sntpswitch", nil, "api")
}

func (s *SNtp) ServerInfo() (map[string]any, error) {
	return s.Session.Get("sntp/serverinfo", nil, "api")
}

func (s *SNtp) TimeInfo() (map[string]any, error) {
	return s.Session.Get("sntp/timeinfo", nil, "api")
}

type Vpn struct {
	ApiGroup
}

func NewVpn(s Session) *Vpn {
	return &Vpn{ApiGroup: NewApiGroup(s)}
}

func (v *Vpn) FeatureSwitch() (map[string]any, error) {
	return v.Session.Get("vpn/feature_switch", nil, "api")
}

func (v *Vpn) BRList() (map[string]any, error) {
	return v.Session.Get("vpn/br_list", nil, "api")
}

func (v *Vpn) IPSecSettings() (map[string]any, error) {
	return v.Session.Get("vpn/ipsec_settings", nil, "api")
}

func (v *Vpn) L2TPSettings() (map[string]any, error) {
	return v.Session.Get("vpn/l2tp_settings", nil, "api")
}

func (v *Vpn) PPTPSettings() (map[string]any, error) {
	return v.Session.Get("vpn/pptp_settings", nil, "api")
}

func (v *Vpn) SetL2TPSettings(settings map[string]any) (string, error) {
	return v.Session.PostSet("vpn/l2tp_settings", settings, false, "api", false, false)
}

func (v *Vpn) SetPPTPSettings(settings map[string]any) (string, error) {
	return v.Session.PostSet("vpn/pptp_settings", settings, false, "api", false, false)
}

func (v *Vpn) Status() (map[string]any, error) {
	return v.Session.Get("vpn/status", nil, "api")
}

func (v *Vpn) ToggleStatus(enable bool, vpnType string) (string, error) {
	if vpnType == "" {
		vpnType = "pptp"
	}
	val := "0"
	if enable {
		val = "1"
	}
	payload := map[string]any{
		"enable": val,
	}
	endpoint := "vpn/" + vpnType + "_settings"
	return v.Session.PostSet(endpoint, payload, true, "api", false, false)
}

type VSim struct {
	ApiGroup
}

func NewVSim(s Session) *VSim {
	return &VSim{ApiGroup: NewApiGroup(s)}
}

func (v *VSim) OperateSwitchVSim() (map[string]any, error) {
	return v.Session.Get("vsim/operateswitch-vsim", nil, "api")
}
