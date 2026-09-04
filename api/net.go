package api

import (
	"fmt"
)

type Net struct {
	ApiGroup
}

func NewNet(s Session) *Net {
	return &Net{ApiGroup: NewApiGroup(s)}
}

func (n *Net) CurrentPLMN() (map[string]any, error) {
	return n.Session.Get("net/current-plmn", nil, "api")
}

func (n *Net) NetMode() (map[string]any, error) {
	return n.Session.Get("net/net-mode", nil, "api")
}

func (n *Net) SetNetMode(lteBand int64, networkBand int, networkMode string) (string, error) {
	payload := map[string]any{
		"NetworkMode": networkMode,
		"NetworkBand": fmt.Sprintf("%x", networkBand),
		"LTEBand":     fmt.Sprintf("%x", lteBand),
	}
	return n.Session.PostSet("net/net-mode", payload, false, "api", false, false)
}

func (n *Net) Network() (map[string]any, error) {
	return n.Session.Get("net/network", nil, "api")
}

func (n *Net) SetNetwork(networkMode, networkBand string) (string, error) {
	payload := map[string]any{
		"NetworkMode": networkMode,
		"NetworkBand": networkBand,
	}
	return n.Session.PostSet("net/network", payload, false, "api", false, false)
}

func (n *Net) Register() (map[string]any, error) {
	return n.Session.Get("net/register", nil, "api")
}

// SetRegister sets network selection. Mode "1" for manual, "0" for auto.
// plmn is the numeric operator code (e.g. "72405"). rat is "7" for 4G, "2" for 3G, "0" for 2G.
func (n *Net) SetRegister(mode, plmn, rat string) (string, error) {
	payload := map[string]any{
		"Mode": mode,
		"Plmn": plmn,
		"Rat":  rat,
	}
	return n.Session.PostSet("net/register", payload, false, "api", false, false)
}

func (n *Net) NetModeList() (map[string]any, error) {
	return n.Session.Get("net/net-mode-list", nil, "api")
}

func (n *Net) PLMNList() (map[string]any, error) {
	return n.Session.Get("net/plmn-list", nil, "api")
}

func (n *Net) NetFeatureSwitch() (map[string]any, error) {
	return n.Session.Get("net/net-feature-switch", nil, "api")
}

func (n *Net) CellInfo() (map[string]any, error) {
	return n.Session.Get("net/cell-info", nil, "api")
}

func (n *Net) CSPSState() (map[string]any, error) {
	return n.Session.Get("net/csps_state", nil, "api")
}

func (n *Net) Reconnect() (string, error) {
	payload := map[string]any{
		"ReconnectAction": 1,
	}
	return n.Session.PostSet("net/reconnect", payload, false, "api", false, false)
}
