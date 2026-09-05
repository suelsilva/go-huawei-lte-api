package huaweilteapi

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"io"
	"math/big"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/suel/go-huawei-lte-api/api"
)

// XMLParam is an alias for api.XMLParam to support ordered XML payloads.
type XMLParam = api.XMLParam

// XMLParams is an alias for api.XMLParams to support ordered XML payloads.
type XMLParams = api.XMLParams

const DateTimeFormat = "2006-01-02 15:04:05"


var bufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

// AcquireBuffer gets a buffer from the pool.
func AcquireBuffer() *bytes.Buffer {
	buf := bufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

// ReleaseBuffer returns a buffer to the pool.
func ReleaseBuffer(buf *bytes.Buffer) {
	if buf.Cap() > 65536 {
		return // avoid retaining unusually large buffers
	}
	bufferPool.Put(buf)
}

// StringToTime parses datetime in standard Huawei format: "2006-01-02 15:04:05"
func StringToTime(s string) (time.Time, error) {
	return time.Parse(DateTimeFormat, s)
}

// TimeToString formats datetime in standard Huawei format.
func TimeToString(t time.Time) string {
	return t.Format(DateTimeFormat)
}

// CESU8Encode encodes characters outside the BMP (> 0xFFFF) as 6-byte CESU-8 surrogate pairs,
// ensuring compatibility with Huawei modem XML parsers.
func CESU8Encode(s string) []byte {
	hasSupplementary := false
	for _, r := range s {
		if r > 0xFFFF {
			hasSupplementary = true
			break
		}
	}
	if !hasSupplementary {
		return []byte(s)
	}

	buf := AcquireBuffer()
	defer ReleaseBuffer(buf)

	var utf8Buf [4]byte
	for _, r := range s {
		if r <= 0xFFFF {
			n := utf8.EncodeRune(utf8Buf[:], r)
			buf.Write(utf8Buf[:n])
		} else if r <= 0x10FFFF {
			base := r - 0x10000
			high := 0xD800 + (base >> 10)
			low := 0xDC00 + (base & 0x3FF)

			// 3 bytes for high surrogate
			buf.WriteByte(0xED)
			buf.WriteByte(byte(0x80 | ((high >> 6) & 0x3F)))
			buf.WriteByte(byte(0x80 | (high & 0x3F)))

			// 3 bytes for low surrogate
			buf.WriteByte(0xED)
			buf.WriteByte(byte(0x80 | ((low >> 6) & 0x3F)))
			buf.WriteByte(byte(0x80 | (low & 0x3F)))
		} else {
			n := utf8.EncodeRune(utf8Buf[:], r)
			buf.Write(utf8Buf[:n])
		}
	}

	res := make([]byte, buf.Len())
	copy(res, buf.Bytes())
	return res
}

// CESU8Fix detects 6-byte CESU-8 surrogate pairs in router responses and converts them
// to standard 4-byte UTF-8 sequences.
func CESU8Fix(blob []byte) []byte {
	if len(blob) < 6 {
		return blob
	}

	hasCESU8 := false
	for i := 0; i <= len(blob)-6; i++ {
		if blob[i] == 0xED &&
			blob[i+1] >= 0xA0 && blob[i+1] <= 0xAF &&
			(blob[i+2]&0xC0) == 0x80 &&
			blob[i+3] == 0xED &&
			blob[i+4] >= 0xB0 && blob[i+4] <= 0xBF &&
			(blob[i+5]&0xC0) == 0x80 {
			hasCESU8 = true
			break
		}
	}

	if !hasCESU8 {
		return blob
	}

	buf := AcquireBuffer()
	defer ReleaseBuffer(buf)

	var utf8Buf [4]byte
	i := 0
	for i < len(blob) {
		if i <= len(blob)-6 &&
			blob[i] == 0xED &&
			blob[i+1] >= 0xA0 && blob[i+1] <= 0xAF &&
			(blob[i+2]&0xC0) == 0x80 &&
			blob[i+3] == 0xED &&
			blob[i+4] >= 0xB0 && blob[i+4] <= 0xBF &&
			(blob[i+5]&0xC0) == 0x80 {

			code := 0x10000 +
				(rune(blob[i+1]&0x0F) << 16) +
				(rune(blob[i+2]&0x3F) << 10) +
				(rune(blob[i+4]&0x0F) << 6) +
				rune(blob[i+5]&0x3F)

			n := utf8.EncodeRune(utf8Buf[:], code)
			buf.Write(utf8Buf[:n])
			i += 6
		} else {
			buf.WriteByte(blob[i])
			i++
		}
	}

	res := make([]byte, buf.Len())
	copy(res, buf.Bytes())
	return res
}

// BuildRequestXML encodes a map or value into a <request>...</request> XML byte slice.
func BuildRequestXML(data any) ([]byte, error) {
	buf := AcquireBuffer()
	defer ReleaseBuffer(buf)

	buf.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<request>")
	if err := encodeXMLValue(buf, data); err != nil {
		return nil, err
	}
	buf.WriteString("</request>")

	// Encode supplementary characters outside BMP using CESU-8 for router compatibility
	return CESU8Encode(buf.String()), nil
}

func encodeXMLValue(buf *bytes.Buffer, v any) error {
	if v == nil {
		return nil
	}

	switch val := v.(type) {
	case string:
		xml.EscapeText(buf, []byte(val))
	case int:
		buf.WriteString(strconv.Itoa(val))
	case int64:
		buf.WriteString(strconv.FormatInt(val, 10))
	case bool:
		if val {
			buf.WriteString("1")
		} else {
			buf.WriteString("0")
		}
	case api.XMLParams:
		for _, param := range val {
			buf.WriteString("<")
			buf.WriteString(param.Key)
			buf.WriteString(">")
			if err := encodeXMLValue(buf, param.Value); err != nil {
				return err
			}
			buf.WriteString("</")
			buf.WriteString(param.Key)
			buf.WriteString(">")
		}
	case []api.XMLParam:
		for _, param := range val {
			buf.WriteString("<")
			buf.WriteString(param.Key)
			buf.WriteString(">")
			if err := encodeXMLValue(buf, param.Value); err != nil {
				return err
			}
			buf.WriteString("</")
			buf.WriteString(param.Key)
			buf.WriteString(">")
		}
	case map[string]any:
		for k, item := range val {
			buf.WriteString("<")
			buf.WriteString(k)
			buf.WriteString(">")
			if err := encodeXMLValue(buf, item); err != nil {
				return err
			}
			buf.WriteString("</")
			buf.WriteString(k)
			buf.WriteString(">")
		}
	case map[string]string:
		for k, item := range val {
			buf.WriteString("<")
			buf.WriteString(k)
			buf.WriteString(">")
			xml.EscapeText(buf, []byte(item))
			buf.WriteString("</")
			buf.WriteString(k)
			buf.WriteString(">")
		}
	case []any:
		for _, item := range val {
			if err := encodeXMLValue(buf, item); err != nil {
				return err
			}
		}
	case []string:
		for _, item := range val {
			xml.EscapeText(buf, []byte(item))
		}
	default:
		raw, err := xml.Marshal(v)
		if err != nil {
			return err
		}
		buf.Write(raw)
	}
	return nil
}

// ParseXMLResponse parses an XML response from the Huawei modem.
// It checks for <error> tags and parses them into ResponseError.
// For <response>, it recursively parses into map[string]any or returns a string if primitive.
func ParseXMLResponse(data []byte) (any, error) {
	data = CESU8Fix(data)
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return map[string]any{}, nil
	}

	decoder := xml.NewDecoder(bytes.NewReader(trimmed))
	for {
		tok, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		switch el := tok.(type) {
		case xml.StartElement:
			name := el.Name.Local
			if name == "error" {
				return parseXMLError(decoder)
			}
			if name == "response" {
				return parseXMLNode(decoder)
			}
			val, err := parseXMLNode(decoder)
			return map[string]any{name: val}, err
		}
	}

	return map[string]any{}, nil
}

