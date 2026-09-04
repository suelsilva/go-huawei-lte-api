package api

// ============================================================================
// PIN & WebServer Services
// ============================================================================

type Pin struct {
	ApiGroup
}

func NewPin(s Session) *Pin {
	return &Pin{ApiGroup: NewApiGroup(s)}
}

func (p *Pin) Status() (map[string]any, error) {
	return p.Session.Get("pin/status", nil, "api")
}

func (p *Pin) SimLock() (map[string]any, error) {
	return p.Session.Get("pin/simlock", nil, "api")
}

func (p *Pin) SavePIN(pin string) (string, error) {
	payload := map[string]any{"CurrentPin": pin}
	return p.Session.PostSet("pin/save-pin", payload, false, "api", false, false)
}

func (p *Pin) Operate(operateType int, currentPin, newPin, puk string) (string, error) {
	payload := map[string]any{
		"OperateType": operateType,
		"CurrentPin":  currentPin,
		"NewPin":      newPin,
		"PukCode":     puk,
	}
	return p.Session.PostSet("pin/operate", payload, false, "api", false, false)
}

type WebServer struct {
	ApiGroup
}

func NewWebServer(s Session) *WebServer {
	return &WebServer{ApiGroup: NewApiGroup(s)}
}

func (w *WebServer) PublicKey() (map[string]any, error) {
	return w.Session.Get("webserver/publickey", nil, "api")
}

func (w *WebServer) Token() (map[string]any, error) {
	return w.Session.Get("webserver/token", nil, "api")
}

func (w *WebServer) WhiteListSwitch() (map[string]any, error) {
	return w.Session.Get("webserver/white_list_switch", nil, "api")
}

func (w *WebServer) SesTokInfo() (map[string]any, error) {
	return w.Session.Get("webserver/SesTokInfo", nil, "api")
}

// ============================================================================
// OnlineUpdate & OTA Services
// ============================================================================

type OnlineUpdate struct {
	ApiGroup
}

func NewOnlineUpdate(s Session) *OnlineUpdate {
	return &OnlineUpdate{ApiGroup: NewApiGroup(s)}
}

func (o *OnlineUpdate) CheckNewVersion() (map[string]any, error) {
	return o.Session.Get("online-update/check-new-version", nil, "api")
}

func (o *OnlineUpdate) SetCheckNewVersion() (string, error) {
	return o.Session.PostSet("online-update/check-new-version", map[string]any{}, false, "api", false, false)
}

func (o *OnlineUpdate) Status() (map[string]any, error) {
	return o.Session.Get("online-update/status", nil, "api")
}

func (o *OnlineUpdate) URLList() (map[string]any, error) {
	return o.Session.Get("online-update/url-list", nil, "api")
}

func (o *OnlineUpdate) AckNewVersion() (map[string]any, error) {
	return o.Session.Get("online-update/ack-newversion", nil, "api")
}

func (o *OnlineUpdate) SetAckNewVersion(ack int) (string, error) {
	payload := map[string]any{"userAckNewVersion": ack}
	return o.Session.PostSet("online-update/ack-newversion", payload, false, "api", false, false)
}

func (o *OnlineUpdate) CancelDownload() (string, error) {
	return o.Session.PostSet("online-update/cancel-downloading", map[string]any{}, false, "api", false, false)
}

func (o *OnlineUpdate) CancelDownloading() (map[string]any, error) {
	return o.Session.Get("online-update/cancel-downloading", nil, "api")
}

func (o *OnlineUpdate) SetCancelDownloading() (string, error) {
	return o.Session.PostSet("online-update/cancel-downloading", map[string]any{}, false, "api", false, false)
}

func (o *OnlineUpdate) RedirectCancel() (map[string]any, error) {
	return o.Session.Get("online-update/redirect_cancel", nil, "api")
}

func (o *OnlineUpdate) UpgradeMessageBox() (map[string]any, error) {
	return o.Session.Get("online-update/upgrade-messagebox", nil, "api")
}

func (o *OnlineUpdate) SetUpgradeMessageBox(messageBox int) (string, error) {
	payload := map[string]any{"messagebox": messageBox}
	return o.Session.PostSet("online-update/upgrade-messagebox", payload, false, "api", false, false)
}

func (o *OnlineUpdate) Configuration() (map[string]any, error) {
	return o.Session.Get("online-update/configuration", nil, "api")
}

