package usermanual

import (
	"net/url"
)

type Session interface {
	Get(endpoint string, params url.Values, prefix string) (map[string]any, error)
}

type PublicSysResources struct {
	session Session
}

func NewPublicSysResources(s Session) *PublicSysResources {
	return &PublicSysResources{session: s}
}

func (p *PublicSysResources) Config() (map[string]any, error) {
	return p.session.Get("public_sys_resources/config", nil, "usermanual")
}
