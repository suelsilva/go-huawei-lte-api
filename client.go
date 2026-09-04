package huaweilteapi

import (
	"github.com/suel/go-huawei-lte-api/api"
	"github.com/suel/go-huawei-lte-api/config"
	"github.com/suel/go-huawei-lte-api/usermanual"
)

// Client is the root API client exposing all modem services and config endpoints.
type Client struct {
	Session *Session

	// 45 API Groups
	Net          *api.Net
	Device       *api.Device
	Monitoring   *api.Monitoring
	DialUp       *api.DialUp
	SMS          *api.SMS
	WLan         *api.WLan
	User         *api.User
	Security     *api.Security
	Dhcp         *api.Dhcp
	Pin          *api.Pin
	OnlineUpdate *api.OnlineUpdate
	Ota          *api.Ota
	Pb           *api.Pb
	Redirection  *api.Redirection
	SNtp         *api.SNtp
	SdCard       *api.SdCard
	Staticroute  *api.Staticroute
	Statistic    *api.Statistic
	Syslog       *api.Syslog
	System       *api.System
	Time         *api.Time
	TimeRule     *api.TimeRule
	UsbPrinter   *api.UsbPrinter
	UsbStorage   *api.UsbStorage
	Ussd         *api.Ussd
	VSim         *api.VSim
	Voice        *api.Voice
	Vpn          *api.Vpn
	WebServer    *api.WebServer
	DDns         *api.DDns
	Diagnosis    *api.Diagnosis
	FileManager  *api.FileManager
	Global       *api.Global
	Host         *api.Host
	Lan          *api.Lan
	Language     *api.Language
	Led          *api.Led
	Log          *api.Log
	MLog         *api.MLog
	Ntwk         *api.Ntwk
	App          *api.App
	Bluetooth    *api.Bluetooth
	Cradle       *api.Cradle
	Developer    *api.Developer
	Cwmp         *api.Cwmp

	// 24 Config Groups
	ConfigDevice            *config.Device
	ConfigDeviceInformation *config.DeviceInformation
	ConfigDialUp            *config.DialUp
	ConfigFastBoot          *config.FastBoot
	ConfigFirewall          *config.Firewall
	ConfigGlobal            *config.Global
	ConfigIPv6              *config.IPv6
	ConfigLan               *config.Lan
	ConfigNetwork           *config.Network
	ConfigOta               *config.Ota
	ConfigPb                *config.Pb
	ConfigPcAssistant       *config.PcAssistant
	ConfigPincode           *config.Pincode
	ConfigSms               *config.Sms
	ConfigSntp              *config.Sntp
	ConfigStatistic         *config.Statistic
	ConfigStk               *config.Stk
	ConfigUPnp              *config.UPnp
	ConfigUpdate            *config.Update
	ConfigUssd              *config.Ussd
	ConfigVoice             *config.Voice
	ConfigWebSd             *config.WebSd
	ConfigWebUICfg          *config.WebUICfg
	ConfigWifi              *config.Wifi

	// Usermanual Groups
	UsermanualPublicSysResources *usermanual.PublicSysResources
}

// NewClient connects to the Huawei modem, discovers session tokens and authenticates if credentials are provided.
func NewClient(rawURL, username, password string, opts ...SessionOption) (*Client, error) {
	session, err := NewSession(rawURL, opts...)
	if err != nil {
		return nil, err
	}

	client := NewClientFromSession(session)

	if username != "" || password != "" {
		if err := session.Login(username, password, true); err != nil {
			_ = session.Close()
			return nil, err
		}
	}

	return client, nil
}

// NewClientFromSession initializes a Client using an already established Session.
func NewClientFromSession(s *Session) *Client {
	return &Client{
		Session: s,

		// APIs
		Net:          api.NewNet(s),
		Device:       api.NewDevice(s),
		Monitoring:   api.NewMonitoring(s),
		DialUp:       api.NewDialUp(s),
		SMS:          api.NewSMS(s),
		WLan:         api.NewWLan(s),
		User:         api.NewUser(s),
		Security:     api.NewSecurity(s),
		Dhcp:         api.NewDhcp(s),
		Pin:          api.NewPin(s),
		OnlineUpdate: api.NewOnlineUpdate(s),
		Ota:          api.NewOta(s),
		Pb:           api.NewPb(s),
		Redirection:  api.NewRedirection(s),
		SNtp:         api.NewSNtp(s),
		SdCard:       api.NewSdCard(s),
		Staticroute:  api.NewStaticroute(s),
		Statistic:    api.NewStatistic(s),
		Syslog:       api.NewSyslog(s),
		System:       api.NewSystem(s),
		Time:         api.NewTime(s),
		TimeRule:     api.NewTimeRule(s),
		UsbPrinter:   api.NewUsbPrinter(s),
		UsbStorage:   api.NewUsbStorage(s),
		Ussd:         api.NewUssd(s),
		VSim:         api.NewVSim(s),
		Voice:        api.NewVoice(s),
		Vpn:          api.NewVpn(s),
		WebServer:    api.NewWebServer(s),
		DDns:         api.NewDDns(s),
		Diagnosis:    api.NewDiagnosis(s),
		FileManager:  api.NewFileManager(s),
		Global:       api.NewGlobal(s),
		Host:         api.NewHost(s),
		Lan:          api.NewLan(s),
		Language:     api.NewLanguage(s),
		Led:          api.NewLed(s),
		Log:          api.NewLog(s),
		MLog:         api.NewMLog(s),
		Ntwk:         api.NewNtwk(s),
		App:          api.NewApp(s),
		Bluetooth:    api.NewBluetooth(s),
		Cradle:       api.NewCradle(s),
		Developer:    api.NewDeveloper(s),
		Cwmp:         api.NewCwmp(s),

		// Configs
		ConfigDevice:            config.NewDevice(s),
		ConfigDeviceInformation: config.NewDeviceInformation(s),
		ConfigDialUp:            config.NewDialUp(s),
		ConfigFastBoot:          config.NewFastBoot(s),
		ConfigFirewall:          config.NewFirewall(s),
		ConfigGlobal:            config.NewGlobal(s),
		ConfigIPv6:              config.NewIPv6(s),
		ConfigLan:               config.NewLan(s),
		ConfigNetwork:           config.NewNetwork(s),
		ConfigOta:               config.NewOta(s),
		ConfigPb:                config.NewPb(s),
		ConfigPcAssistant:       config.NewPcAssistant(s),
		ConfigPincode:           config.NewPincode(s),
		ConfigSms:               config.NewSms(s),
		ConfigSntp:              config.NewSntp(s),
		ConfigStatistic:         config.NewStatistic(s),
		ConfigStk:               config.NewStk(s),
		ConfigUPnp:              config.NewUPnp(s),
		ConfigUpdate:            config.NewUpdate(s),
		ConfigUssd:              config.NewUssd(s),
		ConfigVoice:             config.NewVoice(s),
		ConfigWebSd:             config.NewWebSd(s),
		ConfigWebUICfg:          config.NewWebUICfg(s),
		ConfigWifi:              config.NewWifi(s),

		// Usermanual
		UsermanualPublicSysResources: usermanual.NewPublicSysResources(s),
	}
}

// Close gracefully logs out and closes the HTTP connections.
func (c *Client) Close() error {
	_ = c.Session.Logout()
	return c.Session.Close()
}
