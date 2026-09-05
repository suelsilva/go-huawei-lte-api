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

func TestBuildRequestXMLParamsOrdered(t *testing.T) {
	params := XMLParams{
		{Key: "PageIndex", Value: 1},
		{Key: "ReadCount", Value: 20},
		{Key: "BoxType", Value: 1},
		{Key: "SortType", Value: 0},
		{Key: "Ascending", Value: 0},
		{Key: "UnreadPreferred", Value: 0},
	}

	xmlBytes, err := BuildRequestXML(params)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	xmlStr := string(xmlBytes)
	expectedOrder := []string{
		"<PageIndex>1</PageIndex>",
		"<ReadCount>20</ReadCount>",
		"<BoxType>1</BoxType>",
		"<SortType>0</SortType>",
		"<Ascending>0</Ascending>",
		"<UnreadPreferred>0</UnreadPreferred>",
	}

	lastIdx := 0
	for _, tag := range expectedOrder {
		idx := strings.Index(xmlStr, tag)
		if idx == -1 {
			t.Fatalf("missing expected tag %s in %s", tag, xmlStr)
		}
		if idx < lastIdx {
			t.Fatalf("tag %s appeared out of order at %d (previous was at %d)", tag, idx, lastIdx)
		}
		lastIdx = idx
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

func TestCESU8Encode(t *testing.T) {
	cases := []struct {
		input    string
		expected []byte
	}{
		{"", []byte("")},
		{"ASCII", []byte("ASCII")},
		{"\u00e9\u20ac", []byte("\xc3\xa9\xe2\x82\xac")},
		{"\U00010000", []byte("\xed\xa0\x80\xed\xb0\x80")},
		{"\U0001f600", []byte("\xed\xa0\xbd\xed\xb8\x80")},
		{"\U0010ffff", []byte("\xed\xaf\xbf\xed\xbf\xbf")},
		{"a\U0001f600b\U00010000c", []byte("a\xed\xa0\xbd\xed\xb8\x80b\xed\xa0\x80\xed\xb0\x80c")},
	}

	for _, c := range cases {
		got := CESU8Encode(c.input)
		if string(got) != string(c.expected) {
			t.Errorf("CESU8Encode(%q) = %q, expected %q", c.input, got, c.expected)
		}
	}
}

func TestCESU8Fix(t *testing.T) {
	cases := []struct {
		input    []byte
		expected []byte
	}{
		{[]byte(""), []byte("")},
		{[]byte("ASCII"), []byte("ASCII")},
		{[]byte("\xc3\xa9\xe2\x82\xac"), []byte("\xc3\xa9\xe2\x82\xac")},
		{[]byte("\xed\xa0\x80\xed\xb0\x80"), []byte("\xf0\x90\x80\x80")},
		{[]byte("\xed\xa0\xbd\xed\xb8\x80"), []byte("\xf0\x9f\x98\x80")},
		{[]byte("\xed\xaf\xbf\xed\xbf\xbf"), []byte("\xf4\x8f\xbf\xbf")},
		{[]byte("a\xed\xa0\xbd\xed\xb8\x80b\xed\xa0\x80\xed\xb0\x80c"), []byte("a\xf0\x9f\x98\x80b\xf0\x90\x80\x80c")},
		// Non-surrogate pairs left unchanged
		{[]byte("\xed\xa0\x80"), []byte("\xed\xa0\x80")},
		{[]byte("\xed\xb0\x80\xed\xa0\x80"), []byte("\xed\xb0\x80\xed\xa0\x80")},
		{[]byte("\xed\x9f\xbf\xed\xb0\x80"), []byte("\xed\x9f\xbf\xed\xb0\x80")},
		{[]byte("\xed\xa0\x80\xed\xc0\x80"), []byte("\xed\xa0\x80\xed\xc0\x80")},
	}

	for _, c := range cases {
		got := CESU8Fix(c.input)
		if string(got) != string(c.expected) {
			t.Errorf("CESU8Fix(%q) = %q, expected %q", c.input, got, c.expected)
		}
	}
}

func TestCESU8RoundTrip(t *testing.T) {
	texts := []string{
		"plain text",
		"Zażółć gęślą jaźń",
		"minimum: \U00010000",
		"emoji: \U0001f600 \U0001f4f6",
		"maximum: \U0010ffff",
	}

	for _, text := range texts {
		enc := CESU8Encode(text)
		dec := string(CESU8Fix(enc))
		if dec != text {
			t.Errorf("round trip failed for %q: got %q", text, dec)
		}
	}
}
