package api

type Monitoring struct {
	ApiGroup
}

func NewMonitoring(s Session) *Monitoring {
	return &Monitoring{ApiGroup: NewApiGroup(s)}
}

func (m *Monitoring) ConvergedStatus() (map[string]any, error) {
	return m.Session.Get("monitoring/converged-status", nil, "api")
}

func (m *Monitoring) Status() (map[string]any, error) {
	return m.Session.Get("monitoring/status", nil, "api")
}

func (m *Monitoring) CheckNotifications() (map[string]any, error) {
	return m.Session.Get("monitoring/check-notifications", nil, "api")
}

func (m *Monitoring) TrafficStatistics() (map[string]any, error) {
	return m.Session.Get("monitoring/traffic-statistics", nil, "api")
}

func (m *Monitoring) StartDate() (map[string]any, error) {
	return m.Session.Get("monitoring/start_date", nil, "api")
}

func (m *Monitoring) SetStartDate(startDate int) (string, error) {
	payload := map[string]any{
		"start_date": startDate,
	}
	return m.Session.PostSet("monitoring/start_date", payload, false, "api", false, false)
}

func (m *Monitoring) MonthStatistics() (map[string]any, error) {
	return m.Session.Get("monitoring/month_statistics", nil, "api")
}

func (m *Monitoring) MonthThreshold() (map[string]any, error) {
	return m.Session.Get("monitoring/month_threshold", nil, "api")
}

func (m *Monitoring) SetMonthThreshold(monthThreshold string) (string, error) {
	payload := map[string]any{
		"month_threshold": monthThreshold,
	}
	return m.Session.PostSet("monitoring/month_threshold", payload, false, "api", false, false)
}

func (m *Monitoring) SetClearTraffic(clear bool) (string, error) {
	val := 0
	if clear {
		val = 1
	}
	payload := map[string]any{
		"ClearTraffic": val,
	}
	return m.Session.PostSet("monitoring/clear-traffic", payload, false, "api", false, false)
}

func (m *Monitoring) ClearTraffic() (string, error) {
	return m.SetClearTraffic(true)
}

func (m *Monitoring) TrafficAlert() (map[string]any, error) {
	return m.Session.Get("monitoring/traffic-alert", nil, "api")
}

func (m *Monitoring) TrafficAlertState() (map[string]any, error) {
	return m.Session.Get("monitoring/traffic-alert-state", nil, "api")
}

func (m *Monitoring) TrafficThresholdInterval() (map[string]any, error) {
	return m.Session.Get("monitoring/traffic_threshold_interval", nil, "api")
}

func (m *Monitoring) DailyDataLimit() (map[string]any, error) {
	return m.Session.Get("monitoring/daily-data-limit", nil, "api")
}

func (m *Monitoring) MonthStatisticsWLan() (map[string]any, error) {
	return m.Session.Get("monitoring/month_statistics_wlan", nil, "api")
}

func (m *Monitoring) StartDateWLan() (map[string]any, error) {
	return m.Session.Get("monitoring/start_date_wlan", nil, "api")
}

func (m *Monitoring) SetStartDateWLan(startDay int, dataLimit string, monthThreshold int) (string, error) {
	payload := map[string]any{
		"StartDay":       startDay,
		"DataLimit":      dataLimit,
		"MonthThreshold": monthThreshold,
		"SettingEnable":  1,
	}
	return m.Session.PostSet("monitoring/start_date_wlan", payload, false, "api", false, false)
}

func (m *Monitoring) StatisticFeatureSwitch() (map[string]any, error) {
	return m.Session.Get("monitoring/statistic-feature-switch", nil, "api")
}

func (m *Monitoring) WiFiMonthSetting() (map[string]any, error) {
	return m.Session.Get("monitoring/wifi-month-setting", nil, "api")
}

func (m *Monitoring) OneKeyDiag() (map[string]any, error) {
	return m.Session.Get("monitoring/onekey_diag", nil, "api")
}
