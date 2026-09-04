package api

type DialUp struct {
	ApiGroup
}

func NewDialUp(s Session) *DialUp {
	return &DialUp{ApiGroup: NewApiGroup(s)}
}

func (d *DialUp) MobileDataSwitch() (map[string]any, error) {
	return d.Session.Get("dialup/mobile-dataswitch", nil, "api")
}

// SetMobileDataSwitch toggles LTE mobile data (1: enable, 0: disable).
func (d *DialUp) SetMobileDataSwitch(dataswitch int) (string, error) {
	payload := map[string]any{
		"dataswitch": dataswitch,
	}
	return d.Session.PostSet("dialup/mobile-dataswitch", payload, false, "api", false, false)
}

func (d *DialUp) Connection() (map[string]any, error) {
	return d.Session.Get("dialup/connection", nil, "api")
}

func (d *DialUp) DialUpFeatureSwitch() (map[string]any, error) {
	return d.Session.Get("dialup/dialup-feature-switch", nil, "api")
}

func (d *DialUp) Profiles() (map[string]any, error) {
	return d.Session.Get("dialup/profiles", nil, "api")
}

func (d *DialUp) AutoAPN() (map[string]any, error) {
	return d.Session.Get("dialup/auto-apn", nil, "api")
}

func (d *DialUp) Dial() (string, error) {
	payload := map[string]any{
		"Action": 1,
	}
	return d.Session.PostSet("dialup/dial", payload, false, "api", false, false)
}

func (d *DialUp) SetDefaultProfile(index int) (string, error) {
	payload := map[string]any{
		"SetDefault": index,
		"Delete":     0,
		"Modify":     0,
	}
	return d.Session.PostSet("dialup/profiles", payload, false, "api", true, false)
}

func (d *DialUp) DeleteProfile(index int) (string, error) {
	payload := map[string]any{
		"SetDefault": 0,
		"Delete":     index,
		"Modify":     0,
	}
	return d.Session.PostSet("dialup/profiles", payload, false, "api", true, false)
}

func (d *DialUp) CreateProfile(name, username, password, apn, dialupNum string, authMode, ipType int, isDefault bool) (string, error) {
	setDefault := 0
	if isDefault {
		setDefault = 1
	}
	apnStatic := 0
	if apn != "" {
		apnStatic = 1
	}

	profile := map[string]any{
		"Index":        "",
		"IsValid":      1,
		"Name":         name,
		"ApnIsStatic":  apnStatic,
		"ApnName":      apn,
		"DialupNum":    dialupNum,
		"Username":     username,
		"Password":     password,
		"AuthMode":     authMode,
		"IpIsStatic":   "",
		"IpAddress":    "",
		"DnsIsStatic":  "",
		"PrimaryDns":   "",
		"SecondaryDns": "",
		"ReadOnly":     "0",
		"iptype":       ipType,
	}

	payload := map[string]any{
		"SetDefault": setDefault,
		"Delete":     0,
		"Modify":     1,
		"Profile":    profile,
	}
	return d.Session.PostSet("dialup/profiles", payload, false, "api", true, false)
}

func (d *DialUp) UpdateProfile(index int, name, username, password, apn, dialupNum string, authMode, ipType int, isDefault bool) (string, error) {
	setDefault := 0
	if isDefault {
		setDefault = 1
	}
	apnStatic := 0
	if apn != "" {
		apnStatic = 1
	}

	profile := map[string]any{
		"Index":        index,
		"IsValid":      1,
		"Name":         name,
		"ApnIsStatic":  apnStatic,
		"ApnName":      apn,
		"DialupNum":    dialupNum,
		"Username":     username,
		"Password":     password,
		"AuthMode":     authMode,
		"IpIsStatic":   "",
		"IpAddress":    "",
		"DnsIsStatic":  "",
		"PrimaryDns":   "",
		"SecondaryDns": "",
		"ReadOnly":     "0",
		"iptype":       ipType,
	}

	payload := map[string]any{
		"SetDefault": setDefault,
		"Delete":     0,
		"Modify":     2,
		"Profile":    profile,
	}
	return d.Session.PostSet("dialup/profiles", payload, false, "api", true, false)
}

func (d *DialUp) SetConnection(roamingDisabled bool) (string, error) {
	roam := 1
	if roamingDisabled {
		roam = 0
	}
	payload := map[string]any{
		"RoamAutoConnectEnable": roam,
	}
	return d.Session.PostSet("dialup/connection", payload, false, "api", false, false)
}

func (d *DialUp) SetConnectionSettings(roamAutoConnectEnable bool, maxIdleTime, connectMode, mtu int, autoDialSwitch, pdpAlwaysOn bool) (string, error) {
	roam := 0
	if roamAutoConnectEnable {
		roam = 1
	}
	autoDial := 0
	if autoDialSwitch {
		autoDial = 1
	}
	pdp := 0
	if pdpAlwaysOn {
		pdp = 1
	}

	payload := map[string]any{
		"RoamAutoConnectEnable": roam,
		"MaxIdelTime":           maxIdleTime,
		"ConnectMode":           connectMode,
		"MTU":                   mtu,
		"auto_dial_switch":      autoDial,
		"pdp_always_on":         pdp,
	}
	return d.Session.PostSet("dialup/connection", payload, false, "api", false, false)
}
