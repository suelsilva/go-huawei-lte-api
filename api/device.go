package api

type Device struct {
	ApiGroup
}

func NewDevice(s Session) *Device {
	return &Device{ApiGroup: NewApiGroup(s)}
}

func (d *Device) Information() (map[string]any, error) {
	return d.Session.Get("device/information", nil, "api")
}

func (d *Device) AutorunVersion() (map[string]any, error) {
	return d.Session.Get("device/autorun-version", nil, "api")
}

func (d *Device) DeviceFeatureSwitch() (map[string]any, error) {
	return d.Session.Get("device/device-feature-switch", nil, "api")
}

func (d *Device) BasicInformation() (map[string]any, error) {
	return d.Session.Get("device/basic_information", nil, "api")
}

func (d *Device) SetBasicInformation(restoreDefaultStatus bool) (string, error) {
	status := 0
	if restoreDefaultStatus {
		status = 1
	}
	payload := map[string]any{
		"restore_default_status": status,
	}
	return d.Session.PostSet("device/basic_information", payload, false, "api", false, false)
}

func (d *Device) Basicinformation() (map[string]any, error) {
	return d.Session.Get("device/basicinformation", nil, "api")
}

func (d *Device) USBTetheringSwitch() (map[string]any, error) {
	return d.Session.Get("device/usb-tethering-switch", nil, "api")
}

func (d *Device) BootTime() (map[string]any, error) {
	return d.Session.Get("device/boot_time", nil, "api")
}

// SetControl controls power state (1: Reboot, 2: Reset, 3: Backup Config, 4: Power Off).
func (d *Device) SetControl(control int) (string, error) {
	payload := map[string]any{
		"Control": control,
	}
	return d.Session.PostSet("device/control", payload, false, "api", false, false)
}

func (d *Device) Control(control int) (string, error) {
	return d.SetControl(control)
}

func (d *Device) Reboot() (string, error) {
	return d.SetControl(1)
}

func (d *Device) Signal() (map[string]any, error) {
	return d.Session.Get("device/signal", nil, "api")
}

func (d *Device) AntennaStatus() (map[string]any, error) {
	return d.Session.Get("device/antenna_status", nil, "api")
}

func (d *Device) GetAntennaSettings() (map[string]any, error) {
	return d.Session.Get("device/antenna_settings", nil, "api")
}

func (d *Device) SetAntennaSettings(antennaType int) (string, error) {
	payload := map[string]any{
		"antenna_type": antennaType,
	}
	return d.Session.PostSet("device/antenna_settings", payload, false, "api", false, false)
}

func (d *Device) AntennaType() (map[string]any, error) {
	return d.Session.Get("device/antenna_type", nil, "api")
}

func (d *Device) AntennaSetType() (map[string]any, error) {
	return d.Session.Get("device/antenna_set_type", nil, "api")
}

func (d *Device) LogSetting() (map[string]any, error) {
	return d.Session.Get("device/logsetting", nil, "api")
}

func (d *Device) LogPort() (map[string]any, error) {
	return d.Session.Get("device/logport", nil, "api")
}

func (d *Device) DataLock() (map[string]any, error) {
	return d.Session.Get("device/datalock", nil, "api")
}

func (d *Device) VendorName(lang string) (map[string]any, error) {
	if lang == "" {
		lang = "en_us"
	}
	payload := map[string]any{
		"language": lang,
	}
	return d.Session.PostGet("device/vendorname", payload, false, "api", false, false)
}

func (d *Device) Mode(mode int) (string, error) {
	payload := map[string]any{
		"mode": mode,
	}
	return d.Session.PostSet("device/mode", payload, false, "api", false, false)
}

func (d *Device) SetMode(mode int) (string, error) {
	return d.Mode(mode)
}

func (d *Device) CompressLogfile() (map[string]any, error) {
	return d.Session.Get("device/compresslogfile", nil, "api")
}
