// Package nameocean is a Caddy module, dns.providers.nameocean, for NameOcean
// DNS (https://nameocean.net/dns/). With it Caddy can solve ACME DNS-01
// challenges (wildcard certificates) on zones hosted at NameOcean.
package nameocean

import (
	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	libdnsnameocean "github.com/libdns/nameocean"
)

// Provider lets Caddy read and manipulate DNS records hosted by NameOcean.
type Provider struct{ *libdnsnameocean.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.nameocean",
		New: func() caddy.Module { return &Provider{new(libdnsnameocean.Provider)} },
	}
}

// Provision replaces placeholders such as {env.NAMEOCEAN_API_KEY} in the
// configuration. Implements caddy.Provisioner.
func (p *Provider) Provision(ctx caddy.Context) error {
	repl := caddy.NewReplacer()
	p.Provider.APIKey = repl.ReplaceAll(p.Provider.APIKey, "")
	p.Provider.BaseURL = repl.ReplaceAll(p.Provider.BaseURL, "")
	return nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens. Syntax:
//
//	nameocean [<api_key>] {
//	    api_key <api_key>
//	    base_url <url>
//	}
//
// Without an API key the NAMEOCEAN_API_KEY environment variable is used.
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			p.Provider.APIKey = d.Val()
		}
		if d.NextArg() {
			return d.ArgErr()
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "api_key":
				if p.Provider.APIKey != "" {
					return d.Err("API key already set")
				}
				if !d.NextArg() {
					return d.ArgErr()
				}
				p.Provider.APIKey = d.Val()
				if d.NextArg() {
					return d.ArgErr()
				}
			case "base_url":
				if !d.NextArg() {
					return d.ArgErr()
				}
				p.Provider.BaseURL = d.Val()
				if d.NextArg() {
					return d.ArgErr()
				}
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}
	return nil
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
