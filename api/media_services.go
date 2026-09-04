package api

import (
	"time"
)

// ============================================================================
// PhoneBook (Pb), SDCard, Usb & Voice Services
// ============================================================================

type Pb struct {
	ApiGroup
}

func NewPb(s Session) *Pb {
	return &Pb{ApiGroup: NewApiGroup(s)}
}

func (p *Pb) GetPBMatch() (map[string]any, error) {
	return p.Session.Get("pb/pb-match", nil, "api")
}

func (p *Pb) GetPBList(pageIndex, readCount int) (map[string]any, error) {
	payload := map[string]any{
		"PageIndex": pageIndex,
		"ReadCount": readCount,
	}
	return p.Session.PostGet("pb/pb-list", payload, false, "api", false, false)
}

func (p *Pb) PBCount() (map[string]any, error) {
	return p.Session.Get("pb/pb-count", nil, "api")
}

func (p *Pb) GroupCount() (map[string]any, error) {
	return p.Session.Get("pb/group-count", nil, "api")
}

func (p *Pb) PBNew(contact map[string]any) (string, error) {
	return p.Session.PostSet("pb/pb-new", contact, false, "api", false, false)
}

func (p *Pb) PBDelete(index int) (string, error) {
	payload := map[string]any{"Index": index}
	return p.Session.PostSet("pb/pb-delete", payload, false, "api", false, false)
}

func (p *Pb) PBUpdate(contact map[string]any) (string, error) {
	return p.Session.PostSet("pb/pb-update", contact, false, "api", false, false)
}

func (p *Pb) ImportSIMContacts() (string, error) {
	return p.Session.PostSet("pb/import-sim-contacts", map[string]any{}, false, "api", false, false)
}

func (p *Pb) PBSync() (string, error) {
	return p.Session.PostSet("pb/pb-sync", map[string]any{}, false, "api", false, false)
}

func (p *Pb) PBGroupList() (map[string]any, error) {
	return p.Session.Get("pb/pb-group-list", nil, "api")
}

func (p *Pb) GroupDelete(groupID int) (string, error) {
	payload := map[string]any{"GroupID": groupID}
	return p.Session.PostSet("pb/group-delete", payload, false, "api", false, false)
}

func (p *Pb) GroupNew(nameStr string) (string, error) {
	payload := map[string]any{"GroupName": nameStr}
	return p.Session.PostSet("pb/group-new", payload, false, "api", false, false)
}

func (p *Pb) GroupList(page, readCount, sortType, ascending int) (map[string]any, error) {
	payload := map[string]any{
		"PageIndex": page,
		"ReadCount": readCount,
		"SortType":  sortType,
		"Ascending": ascending,
	}
	return p.Session.PostGet("pb/group-list", payload, false, "api", false, false)
}

type SdCard struct {
	ApiGroup
}

func NewSdCard(s Session) *SdCard {
	return &SdCard{ApiGroup: NewApiGroup(s)}
}

func (s *SdCard) DLNASetting() (map[string]any, error) {
	return s.Session.Get("sdcard/dlna-setting", nil, "api")
}

func (s *SdCard) SetDLNASetting(setting map[string]any) (string, error) {
	return s.Session.PostSet("sdcard/dlna-setting", setting, false, "api", false, false)
}

func (s *SdCard) SdCard() (map[string]any, error) {
	return s.Session.Get("sdcard/sdcard", nil, "api")
}

func (s *SdCard) SdCardSamba() (map[string]any, error) {
	return s.Session.Get("sdcard/sdcardsamba", nil, "api")
}

func (s *SdCard) SetSdCardSamba(samba map[string]any) (string, error) {
	return s.Session.PostSet("sdcard/sdcardsamba", samba, false, "api", false, false)
}

func (s *SdCard) SdCardShareFolders() (map[string]any, error) {
	return s.Session.Get("sdcard/sdcardsharefolders", nil, "api")
}

func (s *SdCard) SetSdCardShareFolders(folders map[string]any) (string, error) {
	return s.Session.PostSet("sdcard/sdcardsharefolders", folders, false, "api", false, false)
}

func (s *SdCard) CheckFileExist(path string) (map[string]any, error) {
	payload := map[string]any{"filepath": path}
	return s.Session.PostGet("sdcard/check-file-exist", payload, false, "api", false, false)
}

func (s *SdCard) FileAction(action map[string]any) (string, error) {
	return s.Session.PostSet("sdcard/file-action", action, false, "api", false, false)
}

func (s *SdCard) FileUploadResult() (map[string]any, error) {
	return s.Session.Get("sdcard/fileuploadresult", nil, "api")
}

func (s *SdCard) SdCardStatus() (map[string]any, error) {
	return s.Session.Get("sdcard/sdcardstatus", nil, "api")
}

func (s *SdCard) SdCardFormat() (string, error) {
	return s.Session.PostSet("sdcard/sdcardformat", map[string]any{"format": 1}, false, "api", false, false)
}

func (s *SdCard) SdCardCapacity() (map[string]any, error) {
	return s.Session.Get("sdcard/sdcapacity", nil, "api")
}

func (s *SdCard) SDCapacity() (map[string]any, error) {
	return s.SdCardCapacity()
}

func (s *SdCard) FileUpload() (map[string]any, error) {
	return s.Session.Get("sdcard/fileupload", nil, "api")
}

