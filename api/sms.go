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

	payload := XMLParams{
		{Key: "PageIndex", Value: page},
		{Key: "ReadCount", Value: readCount},
		{Key: "BoxType", Value: boxType},
		{Key: "SortType", Value: sortType},
		{Key: "Ascending", Value: asc},
		{Key: "UnreadPreferred", Value: unreadPref},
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

	payload := XMLParams{
		{Key: "Index", Value: smsIndex},
		{Key: "Phones", Value: phonesMap},
		{Key: "Sca", Value: sca},
		{Key: "Content", Value: message},
		{Key: "Length", Value: len(message)},
		{Key: "Reserved", Value: textMode},
		{Key: "Date", Value: fromDate},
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

	payload := XMLParams{
		{Key: "Index", Value: smsIndex},
		{Key: "Phones", Value: phonesMap},
		{Key: "Sca", Value: sca},
		{Key: "Content", Value: message},
		{Key: "Length", Value: len(message)},
		{Key: "Reserved", Value: textMode},
		{Key: "Date", Value: fromDate},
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

func (s *SMS) CopySMS() (map[string]any, error) {
	return s.Session.Get("sms/copy-sms", nil, "api")
}

func (s *SMS) MoveSMS() (map[string]any, error) {
	return s.Session.Get("sms/move-sms", nil, "api")
}

func (s *SMS) RecoverSMS() (map[string]any, error) {
	return s.Session.Get("sms/recover-sms", nil, "api")
}

func (s *SMS) SplitSMS() (map[string]any, error) {
	return s.Session.Get("sms/split-sms", nil, "api")
}

func (s *SMS) SMSListContact(pageIndex, readCount int) (map[string]any, error) {
	payload := map[string]any{
		"pageindex": pageIndex,
		"readcount": readCount,
	}
	return s.Session.PostGet("sms/sms-list-contact", payload, false, "api", false, false)
}

func (s *SMS) GetSMSListPDU(pageIndex, readCount, boxType int) (map[string]any, error) {
	payload := map[string]any{
		"PageIndex": pageIndex,
		"ReadCount": readCount,
		"BoxType":   boxType,
	}
	return s.Session.PostGet("sms/sms-list-pdu", payload, false, "api", false, false)
}

func (s *SMS) SendSMSPDU(pdu string, length int, smsIndex int, sca string, validity int, statusReport bool, saveMode int, sendType int) (string, error) {
	if smsIndex == 0 {
		smsIndex = -1
	}
	if validity == 0 {
		validity = 10752
	}
	report := 0
	if statusReport {
		report = 1
	}
	payload := map[string]any{
		"Index":      smsIndex,
		"PDU":        pdu,
		"Length":     length,
		"SaveMode":   saveMode,
		"Validity":   validity,
		"Sca":        sca,
		"UseSReport": report,
		"SendType":   sendType,
	}
	return s.Session.PostSet("sms/send-sms-pdu", payload, false, "api", false, false)
}

// GetMessages retrieves all SMS messages for a given box type across pages.
func (s *SMS) GetMessages(boxType int, unreadPreferred bool) ([]map[string]any, error) {
	var allMessages []map[string]any
	page := 1
	for {
		resp, err := s.GetSMSList(page, boxType, 20, 1, false, unreadPreferred)
		if err != nil {
			return allMessages, err
		}
		msgs, ok := resp["Messages"].(map[string]any)
		if !ok {
			break
		}
		rawMsgList, ok := msgs["Message"]
		if !ok {
			break
		}
		switch m := rawMsgList.(type) {
		case []any:
			if len(m) == 0 {
				return allMessages, nil
			}
			for _, item := range m {
				if itemMap, ok := item.(map[string]any); ok {
					allMessages = append(allMessages, itemMap)
				}
			}
		case map[string]any:
			allMessages = append(allMessages, m)
		default:
			return allMessages, nil
		}
		page++
	}
	return allMessages, nil
}
