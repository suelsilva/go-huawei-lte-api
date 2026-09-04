package api

type Security struct {
	ApiGroup
}

func NewSecurity(s Session) *Security {
	return &Security{ApiGroup: NewApiGroup(s)}
}

func (s *Security) BridgeMode() (map[string]any, error) {
	return s.Session.Get("security/bridgemode", nil, "api")
}

func (s *Security) GetFirewallSwitch() (map[string]any, error) {
	return s.Session.Get("security/firewall-switch", nil, "api")
}

func (s *Security) SetFirewallSwitch(switches map[string]any) (string, error) {
	return s.Session.PostSet("security/firewall-switch", switches, false, "api", false, false)
}

func (s *Security) MACFilter() (map[string]any, error) {
	return s.Session.Get("security/mac-filter", nil, "api")
}

func (s *Security) SetMACFilter(filter map[string]any) (string, error) {
	return s.Session.PostSet("security/mac-filter", filter, false, "api", false, false)
}

func (s *Security) LANIPFilter() (map[string]any, error) {
	return s.Session.Get("security/lan-ip-filter", nil, "api")
}

func (s *Security) SetLANIPFilter(filter map[string]any) (string, error) {
	return s.Session.PostSet("security/lan-ip-filter", filter, false, "api", false, false)
}

func (s *Security) URLFilter() (map[string]any, error) {
	return s.Session.Get("security/url-filter", nil, "api")
}

func (s *Security) SetURLFilter(filter map[string]any) (string, error) {
	return s.Session.PostSet("security/url-filter", filter, false, "api", false, false)
}

func (s *Security) UPnP() (map[string]any, error) {
	return s.Session.Get("security/upnp", nil, "api")
}

func (s *Security) SetUPnP(enable bool) (string, error) {
	val := 0
	if enable {
		val = 1
	}
	payload := map[string]any{
		"UpnpStatus": val,
	}
	return s.Session.PostSet("security/upnp", payload, false, "api", false, false)
}

func (s *Security) DMZ() (map[string]any, error) {
	return s.Session.Get("security/dmz", nil, "api")
}

func (s *Security) SetDMZ(dmz map[string]any) (string, error) {
	return s.Session.PostSet("security/dmz", dmz, false, "api", false, false)
}

func (s *Security) SIP() (map[string]any, error) {
	return s.Session.Get("security/sip", nil, "api")
}

func (s *Security) SetSIP(sip map[string]any) (string, error) {
	return s.Session.PostSet("security/sip", sip, false, "api", false, false)
}

func (s *Security) FeatureSwitch() (map[string]any, error) {
	return s.Session.Get("security/feature-switch", nil, "api")
}

func (s *Security) SpecialApplication() (map[string]any, error) {
	return s.Session.Get("security/special-application", nil, "api")
}

func (s *Security) SetSpecialApplication(apps map[string]any) (string, error) {
	return s.Session.PostSet("security/special-application", apps, false, "api", false, false)
}

func (s *Security) VirtualServers() (map[string]any, error) {
	return s.Session.Get("security/virtual-servers", nil, "api")
}

func (s *Security) SetVirtualServers(servers map[string]any) (string, error) {
	return s.Session.PostSet("security/virtual-servers", servers, false, "api", false, false)
}

func (s *Security) NAT() (map[string]any, error) {
	return s.Session.Get("security/nat", nil, "api")
}

func (s *Security) ACLs() (map[string]any, error) {
	return s.Session.Get("security/acls", nil, "api")
}

func (s *Security) ACL() (map[string]any, error) {
	return s.Session.Get("security/acl", nil, "api")
}

func (s *Security) SpecialApplications() (map[string]any, error) {
	return s.Session.Get("security/special-applications", nil, "api")
}

func (s *Security) WhiteLANIPFilter() (map[string]any, error) {
	return s.Session.Get("security/white-lan-ip-filter", nil, "api")
}

func (s *Security) WhiteURLFilter() (map[string]any, error) {
	return s.Session.Get("security/white-url-filter", nil, "api")
}

func (s *Security) SetWhiteURLFilter(urlfilters map[string]any) (string, error) {
	return s.Session.PostSet("security/white-url-filter", urlfilters, false, "api", false, false)
}