func (s *SdCard) PrinterList() (map[string]any, error) {
	return s.Session.Get("sdcard/printerlist", nil, "api")
}

func (s *SdCard) SDFile() (map[string]any, error) {
	return s.Session.Get("sdcard/sdfile", nil, "api")
}

func (s *SdCard) ShareAccount() (map[string]any, error) {
	return s.Session.Get("sdcard/share-account", nil, "api")
}

func (s *SdCard) CreateDir(name, currentPath string, created *time.Time) (string, error) {
	if currentPath == "" {
		currentPath = "/"
	}
	t := time.Now()
	if created != nil {
		t = *created
	}
	payload := map[string]any{
		"CurrentPath": currentPath,
		"FileName":    name,
		"Time": map[string]any{
			"Year":  t.Year(),
			"Month": int(t.Month()),
			"Day":   t.Day(),
			"Hour":  t.Hour(),
			"Min":   t.Minute(),
			"Sec":   t.Second(),
		},
	}
	return s.Session.PostSet("sdcard/createdir", payload, false, "api", false, false)
}

func (s *SdCard) DeleteFile(name, currentPath string) (string, error) {
	if currentPath == "" {
		currentPath = "/"
	}
	payload := map[string]any{
		"CurrentPath":    currentPath,
		"DeleteFileList": name,
	}
	return s.Session.PostSet("sdcard/deletefile", payload, false, "api", false, false)
}

type UsbPrinter struct {
	ApiGroup
}

func NewUsbPrinter(s Session) *UsbPrinter {
	return &UsbPrinter{ApiGroup: NewApiGroup(s)}
}

func (u *UsbPrinter) PrinterList() (map[string]any, error) {
	return u.Session.Get("usbprinter/printerlist", nil, "api")
}

type UsbStorage struct {
	ApiGroup
}

func NewUsbStorage(s Session) *UsbStorage {
	return &UsbStorage{ApiGroup: NewApiGroup(s)}
}

func (u *UsbStorage) FSStatus() (map[string]any, error) {
	return u.Session.Get("usbstorage/fsstatus", nil, "api")
}

func (u *UsbStorage) USBAccount() (map[string]any, error) {
	return u.Session.Get("usbstorage/usbaccount", nil, "api")
}

type Voice struct {
	ApiGroup
}

func NewVoice(s Session) *Voice {
	return &Voice{ApiGroup: NewApiGroup(s)}
}

func (v *Voice) FeatureSwitch() (map[string]any, error) {
	return v.Session.Get("voice/featureswitch", nil, "api")
}

func (v *Voice) SIPAccount() (map[string]any, error) {
	return v.Session.Get("voice/sipaccount", nil, "api")
}

func (v *Voice) SIPAdvance() (map[string]any, error) {
	return v.Session.Get("voice/sipadvance", nil, "api")
}

func (v *Voice) SIPServer() (map[string]any, error) {
	return v.Session.Get("voice/sipserver", nil, "api")
}

func (v *Voice) SpeedDial() (map[string]any, error) {
	return v.Session.Get("voice/speeddial", nil, "api")
}

func (v *Voice) VoiceAdvance() (map[string]any, error) {
	return v.Session.Get("voice/voiceadvance", nil, "api")
}

func (v *Voice) FunctionCode() (map[string]any, error) {
	return v.Session.Get("voice/functioncode", nil, "api")
}

func (v *Voice) SetSIPAccount(account map[string]any) (string, error) {
	return v.Session.PostSet("voice/sipaccount", account, false, "api", false, false)
}

func (v *Voice) SetSIPServer(server map[string]any) (string, error) {
	return v.Session.PostSet("voice/sipserver", server, false, "api", false, false)
}

func (v *Voice) SetSpeedDial(dial map[string]any) (string, error) {
	return v.Session.PostSet("voice/speeddial", dial, false, "api", false, false)
}

func (v *Voice) Codec() (map[string]any, error) {
	return v.Session.Get("voice/codec", nil, "api")
}

func (v *Voice) VoiceBusy() (map[string]any, error) {
	return v.Session.Get("voice/voicebusy", nil, "api")
}

func (v *Voice) VoiperStatus() (map[string]any, error) {
	return v.Session.Get("voice/voiperstatus", nil, "api")
}

func (v *Voice) VoLTE() (map[string]any, error) {
	return v.Session.Get("voice/volte", nil, "api")
}

type Ussd struct {
	ApiGroup
}

func NewUssd(s Session) *Ussd {
	return &Ussd{ApiGroup: NewApiGroup(s)}
}

func (u *Ussd) Status() (map[string]any, error) {
	return u.Session.Get("ussd/status", nil, "api")
}

func (u *Ussd) Get() (map[string]any, error) {
	return u.Session.Get("ussd/get", nil, "api")
}

func (u *Ussd) Send(content string) (string, error) {
	payload := map[string]any{
		"content": content,
		"codeType": "CodeTypeUTF-8",
		"timeout": 15,
	}
	return u.Session.PostSet("ussd/send", payload, false, "api", false, false)
}

type FileManager struct {
	ApiGroup
}

func NewFileManager(s Session) *FileManager {
	return &FileManager{ApiGroup: NewApiGroup(s)}
}

func (f *FileManager) Upload(files map[string][]byte, data map[string]string) (string, error) {
	return f.Session.PostFile("filemanager/upload", files, data, "api")
}
