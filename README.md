NameOcean module for Caddy
===========================

This package contains a DNS provider module for [Caddy](https://github.com/caddyserver/caddy). It manages DNS records in [NameOcean DNS](https://nameocean.net/dns/) zones, so Caddy can get certificates through the ACME DNS-01 challenge (wildcards, servers that are not reachable from the internet).

## Caddy module name

```
dns.providers.nameocean
```

## Building

```sh
xcaddy build --with github.com/caddy-dns/nameocean
```

## Config examples

You need a NameOcean API key with the `dns:read` and `dns:write` scopes ([Dashboard → API](https://nameocean.net/dashboard/api/)). It can be limited to the zones Caddy serves and to your server's IP addresses. The domain's zone must be on NameOcean DNS in the same account.

Caddyfile, for one site:

```
*.example.com, example.com {
	tls {
		dns nameocean {env.NAMEOCEAN_API_KEY}
	}
	respond "hello"
}
```

or globally:

```
{
	acme_dns nameocean {env.NAMEOCEAN_API_KEY}
}
```

The block form takes `api_key` and `base_url`:

```
dns nameocean {
	api_key {env.NAMEOCEAN_API_KEY}
}
```

With no key in the config, the `NAMEOCEAN_API_KEY` environment variable is used.

JSON:

```json
{
	"module": "acme",
	"challenges": {
		"dns": {
			"provider": {
				"name": "nameocean",
				"api_key": "{env.NAMEOCEAN_API_KEY}"
			}
		}
	}
}
```

Caveats (TTL rounding to 5m/15m/30m/1h/1d and so on) are in [libdns/nameocean](https://github.com/libdns/nameocean).