func parseXMLError(d *xml.Decoder) (any, error) {
	var code int
	var message string

	for {
		tok, err := d.Token()
		if err != nil {
			break
		}
		switch el := tok.(type) {
		case xml.StartElement:
			name := el.Name.Local
			var text string
			if err := d.DecodeElement(&text, &el); err == nil {
				switch name {
				case "code":
					code, _ = strconv.Atoi(strings.TrimSpace(text))
				case "message":
					message = strings.TrimSpace(text)
				}
			}
		case xml.EndElement:
			if el.Name.Local == "error" {
				return nil, &ResponseError{Code: code, Message: message}
			}
		}
	}
	return nil, &ResponseError{Code: code, Message: message}
}

func parseXMLNode(d *xml.Decoder) (any, error) {
	resultMap := make(map[string]any)
	var textBuf strings.Builder
	hasChildren := false

	for {
		tok, err := d.Token()
		if err != nil {
			if err == io.EOF {
				break
			}
			return nil, err
		}

		switch el := tok.(type) {
		case xml.StartElement:
			hasChildren = true
			childVal, err := parseXMLNode(d)
			if err != nil {
				return nil, err
			}
			key := el.Name.Local
			if existing, exists := resultMap[key]; exists {
				if slice, ok := existing.([]any); ok {
					resultMap[key] = append(slice, childVal)
				} else {
					resultMap[key] = []any{existing, childVal}
				}
			} else {
				resultMap[key] = childVal
			}
		case xml.CharData:
			textBuf.Write(el)
		case xml.EndElement:
			if !hasChildren {
				return strings.TrimSpace(textBuf.String()), nil
			}
			return resultMap, nil
		}
	}

	if !hasChildren {
		return strings.TrimSpace(textBuf.String()), nil
	}
	return resultMap, nil
}

