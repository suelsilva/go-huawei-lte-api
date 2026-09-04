package config

import (
	"net/url"
)

type Session interface {
	Get(endpoint string, params url.Values, prefix string) (map[string]any, error)
	PostGet(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool) (map[string]any, error)
	PostSet(endpoint string, data any, refreshCSRF bool, prefix string, isEncrypted bool, isJSON bool) (string, error)
}

type ConfigGroup struct {
	Session Session
}

func NewConfigGroup(s Session) ConfigGroup {
	return ConfigGroup{Session: s}
}

// 1. Device
type Device struct{ ConfigGroup }

func NewDevice(s Session) *Device { return &Device{ConfigGroup: NewConfigGroup(s)} }
func (c *Device) Config() (map[string]any, error) {
	return c.Session.Get("device/config.xml", nil, "config")
}

// 2. DeviceInformation
type DeviceInformation struct{ ConfigGroup }

func NewDeviceInformation(s Session) *DeviceInformation {
	return &DeviceInformation{ConfigGroup: NewConfigGroup(s)}
}
func (c *DeviceInformation) Config() (map[string]any, error) {
	return c.Session.Get("deviceinformation/config.xml", nil, "config")
}

// 3. DialUp
type DialUp struct{ ConfigGroup }

func NewDialUp(s Session) *DialUp { return &DialUp{ConfigGroup: NewConfigGroup(s)} }
func (c *DialUp) Config() (map[string]any, error) {
	return c.Session.Get("dialup/config.xml", nil, "config")
}
func (c *DialUp) ConnectMode() (map[string]any, error) {
	return c.Session.Get("dialup/connectmode.xml", nil, "config")
}
func (c *DialUp) ProfileSwitch() (map[string]any, error) {
	return c.Session.Get("dialup/profileswitch.xml", nil, "config")
}
func (c *DialUp) LMTAutoModeDisconnect() (map[string]any, error) {
	return c.Session.Get("dialup/lmt_auto_mode_disconnect.xml", nil, "config")
}

// 4. FastBoot
type FastBoot struct{ ConfigGroup }

func NewFastBoot(s Session) *FastBoot { return &FastBoot{ConfigGroup: NewConfigGroup(s)} }
func (c *FastBoot) Config() (map[string]any, error) {
	return c.Session.Get("fastboot/config.xml", nil, "config")
}

// 5. Firewall
type Firewall struct{ ConfigGroup }

func NewFirewall(s Session) *Firewall { return &Firewall{ConfigGroup: NewConfigGroup(s)} }
func (c *Firewall) Config() (map[string]any, error) {
	return c.Session.Get("firewall/config.xml", nil, "config")
}

// 6. Global
type Global struct{ ConfigGroup }

func NewGlobal(s Session) *Global { return &Global{ConfigGroup: NewConfigGroup(s)} }
func (c *Global) Config() (map[string]any, error) {
	return c.Session.Get("global/config.xml", nil, "config")
}
func (c *Global) LanguageList() (map[string]any, error) {
	return c.Session.Get("global/languagelist.xml", nil, "config")
}
func (c *Global) NetType() (map[string]any, error) {
	return c.Session.Get("global/net-type.xml", nil, "config")
}

// 7. IPv6
type IPv6 struct{ ConfigGroup }

func NewIPv6(s Session) *IPv6 { return &IPv6{ConfigGroup: NewConfigGroup(s)} }
func (c *IPv6) Config() (map[string]any, error) {
	return c.Session.Get("ipv6/config.xml", nil, "config")
}

// 8. Lan
type Lan struct{ ConfigGroup }

func NewLan(s Session) *Lan { return &Lan{ConfigGroup: NewConfigGroup(s)} }
func (c *Lan) Config() (map[string]any, error) {
	return c.Session.Get("lan/config.xml", nil, "config")
}

// 9. Network
type Network struct{ ConfigGroup }

func NewNetwork(s Session) *Network { return &Network{ConfigGroup: NewConfigGroup(s)} }
func (c *Network) Config() (map[string]any, error) {
	return c.Session.Get("network/config.xml", nil, "config")
}
func (c *Network) NetMode() (map[string]any, error) {
	return c.Session.Get("network/net-mode.xml", nil, "config")
}
func (c *Network) NetworkMode() (map[string]any, error) {
	return c.Session.Get("network/networkmode.xml", nil, "config")
}
func (c *Network) NetworkBandNull() (map[string]any, error) {
	return c.Session.Get("network/networkband_null.xml", nil, "config")
}
func (c *Network) SetOnly4G() (string, error) {
	payload := map[string]any{
		"NetworkMode": "03",
		"NetworkBand": "3FFFFFFF",
		"LTEBand":     "7FFFFFFFFFFFFFFF",
	}
	return c.Session.PostSet("net/net-mode", payload, false, "api", false, false)
}

// 10. Ota
type Ota struct{ ConfigGroup }

func NewOta(s Session) *Ota { return &Ota{ConfigGroup: NewConfigGroup(s)} }
func (c *Ota) Config() (map[string]any, error) {
	return c.Session.Get("ota/config.xml", nil, "config")
}

// 11. Pb
type Pb struct{ ConfigGroup }

