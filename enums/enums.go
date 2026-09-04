package enums

// ============================================================================
// Client & System Enums
// ============================================================================

type ResponseCode int

const (
	ErrorSystemUnknown         ResponseCode = 100001
	ErrorSystemNoSupport       ResponseCode = 100002
	ErrorSystemNoRights        ResponseCode = 100003
	ErrorSystemBusy            ResponseCode = 100004
	ErrorFormatError           ResponseCode = 100005
	ErrorVoiceBusy             ResponseCode = 120001
	ErrorWrongToken            ResponseCode = 125001
	ErrorSystemCSRF            ResponseCode = 125002
	ErrorWrongSessionToken     ResponseCode = 125003
)

const ResponseOK = "OK"

// ============================================================================
// User & Auth Enums
// ============================================================================

type LoginState int

const (
	LoginStateLoggedIn  LoginState = 0
	LoginStateLoggedOut LoginState = -1
	LoginStateRepeat    LoginState = -2
)

type PasswordType int

const (
	PasswordTypeBase64                   PasswordType = 0
	PasswordTypeBase64AfterChange        PasswordType = 3
	PasswordTypeSHA256                   PasswordType = 4
)

type LoginError int

const (
	LoginErrorUsernameWrong      LoginError = 108001
	LoginErrorPasswordWrong      LoginError = 108002
	LoginErrorAlreadyLogin       LoginError = 108003
	LoginErrorUsernamePwdWrong   LoginError = 108006
	LoginErrorUsernamePwdOverrun LoginError = 108007
	LoginErrorUsernamePwdModify  LoginError = 108008
)

// ============================================================================
// Network Enums
// ============================================================================

type NetworkMode string

const (
	NetworkModeAuto       NetworkMode = "00"
	NetworkMode2GOnly     NetworkMode = "01"
	NetworkMode3GOnly     NetworkMode = "02"
	NetworkMode3G2GAuto   NetworkMode = "0201"
	NetworkMode4GOnly     NetworkMode = "03"
)

type LTEBand int64

const (
	LTEBandB1  LTEBand = 1
	LTEBandB3  LTEBand = 4
	LTEBandB7  LTEBand = 64
	LTEBandB8  LTEBand = 128
	LTEBandB20 LTEBand = 524288
	LTEBandB28 LTEBand = 134217728
	LTEBandB38 LTEBand = 2199023255552
)

type NetworkBand int

const (
	NetworkBandBC0A NetworkBand = 1
	NetworkBandBC0B NetworkBand = 2
	NetworkBandBC1  NetworkBand = 4
	NetworkBandBC2  NetworkBand = 8
	NetworkBandBC3  NetworkBand = 16
)

// ============================================================================
// Device Enums
// ============================================================================

type AntennaType int

const (
	AntennaTypeIntegrated    AntennaType = 0
	AntennaTypeExternal1And2 AntennaType = 1
	AntennaTypeExternal1     AntennaType = 2
	AntennaTypeAuto          AntennaType = 3
)

type ControlMode int

const (
	ControlModeReboot              ControlMode = 1
	ControlModeReset               ControlMode = 2
	ControlModeBackupConfiguration ControlMode = 3
	ControlModePowerOff            ControlMode = 4
)

type DeviceMode int

const (
	DeviceModeNormal       DeviceMode = 0
	DeviceModeDebug        DeviceMode = 1
	DeviceModeEnableTelnet DeviceMode = 2
)

// ============================================================================
// DialUp Enums
// ============================================================================

type AuthMode int

const (
	AuthModeAuto AuthMode = 0
	AuthModePAP  AuthMode = 1
	AuthModeCHAP AuthMode = 2
)

type IPType int

const (
	IPTypeIPv4     IPType = 0
	IPTypeIPv6     IPType = 1
	IPTypeIPv4IPv6 IPType = 2
)

// ============================================================================
// SMS Enums
// ============================================================================

type BoxType int

