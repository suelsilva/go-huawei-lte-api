package api

type User struct {
	ApiGroup
}

func NewUser(s Session) *User {
	return &User{ApiGroup: NewApiGroup(s)}
}

func (u *User) StateLogin() (map[string]any, error) {
	return u.Session.Get("user/state-login", nil, "api")
}

func (u *User) Remind() (map[string]any, error) {
	return u.Session.Get("user/remind", nil, "api")
}

func (u *User) Password() (map[string]any, error) {
	return u.Session.Get("user/password", nil, "api")
}

func (u *User) Pwd() (map[string]any, error) {
	return u.Session.Get("user/pwd", nil, "api")
}

func (u *User) SetPwd(currentPassword, newPassword string) (string, error) {
	payload := map[string]any{
		"CurrentPassword": currentPassword,
		"NewPassword":     newPassword,
	}
	return u.Session.PostSet("user/pwd", payload, false, "api", false, false)
}

func (u *User) HistoryLoginFlag() (map[string]any, error) {
	return u.Session.Get("user/history-login-flag", nil, "api")
}

func (u *User) SetHistoryLoginFlag(flag int) (string, error) {
	payload := map[string]any{
		"history_login_flag": flag,
	}
	return u.Session.PostSet("user/history-login-flag", payload, false, "api", false, false)
}

func (u *User) UserLevel() (map[string]any, error) {
	return u.Session.Get("user/userlevel", nil, "api")
}

func (u *User) Rules() (map[string]any, error) {
	return u.Session.Get("user/rules", nil, "api")
}

func (u *User) SetRules(rules map[string]any) (string, error) {
	return u.Session.PostSet("user/rules", rules, false, "api", false, false)
}

func (u *User) Online() (map[string]any, error) {
	return u.Session.Get("user/online", nil, "api")
}

func (u *User) OnlineSet(online int) (string, error) {
	payload := map[string]any{
		"online": online,
	}
	return u.Session.PostSet("user/online", payload, false, "api", false, false)
}

func (u *User) HiLinkLogin(username, password string) (string, error) {
	payload := map[string]any{
		"Username": username,
		"Password": password,
	}
	return u.Session.PostSet("user/hilink_login", payload, true, "api", false, false)
}

func (u *User) HiLinkLogout() (string, error) {
	payload := map[string]any{
		"Logout": 1,
	}
	return u.Session.PostSet("user/hilink_logout", payload, false, "api", false, false)
}

func (u *User) HiLinkStateLogin() (map[string]any, error) {
	return u.Session.Get("user/hilink_state_login", nil, "api")
}

func (u *User) SetPassword(currentPassword, newPassword string) (string, error) {
	payload := map[string]any{
		"CurrentPassword": currentPassword,
		"NewPassword":     newPassword,
	}
	return u.Session.PostSet("user/password", payload, false, "api", false, false)
}

func (u *User) Authorise() (map[string]any, error) {
	return u.Session.Get("user/authorise", nil, "api")
}

func (u *User) SessionToken() (map[string]any, error) {
	return u.Session.Get("user/session_token", nil, "api")
}

func (u *User) Heartbeat() (string, error) {
	return u.Session.PostSet("user/heartbeat", map[string]any{}, false, "api", false, false)
}