func (o *OnlineUpdate) AutoUpdateConfig() (map[string]any, error) {
	return o.Session.Get("online-update/autoupdate-config", nil, "api")
}

func (o *OnlineUpdate) SetAutoUpdateConfig(config map[string]any) (string, error) {
	return o.Session.PostSet("online-update/autoupdate-config", config, false, "api", false, false)
}

func (o *OnlineUpdate) ManualUpdate() (map[string]any, error) {
	return o.Session.Get("online-update/manual-update", nil, "api")
}

func (o *OnlineUpdate) SetManualUpdate() (string, error) {
	return o.Session.PostSet("online-update/manual-update", map[string]any{}, false, "api", false, false)
}

type Ota struct {
	ApiGroup
}

func NewOta(s Session) *Ota {
	return &Ota{ApiGroup: NewApiGroup(s)}
}

func (o *Ota) Status() (map[string]any, error) {
	return o.Session.Get("ota/status", nil, "api")
}

// ============================================================================
// System, LED, Log, Time & Developer Services
// ============================================================================

type System struct {
	ApiGroup
}

func NewSystem(s Session) *System {
	return &System{ApiGroup: NewApiGroup(s)}
}

func (s *System) DevCapacity() (map[string]any, error) {
	return s.Session.Get("system/devcapacity", nil, "api")
}

func (s *System) DeviceInfo() (map[string]any, error) {
	return s.Session.Get("system/deviceinfo", nil, "api")
}

func (s *System) DeviceInfoEx() (map[string]any, error) {
	return s.Session.Get("system/deviceinfoex", nil, "api")
}

func (s *System) OnlineUpgrade() (map[string]any, error) {
	return s.Session.Get("system/onlineupg", nil, "api")
}

func (s *System) OnlineUpg() (map[string]any, error) {
	return s.OnlineUpgrade()
}

func (s *System) OnlineState() (map[string]any, error) {
	return s.Session.Get("system/onlinestate", nil, "api")
}

func (s *System) Time() (map[string]any, error) {
	return s.Session.Get("system/time", nil, "api")
}

func (s *System) HostInfo() (map[string]any, error) {
	return s.Session.Get("system/HostInfo", nil, "api")
}

type Led struct {
	ApiGroup
}

func NewLed(s Session) *Led {
	return &Led{ApiGroup: NewApiGroup(s)}
}

func (l *Led) NightMode() (map[string]any, error) {
	return l.Session.Get("led/nightmode", nil, "api")
}

func (l *Led) AppCtrlLED(ctrl int) (string, error) {
	payload := map[string]any{"led_status": ctrl}
	return l.Session.PostSet("led/app-ctrl-led", payload, false, "api", false, false)
}

type Log struct {
	ApiGroup
}

func NewLog(s Session) *Log {
	return &Log{ApiGroup: NewApiGroup(s)}
}

func (l *Log) LogInfo() (map[string]any, error) {
	return l.Session.Get("log/loginfo", nil, "api")
}

type MLog struct {
	ApiGroup
}

func NewMLog(s Session) *MLog {
	return &MLog{ApiGroup: NewApiGroup(s)}
}

func (m *MLog) MobileLogger() (map[string]any, error) {
	return m.Session.Get("mlog/mobile-logger", nil, "api")
}

type Syslog struct {
	ApiGroup
}

func NewSyslog(s Session) *Syslog {
	return &Syslog{ApiGroup: NewApiGroup(s)}
}

func (s *Syslog) QueryLog() (map[string]any, error) {
	return s.Session.Get("syslog/querylog", nil, "api")
}

func (s *Syslog) Clear() (string, error) {
	return s.Session.PostSet("syslog/clear", map[string]any{}, false, "api", false, false)
}

type Time struct {
	ApiGroup
}

func NewTime(s Session) *Time {
	return &Time{ApiGroup: NewApiGroup(s)}
}

func (t *Time) Timeout() (map[string]any, error) {
	return t.Session.Get("time/timeout", nil, "api")
}

type TimeRule struct {
	ApiGroup
}

func NewTimeRule(s Session) *TimeRule {
	return &TimeRule{ApiGroup: NewApiGroup(s)}
}

func (t *TimeRule) TimeRule() (map[string]any, error) {
	return t.Session.Get("timerule/timerule", nil, "api")
}

type Developer struct {
	ApiGroup
}

