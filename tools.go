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
	"time"
)

const DateTimeFormat = "2006-01-02 15:04:05"

// StringToTime parses datetime in standard Huawei format: "2006-01-02 15:04:05"
func StringToTime(s string) (time.Time, error) {
	return time.Parse(DateTimeFormat, s)
}

// TimeToString formats datetime in standard Huawei format.
func TimeToString(t time.Time) string {
	return t.Format(DateTimeFormat)
}

// BuildRequestXML encodes a map or value into a <request>...</request> XML byte slice.
func BuildRequestXML(data any) ([]byte, error) {
	var buf bytes.Buffer
	buf.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<request>")
	if err := encodeXMLValue(&buf, data); err != nil {
		return nil, err
	}
	buf.WriteString("</request>")
	return buf.Bytes(), nil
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
	case []any:
		for _, item := range val {
			if err := encodeXMLValue(buf, item); err != nil {
				return err
			}
		}
	default:
		// Fallback for custom struct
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
	if len(bytes.TrimSpace(data)) == 0 {
		return map[string]any{}, nil
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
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
			// Root element other than response/error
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

// RSAEncrypt implements Huawei's block-by-block RSA encryption.
// rsaE and rsaN are hexadecimal string representation of the public key.
// padding: 0 for PKCS1v15 (block 245), 1 for OAEP (block 214).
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