// EnforceListResponse ensures that data[pluralKey][singularKey] is always a []any slice.
func EnforceListResponse(data map[string]any, singularKey, pluralKey string) map[string]any {
	if pluralKey == "" {
		pluralKey = singularKey + "s"
	}
	pMap, ok := data[pluralKey].(map[string]any)
	if !ok || pMap == nil {
		data[pluralKey] = map[string]any{
			singularKey: []any{},
		}
		return data
	}
	singleItem, exists := pMap[singularKey]
	if !exists || singleItem == nil {
		pMap[singularKey] = []any{}
		return data
	}
	if _, isSlice := singleItem.([]any); !isSlice {
		pMap[singularKey] = []any{singleItem}
	}
	return data
}

// RSAEncrypt implements Huawei's block-by-block RSA encryption.
func RSAEncrypt(rsaE, rsaN string, data []byte, padding int) (string, error) {
	n := new(big.Int)
	if _, ok := n.SetString(rsaN, 16); !ok {
		return "", fmt.Errorf("invalid RSA N hex: %s", rsaN)
	}

	eInt, err := strconv.ParseInt(rsaE, 16, 64)
	if err != nil {
		return "", fmt.Errorf("invalid RSA E hex: %s: %w", rsaE, err)
	}

	pubKey := &rsa.PublicKey{
		N: n,
		E: int(eInt),
	}

	b64data := []byte(base64.StdEncoding.EncodeToString(data))
	var blockSize int
	switch padding {
	case 0:
		blockSize = 245
	case 1:
		blockSize = 214
	default:
		return "", fmt.Errorf("unsupported RSA padding: %d", padding)
	}

	var encryptedBlocks []byte
	for i := 0; i < len(b64data); i += blockSize {
		end := i + blockSize
		if end > len(b64data) {
			end = len(b64data)
		}
		chunk := b64data[i:end]

		var encrypted []byte
		if padding == 0 {
			encrypted, err = rsa.EncryptPKCS1v15(rand.Reader, pubKey, chunk)
		} else {
			encrypted, err = rsa.EncryptOAEP(sha1.New(), rand.Reader, pubKey, chunk, nil)
		}
		if err != nil {
			return "", fmt.Errorf("rsa encrypt error on chunk: %w", err)
		}
		encryptedBlocks = append(encryptedBlocks, encrypted...)
	}

	hexResult := hex.EncodeToString(encryptedBlocks)
	if len(hexResult)%2 != 0 {
		hexResult = "0" + hexResult
	}
	return hexResult, nil
}
