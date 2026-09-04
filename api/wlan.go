package api

import (
	"fmt"
)

type WLan struct {
	ApiGroup
}

func NewWLan(s Session) *WLan {
	return &WLan{ApiGroup: NewApiGroup(s)}
}

func (w *WLan) WiFiFeatureSwitch() (map[string]any, error) {
	return w.Session.Get("wlan/wifi-feature-switch", nil, "api")
}

func (w *WLan) StationInformation() (map[string]any, error) {
	return w.Session.Get("wlan/station-information", nil, "api")
}

func (w *WLan) BasicSettings() (map[string]any, error) {
	return w.Session.Get("wlan/basic-settings", nil, "api")
}

func (w *WLan) SecuritySettings() (map[string]any, error) {
	return w.Session.Get("wlan/security-settings", nil, "api")
}

func (w *WLan) MultiBasicSettings() (map[string]any, error) {
	return w.Session.Get("wlan/multi-basic-settings", nil, "api")
}

func (w *WLan) MultiSecuritySettings() (map[string]any, error) {
	return w.Session.Get("wlan/multi-security-settings", nil, "api")
}

func (w *WLan) MultiSecuritySettingsEx() (map[string]any, error) {
	return w.Session.Get("wlan/multi-security-settings-ex", nil, "api")
}

func (w *WLan) SetMultiSecuritySettingsEx(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/multi-security-settings-ex", settings, false, "api", false, false)
}

func (w *WLan) HostList() (map[string]any, error) {
	return w.Session.Get("wlan/host-list", nil, "api")
}

func (w *WLan) WPS() (map[string]any, error) {
	return w.Session.Get("wlan/wps", nil, "api")
}

func (w *WLan) WPSPBC() (map[string]any, error) {
	return w.Session.Get("wlan/wps-pbc", nil, "api")
}

func (w *WLan) SetWPSPBC(wpsPbc int) (string, error) {
	payload := map[string]any{
		"wlan_wps_pbc": wpsPbc,
	}
	return w.Session.PostSet("wlan/wps-pbc", payload, false, "api", false, false)
}

func (w *WLan) WPSPIN() (map[string]any, error) {
	return w.Session.Get("wlan/wps-pin", nil, "api")
}

func (w *WLan) SetWPSPIN(wpsPin string) (string, error) {
	payload := map[string]any{
		"wlan_wps_pin": wpsPin,
	}
	return w.Session.PostSet("wlan/wps-pin", payload, false, "api", false, false)
}

func (w *WLan) WPSAppPBC() (map[string]any, error) {
	return w.Session.Get("wlan/wps-app-pbc", nil, "api")
}

func (w *WLan) WPSPBCSwitch() (map[string]any, error) {
	return w.Session.Get("wlan/wps-pbc-switch", nil, "api")
}

func (w *WLan) WLanFeatureSwitch() (map[string]any, error) {
	return w.Session.Get("wlan/wlan-feature-switch", nil, "api")
}

func (w *WLan) SetBasicSettings(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/basic-settings", settings, false, "api", false, false)
}

func (w *WLan) SetSecuritySettings(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/security-settings", settings, false, "api", false, false)
}

func (w *WLan) SetMultiBasicSettings(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/multi-basic-settings", settings, false, "api", false, false)
}

func (w *WLan) SetMultiSecuritySettings(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/multi-security-settings", settings, false, "api", false, false)
}

func (w *WLan) OLEDShowPassword() (map[string]any, error) {
	return w.Session.Get("wlan/oled-show-password", nil, "api")
}

func (w *WLan) SetOLEDShowPassword(show bool) (string, error) {
	val := 0
	if show {
		val = 1
	}
	payload := map[string]any{
		"showpassword": val,
	}
	return w.Session.PostSet("wlan/oled-show-password", payload, false, "api", false, false)
}

func (w *WLan) WLanStatus() (map[string]any, error) {
	return w.Session.Get("wlan/wlan-status", nil, "api")
}

func (w *WLan) MultiMACFilterSettings() (map[string]any, error) {
	return w.Session.Get("wlan/multi-macfilter-settings", nil, "api")
}

func (w *WLan) SetMultiMACFilterSettings(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/multi-macfilter-settings", settings, false, "api", false, false)
}

func (w *WLan) MultiMACFilterSettingsEx() (map[string]any, error) {
	return w.Session.Get("wlan/multi-macfilter-settings-ex", nil, "api")
}

func (w *WLan) SetMultiMACFilterSettingsEx(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/multi-macfilter-settings-ex", settings, false, "api", false, false)
}

func (w *WLan) MACFilterInfo() (map[string]any, error) {
	return w.Session.Get("wlan/mac-filter-info", nil, "api")
}

func (w *WLan) SetMACFilterInfo(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/mac-filter-info", settings, false, "api", false, false)
}

func (w *WLan) HandoverSetting() (map[string]any, error) {
	return w.Session.Get("wlan/handover-setting", nil, "api")
}

