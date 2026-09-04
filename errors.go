package huaweilteapi

import "fmt"

// ResponseError represents an error returned by the Huawei modem API.
type ResponseError struct {
	Code    int
	Message string
}

func (e *ResponseError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("huawei-lte-api: error %d: %s", e.Code, e.Message)
	}
	return fmt.Sprintf("huawei-lte-api: error %d: %s", e.Code, ErrorMessageForCode(e.Code))
}

// Standard response error codes
const (
	ErrCodeUnknown           = 100001
	ErrCodeNoSupport         = 100002
	ErrCodeNoRights          = 100003
	ErrCodeSystemBusy        = 100004
	ErrCodeFormatError       = 100005
	ErrCodeVoiceBusy         = 120001
	ErrCodeWrongToken        = 125001
	ErrCodeSystemCSRF        = 125002
	ErrCodeWrongSessionToken = 125003

	ErrCodeLoginUsernameWrong       = 108001
	ErrCodeLoginPasswordWrong       = 108002
	ErrCodeLoginAlreadyLogin        = 108003
	ErrCodeLoginUsernamePwdWrong    = 108006
	ErrCodeLoginUsernamePwdOverrun  = 108007
	ErrCodeLoginUsernamePwdModify   = 108008
)

// ErrorMessageForCode returns a human-friendly description of a response error code.
func ErrorMessageForCode(code int) string {
	switch code {
	case ErrCodeUnknown:
		return "Unknown error"
	case ErrCodeNoSupport:
		return "No support (feature not supported by modem)"
	case ErrCodeNoRights:
		return "No rights (login required)"
	case ErrCodeSystemBusy:
		return "System busy"
	case ErrCodeFormatError:
		return "Request format error"
	case ErrCodeVoiceBusy:
		return "Voice busy"
	case ErrCodeWrongToken:
		return "Wrong verification token"
	case ErrCodeSystemCSRF:
		return "Session error / CSRF mismatch"
	case ErrCodeWrongSessionToken:
		return "Wrong session token"
	case ErrCodeLoginUsernameWrong:
		return "Username wrong"
	case ErrCodeLoginPasswordWrong:
		return "Password wrong"
	case ErrCodeLoginAlreadyLogin:
		return "Already logged in"
	case ErrCodeLoginUsernamePwdWrong:
		return "Username and password wrong"
	case ErrCodeLoginUsernamePwdOverrun:
		return "Password attempt limit exceeded"
	case ErrCodeLoginUsernamePwdModify:
		return "Password modification required"
	default:
		return "Unknown error"
	}
}

// IsLoginRequired checks if the error indicates authentication is needed.
func IsLoginRequired(err error) bool {
	if re, ok := err.(*ResponseError); ok {
		return re.Code == ErrCodeNoRights
	}
	return false
}

// IsCSRFOrTokenError checks if the error indicates a stale token or session.
func IsCSRFOrTokenError(err error) bool {
	if re, ok := err.(*ResponseError); ok {
		return re.Code == ErrCodeWrongToken || re.Code == ErrCodeSystemCSRF || re.Code == ErrCodeWrongSessionToken
	}
	return false
}