const (
	BoxTypeLocalInbox BoxType = 1
	BoxTypeLocalSent  BoxType = 2
	BoxTypeLocalDraft BoxType = 3
	BoxTypeLocalTrash BoxType = 4
	BoxTypeSimInbox   BoxType = 5
)

type Priority int

const (
	PriorityNormal      Priority = 0
	PriorityInteractive Priority = 1
	PriorityUrgent      Priority = 2
	PriorityEmergency   Priority = 3
	PriorityUnknown     Priority = 4
)

type SaveMode int

const (
	SaveModeLocal        SaveMode = 0
	SaveModeSimCard      SaveMode = 1
	SaveModeSimCardFirst SaveMode = 2
	SaveModeLocalFirst   SaveMode = 3
	SaveModeUnknown      SaveMode = 4
)

type SendType int

const (
	SendTypeSend        SendType = 0
	SendTypeSendAndSave SendType = 1
)

type SortType int

const (
	SortTypeDate  SortType = 0
	SortTypePhone SortType = 1
	SortTypeIndex SortType = 2
)

type SMSStatus int

const (
	SMSStatusNew        SMSStatus = 0
	SMSStatusRead       SMSStatus = 1
	SMSStatusPending    SMSStatus = 2
	SMSStatusSent       SMSStatus = 3
	SMSStatusSendFailed SMSStatus = 4
)

type TextMode int

const (
	TextModeUCS2     TextMode = 0
	TextModeSevenBit TextMode = 1
	TextModeEightBit TextMode = 2
)

type SMSType int

const (
	SMSTypeSingle                       SMSType = 1
	SMSTypeMultipart                    SMSType = 2
	SMSTypeUnicode                      SMSType = 5
	SMSTypeDeliveryConfirmationSuccess  SMSType = 7
	SMSTypeDeliveryConfirmationFailure  SMSType = 8
)

// ============================================================================
// WLAN Enums
// ============================================================================

type WLANAuthMode string

const (
	WLANAuthModeAuto       WLANAuthMode = "AUTO"
	WLANAuthModeOpen       WLANAuthMode = "OPEN"
	WLANAuthModeShare      WLANAuthMode = "SHARE"
	WLANAuthModeWPAPSK     WLANAuthMode = "WPA-PSK"
	WLANAuthModeWPA2PSK    WLANAuthMode = "WPA2-PSK"
	WLANAuthModeWPAWPA2PSK WLANAuthMode = "WPA/WPA2-PSK"
)

type WPAEncryptMode string

const (
	WPAEncryptModeAES  WPAEncryptMode = "AES"
	WPAEncryptModeTKIP WPAEncryptMode = "TKIP"
	WPAEncryptModeMIX  WPAEncryptMode = "MIX"
)

type WEPEncryptMode string

const (
	WEPEncryptModeNone   WEPEncryptMode = "NONE"
	WEPEncryptModeWEP    WEPEncryptMode = "WEP"
	WEPEncryptModeWEP64  WEPEncryptMode = "WEP64"
	WEPEncryptModeWEP128 WEPEncryptMode = "WEP128"
)

// ============================================================================
// Cradle, SDCard & VPN Enums
// ============================================================================

type CradleConnectionStatus int

const (
	CradleStatusConnecting    CradleConnectionStatus = 900
	CradleStatusConnected     CradleConnectionStatus = 901
	CradleStatusDisconnected  CradleConnectionStatus = 902
	CradleStatusDisconnecting CradleConnectionStatus = 903
	CradleStatusConnectFailed CradleConnectionStatus = 904
)

type SDCardStatus int

const (
	SDCardStatusNotDetected  SDCardStatus = 0
	SDCardStatusOK           SDCardStatus = 1
	SDCardStatusNotFormatted SDCardStatus = 2
)

type VPNType string

const (
	VPNTypePPTP VPNType = "pptp"
	VPNTypeL2TP VPNType = "l2tp"
)