func NewPb(s Session) *Pb { return &Pb{ConfigGroup: NewConfigGroup(s)} }
func (c *Pb) Config() (map[string]any, error) {
	return c.Session.Get("pb/config.xml", nil, "config")
}

// 12. PcAssistant
type PcAssistant struct{ ConfigGroup }

func NewPcAssistant(s Session) *PcAssistant { return &PcAssistant{ConfigGroup: NewConfigGroup(s)} }
func (c *PcAssistant) Config() (map[string]any, error) {
	return c.Session.Get("pcassistant/config.xml", nil, "config")
}
func (c *PcAssistant) UpdateAutorun() (map[string]any, error) {
	return c.Session.Get("pcassistant/updateautorun.xml", nil, "config")
}

// 13. Pincode
type Pincode struct{ ConfigGroup }

func NewPincode(s Session) *Pincode { return &Pincode{ConfigGroup: NewConfigGroup(s)} }
func (c *Pincode) Config() (map[string]any, error) {
	return c.Session.Get("pincode/config.xml", nil, "config")
}

// 14. Sms
type Sms struct{ ConfigGroup }

func NewSms(s Session) *Sms { return &Sms{ConfigGroup: NewConfigGroup(s)} }
func (c *Sms) Config() (map[string]any, error) {
	return c.Session.Get("sms/config.xml", nil, "config")
}

// 15. Sntp
type Sntp struct{ ConfigGroup }

func NewSntp(s Session) *Sntp { return &Sntp{ConfigGroup: NewConfigGroup(s)} }
func (c *Sntp) Config() (map[string]any, error) {
	return c.Session.Get("sntp/config.xml", nil, "config")
}

// 16. Statistic
type Statistic struct{ ConfigGroup }

func NewStatistic(s Session) *Statistic { return &Statistic{ConfigGroup: NewConfigGroup(s)} }
func (c *Statistic) Config() (map[string]any, error) {
	return c.Session.Get("statistic/config.xml", nil, "config")
}

// 17. Stk
type Stk struct{ ConfigGroup }

func NewStk(s Session) *Stk { return &Stk{ConfigGroup: NewConfigGroup(s)} }
func (c *Stk) Config() (map[string]any, error) {
	return c.Session.Get("stk/config.xml", nil, "config")
}

// 18. UPnp
type UPnp struct{ ConfigGroup }

func NewUPnp(s Session) *UPnp { return &UPnp{ConfigGroup: NewConfigGroup(s)} }
func (c *UPnp) Config() (map[string]any, error) {
	return c.Session.Get("upnp/config.xml", nil, "config")
}

// 19. Update
type Update struct{ ConfigGroup }

func NewUpdate(s Session) *Update { return &Update{ConfigGroup: NewConfigGroup(s)} }
func (c *Update) Config() (map[string]any, error) {
	return c.Session.Get("update/config.xml", nil, "config")
}

// 20. Ussd
type Ussd struct{ ConfigGroup }

func NewUssd(s Session) *Ussd { return &Ussd{ConfigGroup: NewConfigGroup(s)} }
func (c *Ussd) PrepaidUssd() (map[string]any, error) {
	return c.Session.Get("ussd/prepaidussd.xml", nil, "config")
}
func (c *Ussd) PostpaidUssd() (map[string]any, error) {
	return c.Session.Get("ussd/postpaidussd.xml", nil, "config")
}

// 21. Voice
type Voice struct{ ConfigGroup }

func NewVoice(s Session) *Voice { return &Voice{ConfigGroup: NewConfigGroup(s)} }
func (c *Voice) Config() (map[string]any, error) {
	return c.Session.Get("voice/config.xml", nil, "config")
}
func (c *Voice) Country() (map[string]any, error) {
	return c.Session.Get("voice/country.xml", nil, "config")
}

// 22. WebSd
type WebSd struct{ ConfigGroup }

func NewWebSd(s Session) *WebSd { return &WebSd{ConfigGroup: NewConfigGroup(s)} }
func (c *WebSd) Config() (map[string]any, error) {
	return c.Session.Get("websd/config.xml", nil, "config")
}

// 23. WebUICfg
type WebUICfg struct{ ConfigGroup }

func NewWebUICfg(s Session) *WebUICfg { return &WebUICfg{ConfigGroup: NewConfigGroup(s)} }
func (c *WebUICfg) Config() (map[string]any, error) {
	return c.Session.Get("webuicfg/config.xml", nil, "config")
}

// 24. Wifi
type Wifi struct{ ConfigGroup }

func NewWifi(s Session) *Wifi { return &Wifi{ConfigGroup: NewConfigGroup(s)} }
func (c *Wifi) Config() (map[string]any, error) {
	return c.Session.Get("wifi/config.xml", nil, "config")
}
func (c *Wifi) Configure() (map[string]any, error) {
	return c.Session.Get("wifi/configure.xml", nil, "config")
}
func (c *Wifi) CountryChannel() (map[string]any, error) {
	return c.Session.Get("wifi/countryChannel.xml", nil, "config")
}
func (c *Wifi) ChannelAutoMatchHardware() (map[string]any, error) {
	return c.Session.Get("wifi/channelAutoMatchHardware.xml", nil, "config")
}