func (w *WLan) SetHandoverSetting(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/handover-setting", settings, false, "api", false, false)
}

func (w *WLan) WiFiChannel() (map[string]any, error) {
	return w.Session.Get("wlan/wifi-channel", nil, "api")
}

func (w *WLan) SetWiFiChannel(channel int) (string, error) {
	payload := map[string]any{
		"WifiChannel": channel,
	}
	return w.Session.PostSet("wlan/wifi-channel", payload, false, "api", false, false)
}

func (w *WLan) StatusSwitchSettings() (map[string]any, error) {
	return w.Session.Get("wlan/status-switch-settings", nil, "api")
}

func (w *WLan) SetStatusSwitchSettings(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/status-switch-settings", settings, false, "api", false, false)
}

func (w *WLan) SecondWiFiBasicSettings() (map[string]any, error) {
	return w.Session.Get("wlan/second-wifi-basic-settings", nil, "api")
}

func (w *WLan) SetSecondWiFiBasicSettings(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/second-wifi-basic-settings", settings, false, "api", false, false)
}

func (w *WLan) SecondWiFiSecuritySettings() (map[string]any, error) {
	return w.Session.Get("wlan/second-wifi-security-settings", nil, "api")
}

func (w *WLan) SetSecondWiFiSecuritySettings(settings map[string]any) (string, error) {
	return w.Session.PostSet("wlan/second-wifi-security-settings", settings, false, "api", false, false)
}

func (w *WLan) CurrentStatus() (map[string]any, error) {
	return w.Session.Get("wlan/current-status", nil, "api")
}

func (w *WLan) ChannelAutoMatchHardware() (map[string]any, error) {
	return w.Session.Get("wlan/channel-auto-match-hardware", nil, "api")
}

func (w *WLan) WiFiScan() (map[string]any, error) {
	return w.Session.Get("wlan/wifiscan", nil, "api")
}

func (w *WLan) SecondWiFiScan() (map[string]any, error) {
	return w.Session.Get("wlan/second-wifi-scan", nil, "api")
}

func (w *WLan) MACFilter() (map[string]any, error) {
	return w.Session.Get("wlan/mac-filter", nil, "api")
}

func (w *WLan) SetMACFilter(hostname, mac string) (string, error) {
	payload := map[string]any{
		"wifihostname":      hostname,
		"WifiMacFilterMac": mac,
	}
	return w.Session.PostSet("wlan/mac-filter", payload, false, "api", false, false)
}

func (w *WLan) MultiSwitchSettings() (map[string]any, error) {
	return w.Session.Get("wlan/multi-switch-settings", nil, "api")
}

func (w *WLan) WLanGuideSettings() (map[string]any, error) {
	return w.Session.Get("wlan/wlan-guide-settings", nil, "api")
}

func (w *WLan) SetWLanGuideSettings(ssid, wpaPsk, currentPassword, newPassword string) (string, error) {
	guide, err := w.WLanGuideSettings()
	if err != nil {
		return "", err
	}
	newSSID := map[string]any{"Index": "0"}
	if ssids, ok := guide["Ssids"].(map[string]any); ok {
		if ssidList, ok := ssids["Ssid"].([]any); ok && len(ssidList) > 0 {
			if first, ok := ssidList[0].(map[string]any); ok {
				newSSID = first
			}
		} else if first, ok := ssids["Ssid"].(map[string]any); ok {
			newSSID = first
		}
	}
	newSSID["WifiSsid"] = ssid
	newSSID["WifiWpapsk"] = wpaPsk

	data := map[string]any{
		"Ssids": map[string]any{
			"Ssid": []any{newSSID},
		},
		"rebootInfo": map[string]any{
			"isReboot": 0,
		},
		"accountInfo": map[string]any{
			"currentpassword": currentPassword,
			"newpassword":     newPassword,
			"confirmpwd":      newPassword,
		},
	}
	return w.Session.PostSet("wlan/wlan-guide-settings", data, true, "api", false, false)
}

func (w *WLan) WPSAppIn() (map[string]any, error) {
	return w.Session.Get("wlan/wps-appin", nil, "api")
}

func (w *WLan) SetWPSAppIn(wpsAppInType int, wpsAppIn string) (string, error) {
	payload := map[string]any{
		"wpsappintype": wpsAppInType,
		"wpsappin":     wpsAppIn,
	}
	return w.Session.PostSet("wlan/wps-appin", payload, false, "api", false, false)
}

func (w *WLan) WPSSwitch() (map[string]any, error) {
	return w.Session.Get("wlan/wps-switch", nil, "api")
}

func (w *WLan) SetWPSSwitch(appInEnable int) (string, error) {
	payload := map[string]any{
		"appinenable": appInEnable,
	}
	return w.Session.PostSet("wlan/wps-switch", payload, false, "api", false, false)
}

func (w *WLan) WiFiFrequence() (map[string]any, error) {
	return w.Session.Get("wlan/wififrequence", nil, "api")
}

