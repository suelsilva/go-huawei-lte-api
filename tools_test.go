package huaweilteapi

import (
	"strings"
	"testing"
)

func TestBuildRequestXML(t *testing.T) {
	data := map[string]any{
		"Mode": 1,
		"Plmn": "72405",
		"Rat":  "7",
	}

	xmlBytes, err := BuildRequestXML(data)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	xmlStr := string(xmlBytes)
	if !strings.Contains(xmlStr, "<request>") || !strings.Contains(xmlStr, "</request>") {
		t.Fatalf("missing <request> root: %s", xmlStr)
	}
	if !strings.Contains(xmlStr, "<Mode>1</Mode>") {
		t.Fatalf("missing <Mode>: %s", xmlStr)
	}
	if !strings.Contains(xmlStr, "<Plmn>72405</Plmn>") {
		t.Fatalf("missing <Plmn>: %s", xmlStr)
	}
}

func TestParseXMLResponseOK(t *testing.T) {
	raw := []byte(`<?xml version="1.0" encoding="UTF-8"?><response>OK</response>`)
	val, err := ParseXMLResponse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if str, ok := val.(string); !ok || str != "OK" {
		t.Fatalf("expected 'OK', got %v", val)
	}
}

func TestParseXMLResponseNested(t *testing.T) {
	raw := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<response>
  <DeviceName>E8372h-320</DeviceName>
  <Imei>862147043079587</Imei>
</response>`)

	val, err := ParseXMLResponse(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	m, ok := val.(map[string]any)
	if !ok {
		t.Fatalf("expected map[string]any, got %T", val)
	}
	if m["DeviceName"] != "E8372h-320" {
		t.Fatalf("expected DeviceName E8372h-320, got %v", m["DeviceName"])
	}
	if m["Imei"] != "862147043079587" {
		t.Fatalf("expected Imei 862147043079587, got %v", m["Imei"])
	}
}

func TestParseXMLResponseError(t *testing.T) {
	raw := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<error>
  <code>100003</code>
  <message>No rights</message>
</error>`)

	_, err := ParseXMLResponse(raw)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}

	respErr, ok := err.(*ResponseError)
	if !ok {
		t.Fatalf("expected *ResponseError, got %T", err)
	}
	if respErr.Code != 100003 {
		t.Fatalf("expected code 100003, got %d", respErr.Code)
	}
	if !IsLoginRequired(err) {
		t.Fatalf("expected IsLoginRequired(err) == true")
	}
}

func TestTimeFormatting(t *testing.T) {
	str := "2026-09-04 11:30:00"
	parsed, err := StringToTime(str)
	if err != nil {
		t.Fatalf("failed to parse time: %v", err)
	}
	formatted := TimeToString(parsed)
	if formatted != str {
		t.Fatalf("expected %s, got %s", str, formatted)
	}
}
