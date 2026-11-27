package nameocean

import (
	"testing"

	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	libdnsnameocean "github.com/libdns/nameocean"
)

func TestUnmarshalCaddyfile(t *testing.T) {
	cases := []struct {
		in      string
		key     string
		baseURL string
		fail    bool
	}{
		{in: `nameocean`, key: ""},
		{in: `nameocean no_live_abc`, key: "no_live_abc"},
		{in: "nameocean {\n api_key {env.NAMEOCEAN_API_KEY}\n}", key: "{env.NAMEOCEAN_API_KEY}"},
		{in: "nameocean {\n api_key k\n base_url http://127.0.0.1:8000/api/v1\n}", key: "k", baseURL: "http://127.0.0.1:8000/api/v1"},
		{in: "nameocean k {\n api_key k2\n}", fail: true},
		{in: `nameocean a b`, fail: true},
		{in: "nameocean {\n token x\n}", fail: true},
	}
	for _, c := range cases {
		p := Provider{new(libdnsnameocean.Provider)}
		err := p.UnmarshalCaddyfile(caddyfile.NewTestDispenser(c.in))
		if c.fail {
			if err == nil {
				t.Errorf("%q: expected an error", c.in)
			}
			continue
		}
		if err != nil {
			t.Errorf("%q: %v", c.in, err)
			continue
		}
		if p.APIKey != c.key || p.BaseURL != c.baseURL {
			t.Errorf("%q: got key %q url %q", c.in, p.APIKey, p.BaseURL)
		}
	}
}