func (w *WLan) WiFiProfile() (map[string]any, error) {
	return w.Session.Get("wlan/wifiprofile", nil, "api")
}

func (w *WLan) WiFiScanResult() (map[string]any, error) {
	return w.Session.Get("wlan/wifiscanresult", nil, "api")
}

func (w *WLan) WLanDBHO() (map[string]any, error) {
	return w.Session.Get("wlan/wlandbho", nil, "api")
}

func (w *WLan) WLanIntelligent() (map[string]any, error) {
	return w.Session.Get("wlan/wlanintelligent", nil, "api")
}

func (w *WLan) GuestTimeSetting() (map[string]any, error) {
	return w.Session.Get("wlan/guesttime-setting", nil, "api")
}

func (w *WLan) FilterMACAddresses(macList, hostnameList []string, ssidIndex, filterStatus string) (string, error) {
	if len(macList) != len(hostnameList) {
		return "", fmt.Errorf("number of MAC addresses and hostnames must be the same")
	}
	if ssidIndex == "" {
		ssidIndex = "0"
	}
	if filterStatus == "" {
		filterStatus = "2" // default blacklist
	}
	client := map[string]any{
		"Index":               ssidIndex,
		"WifiMacFilterStatus": filterStatus,
	}
	for i := range macList {
		client[fmt.Sprintf("WifiMacFilterMac%d", i)] = macList[i]
		client[fmt.Sprintf("wifihostname%d", i)] = hostnameList[i]
	}
	return w.SetMultiMACFilterSettings(map[string]any{
		"Ssids": map[string]any{
			"Ssid": []any{client},
		},
	})
}

func (w *WLan) GetFilterStatus() (map[string]any, error) {
	resp, err := w.MultiMACFilterSettingsEx()
	if err != nil {
		return nil, err
	}
	enabled := resp["enable"] == "1"
	status := "2"
	if s, ok := resp["wifimacfilterstatus"].(string); ok && s != "" {
		status = s
	}
	mode := "blacklist"
	if status == "1" {
		mode = "whitelist"
	}
	return map[string]any{
		"enabled": enabled,
		"mode":    mode,
	}, nil
}

func (w *WLan) GetFilteredDevices() ([]map[string]any, error) {
	resp, err := w.MultiMACFilterSettingsEx()
	if err != nil {
		return nil, err
	}
	var results []map[string]any
	ssids, ok := resp["Ssids"].(map[string]any)
	if !ok {
		return results, nil
	}
	rawSsidList, ok := ssids["Ssid"]
	if !ok {
		return results, nil
	}
	var ssidList []any
	switch s := rawSsidList.(type) {
	case []any:
		ssidList = s
	case map[string]any:
		ssidList = []any{s}
	}
	for _, item := range ssidList {
		ssidMap, ok := item.(map[string]any)
		if !ok {
			continue
		}
		idx, _ := ssidMap["Index"].(string)
		results = append(results, map[string]any{
			"ssid_index":  idx,
			"filter_type": "filter_info",
			"data":        ssidMap,
		})
	}
	return results, nil
}

func (w *WLan) WiFiNetworkSwitch(enable bool) (string, error) {
	basic, err := w.MultiBasicSettings()
	if err != nil {
		return "", err
	}
	val := "0"
	if enable {
		val = "1"
	}
	if ssids, ok := basic["Ssids"].(map[string]any); ok {
		if rawSsid, ok := ssids["Ssid"]; ok {
			var list []any
			if l, ok := rawSsid.([]any); ok {
				list = l
			} else if m, ok := rawSsid.(map[string]any); ok {
				list = []any{m}
			}
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					m["WifiEnable"] = val
				}
			}
			return w.SetMultiBasicSettings(basic)
		}
	}
	return "", fmt.Errorf("no ssid settings found")
}

func (w *WLan) WiFiGuestNetworkSwitch(enable bool) (string, error) {
	return w.WiFiNetworkSwitch(enable)
}

func (w *WLan) FindWLanSettings(criteria map[string]any) ([]map[string]any, error) {
	basic, err := w.MultiBasicSettings()
	if err != nil {
		return nil, err
	}
	var results []map[string]any
	if ssids, ok := basic["Ssids"].(map[string]any); ok {
		if rawSsid, ok := ssids["Ssid"]; ok {
			var list []any
			if l, ok := rawSsid.([]any); ok {
				list = l
			} else if m, ok := rawSsid.(map[string]any); ok {
				list = []any{m}
			}
			for _, item := range list {
				if m, ok := item.(map[string]any); ok {
					match := true
					for k, v := range criteria {
						if m[k] != v {
							match = false
							break
						}
					}
					if match {
						results = append(results, m)
					}
				}
			}
		}
	}
	return results, nil
}

func (w *WLan) SaveWLanSettings(settings []map[string]any) (string, error) {
	var anyList []any
	for _, s := range settings {
		anyList = append(anyList, s)
	}
	return w.SetMultiBasicSettings(map[string]any{
		"Ssids": map[string]any{
			"Ssid": anyList,
		},
	})
}
