package api

import (
	"strconv"
	"time"
)

type SMS struct {
	ApiGroup
}

func NewSMS(s Session) *SMS {
	return &SMS{ApiGroup: NewApiGroup(s)}
}

func (s *SMS) GetCBSNewsList() (map[string]any, error) {
	return s.Session.Get("sms/get-cbsnewslist", nil, "api")
}

func (s *SMS) SMSCount() (map[string]any, error) {
	return s.Session.Get("sms/sms-count", nil, "api")
}

func (s *SMS) SplitInfoSMS() (map[string]any, error) {
	return s.Session.Get("sms/splitinfo-sms", nil, "api")
}

func (s *SMS) SMSFeatureSwitch() (map[string]any, error) {
	return s.Session.Get("sms/sms-feature-switch", nil, "api")
}

func (s *SMS) SendStatus() (map[string]any, error) {
	return s.Session.Get("sms/send-status", nil, "api")
}

func (s *SMS) GetSMSList(page, boxType, readCount, sortType int, ascending, unreadPreferred bool) (map[string]any, error) {
	asc := 0
	if ascending {
		asc = 1
	}
	unreadPref := 0
	if unreadPreferred {
		unreadPref = 1
	}

	payload := map[string]any{
		"PageIndex":       page,
		"ReadCount":       readCount,
		"BoxType":         boxType,
		"SortType":        sortType,
		"Ascending":       asc,
		"UnreadPreferred": unreadPref,
	}
	return s.Session.PostGet("sms/sms-list", payload, false, "api", false, false)
}

func (s *SMS) DeleteSMS(index int) (string, error) {
	payload := map[string]any{
		"Index": index,
	}
	return s.Session.PostSet("sms/delete-sms", payload, false, "api", false, false)
}

func (s *SMS) BackupSIM(fromDate string, isMove bool) (string, error) {
	moveVal := 0
	if isMove {
		moveVal = 1
	}
	payload := map[string]any{
		"IsMove": moveVal,
		"Date":   fromDate,
	}
	return s.Session.PostSet("sms/backup-sim", payload, false, "api", false, false)
}

func (s *SMS) SetRead(index int) (string, error) {
	payload := map[string]any{
		"Index": index,
	}
	return s.Session.PostSet("sms/set-read", payload, false, "api", false, false)
}

func (s *SMS) SaveSMS(phoneNumbers []string, message string, smsIndex int, sca string, textMode int, fromDate string) (string, error) {
	if fromDate == "" {
		fromDate = time.Now().Format("2006-01-02 15:04:05")
	}
	phonesMap := make(map[string]any)
	if len(phoneNumbers) == 1 {
		phonesMap["Phone"] = phoneNumbers[0]
	} else {
		phonesMap["Phone"] = phoneNumbers
	}

	payload := map[string]any{
		"Index":    smsIndex,
		"Phones":   phonesMap,
		"Sca":      sca,
		"Content":  message,
		"Length":   len(message),
		"Reserved": textMode,
		"Date":     fromDate,
	}
	return s.Session.PostSet("sms/save-sms", payload, false, "api", false, false)
}

func (s *SMS) SendSMS(phoneNumbers []string, message string, smsIndex int, sca string, textMode int, fromDate string) (string, error) {
	if fromDate == "" {
		fromDate = time.Now().Format("2006-01-02 15:04:05")
	}
	phonesMap := make(map[string]any)
	if len(phoneNumbers) == 1 {
		phonesMap["Phone"] = phoneNumbers[0]
	} else {
		phonesMap["Phone"] = phoneNumbers
	}

	payload := map[string]any{
		"Index":    smsIndex,
		"Phones":   phonesMap,
		"Sca":      sca,
		"Content":  message,
		"Length":   len(message),
		"Reserved": textMode,
		"Date":     fromDate,
	}
	return s.Session.PostSet("sms/send-sms", payload, false, "api", false, false)
}

func (s *SMS) CancelSend() (string, error) {
	return s.Session.PostSet("sms/cancel-send", 1, false, "api", false, false)
}

func (s *SMS) Config() (map[string]any, error) {
	return s.Session.Get("sms/config", nil, "api")
}

func (s *SMS) SetConfig(sca string, saveMode, validity int, useSReport bool, sendType, priority int) (string, error) {
	report := 0
	if useSReport {
		report = 1
	}
	payload := map[string]any{
		"SaveMode": saveMode,
		"Validity": validity,
		"Sca":      sca,
		"UseSReport": report,
		"SendType": sendType,
		"Priority": priority,
	}
	return s.Session.PostSet("sms/config", payload, false, "api", false, false)
}

func (s *SMS) SMSCountContact() (map[string]any, error) {
	return s.Session.Get("sms/sms-count-contact", nil, "api")
}

func (s *SMS) SendSMSStore(message string, phones []string) (string, error) {
	payload := map[string]any{
		"Content": message,
		"Phones":  map[string]any{"Phone": phones},
	}
	return s.Session.PostSet("sms/send-sms-store", payload, false, "api", false, false)
}

func (s *SMS) AppSetFeatureSwitch(enable bool) (string, error) {
	val := 0
	if enable {
		val = 1
	}
	payload := map[string]any{
		"enable": val,
	}
	return s.Session.PostSet("sms/app-set-feature-switch", payload, false, "api", false, false)
}

func (s *SMS) GetSMSFeatureSwitch() (map[string]any, error) {
	return s.Session.Get("sms/sms-feature-switch", nil, "api")
}

func (s *SMS) ReadSMSList(maxCount int) (map[string]any, error) {
	payload := map[string]any{
		"maxcount": maxCount,
	}
	return s.Session.PostGet("sms/read-sms-list", payload, false, "api", false, false)
}

func (s *SMS) DeleteSMSList(indices []int) (string, error) {
	idxStrs := make([]any, len(indices))
	for i, idx := range indices {
		idxStrs[i] = strconv.Itoa(idx)
	}
	payload := map[string]any{
		"Index": idxStrs,
	}
	return s.Session.PostSet("sms/delete-sms-list", payload, false, "api", false, false)
}

func (s *SMS) ImportSMS(smsData map[string]any) (string, error) {
	return s.Session.PostSet("sms/import-sms", smsData, false, "api", false, false)
}

func (s *SMS) SaveSMSList(messages []map[string]any) (string, error) {
	payload := map[string]any{
		"Messages": map[string]any{"Message": messages},
	}
	return s.Session.PostSet("sms/save-sms-list", payload, false, "api", false, false)
}

func (s *SMS) SMSCenterNumber() (map[string]any, error) {
	return s.Session.Get("sms/sms-center-number", nil, "api")
}

func (s *SMS) SetSMSCenterNumber(sca string) (string, error) {
	payload := map[string]any{
		"Sca": sca,
	}
	return s.Session.PostSet("sms/sms-center-number", payload, false, "api", false, false)
}

func (s *SMS) PhoneFeatureSwitch() (map[string]any, error) {
	return s.Session.Get("sms/phone-feature-switch", nil, "api")
}