func NewDeveloper(s Session) *Developer {
	return &Developer{ApiGroup: NewApiGroup(s)}
}

func (d *Developer) DeveloperModeFeatureSwitch() (map[string]any, error) {
	return d.Session.Get("developer/developermode_featureswitch", nil, "api")
}

func (d *Developer) ATPortStatus() (map[string]any, error) {
	return d.Session.Get("developer/atport_status", nil, "api")
}

type Language struct {
	ApiGroup
}

func NewLanguage(s Session) *Language {
	return &Language{ApiGroup: NewApiGroup(s)}
}

func (l *Language) CurrentLanguage() (map[string]any, error) {
	return l.Session.Get("language/current-language", nil, "api")
}

func (l *Language) SetCurrentLanguage(lang string) (string, error) {
	payload := map[string]any{"current_language": lang}
	return l.Session.PostSet("language/current-language", payload, false, "api", false, false)
}

type Global struct {
	ApiGroup
}

func NewGlobal(s Session) *Global {
	return &Global{ApiGroup: NewApiGroup(s)}
}

func (g *Global) ModuleSwitch() (map[string]any, error) {
	return g.Session.Get("global/module-switch", nil, "api")
}

func (g *Global) StorageGetItem() (map[string]any, error) {
	return g.Session.Get("global/storage-getitem", nil, "api")
}

func (g *Global) CustomMenuURL() (map[string]any, error) {
	return g.Session.Get("global/custommenu-url", nil, "api")
}

type Redirection struct {
	ApiGroup
}

func NewRedirection(s Session) *Redirection {
	return &Redirection{ApiGroup: NewApiGroup(s)}
}

func (r *Redirection) Homepage() (map[string]any, error) {
	return r.Session.Get("redirection/homepage", nil, "api")
}

type Statistic struct {
	ApiGroup
}

func NewStatistic(s Session) *Statistic {
	return &Statistic{ApiGroup: NewApiGroup(s)}
}

func (s *Statistic) FeatureRoamStatistic() (map[string]any, error) {
	return s.Session.Get("statistic/feature-roam-statistic", nil, "api")
}

type Cradle struct {
	ApiGroup
}

func NewCradle(s Session) *Cradle {
	return &Cradle{ApiGroup: NewApiGroup(s)}
}

func (c *Cradle) StatusInfo() (map[string]any, error) {
	return c.Session.Get("cradle/status-info", nil, "api")
}

func (c *Cradle) FeatureSwitch() (map[string]any, error) {
	return c.Session.Get("cradle/feature-switch", nil, "api")
}

func (c *Cradle) BasicInfo() (map[string]any, error) {
	return c.Session.Get("cradle/basic-info", nil, "api")
}

func (c *Cradle) FactoryMAC() (map[string]any, error) {
	return c.Session.Get("cradle/factory-mac", nil, "api")
}

func (c *Cradle) MACInfo() (map[string]any, error) {
	return c.Session.Get("cradle/mac-info", nil, "api")
}

type Bluetooth struct {
	ApiGroup
}

func NewBluetooth(s Session) *Bluetooth {
	return &Bluetooth{ApiGroup: NewApiGroup(s)}
}

func (b *Bluetooth) Settings() (map[string]any, error) {
	return b.Session.Get("bluetooth/settings", nil, "api")
}

func (b *Bluetooth) Scan() (map[string]any, error) {
	return b.Session.Get("bluetooth/scan", nil, "api")
}

type Cwmp struct {
	ApiGroup
}

func NewCwmp(s Session) *Cwmp {
	return &Cwmp{ApiGroup: NewApiGroup(s)}
}

func (c *Cwmp) BasicInfo() (map[string]any, error) {
	return c.Session.Get("cwmp/basic-info", nil, "api")
}

type App struct {
	ApiGroup
}

func NewApp(s Session) *App {
	return &App{ApiGroup: NewApiGroup(s)}
}

func (a *App) OperatorInfo() (map[string]any, error) {
	return a.Session.Get("app/operatorinfo", nil, "api")
}

func (a *App) PrivacyPolicy() (map[string]any, error) {
	return a.Session.Get("app/privacypolicy", nil, "api")
}

func (a *App) AcceptPrivacyPolicy() (string, error) {
	payload := map[string]any{"accept": 1}
	return a.Session.PostSet("app/accept-privacypolicy", payload, false, "api", false, false)
}
