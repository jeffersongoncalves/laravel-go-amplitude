![Laravel Go Amplitude](banners/laravel-go-amplitude.png)

# Laravel Go Amplitude

[![Release](https://img.shields.io/github/v/release/jeffersongoncalves/laravel-go-amplitude?style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-amplitude/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/jeffersongoncalves/laravel-go-amplitude/tests.yml?branch=main&label=tests&style=flat-square)](https://github.com/jeffersongoncalves/laravel-go-amplitude/actions/workflows/tests.yml)
[![License](https://img.shields.io/github/license/jeffersongoncalves/laravel-go-amplitude?style=flat-square)](LICENSE.md)

[Amplitude browser SDK](https://amplitude.com) for [Laravel for Go](https://go.laravel.com), with its settings stored in the database: change them without a deploy.

Go port of [jeffersongoncalves/laravel-amplitude](https://github.com/jeffersongoncalves/laravel-amplitude). The settings live in the same `settings` rows (group `amplitude`), through [laravel-go-settings](https://github.com/jeffersongoncalves/laravel-go-settings), so a PHP app and a Go app can share them.

> Laravel for Go is in beta (0.x). This module follows it and may break with it until 1.0.

## Installation

```bash
go get github.com/jeffersongoncalves/laravel-go-amplitude
```

Register the settings package (it creates the `settings` table):

```go
import (
	settings "github.com/jeffersongoncalves/laravel-go-settings"
	amplitude "github.com/jeffersongoncalves/laravel-go-amplitude"
)

laravel.Options{
	Packages: []laravel.Package{settings.New()},
}
```

## Usage

```go
s := amplitude.Settings{}.Defaults()
s.APIKey = new("abc123")
s.ServerZone = "EU"
err := settings.Save(r, s)

// in your layout's <head>; "" without an API key
head, err := amplitude.Render(r)
```

`Render` returns a `template.HTML` and adds the request's CSP nonce (`vite.CSPNonce`, set by [laravel-go-security-headers](https://github.com/jeffersongoncalves/laravel-go-security-headers)). `amplitude.Script(settings, nonce)` renders from given settings (`nonce` `""` for none).

`settings.JSConfig()` returns the `amplitude.init` options as a map.

## Settings

`Settings`, json names = row names:

| Setting | Default | Meaning |
|---|---|---|
| `api_key` | `nil` | API key. Empty renders nothing. |
| `server_zone` | `"US"` | `US` or `EU` (ignored when `server_url` is set). |
| `server_url` | `nil` | Custom endpoint (proxy). |
| `custom_lib_url` | `nil` | Self-hosted SDK instead of `cdn.amplitude.com/script/<key>.js`. |
| `autocapture` | `true` |  |
| `identity_storage` | `"cookie"` | `cookie`, `localStorage`, `sessionStorage`, `memory`, `none`. |
| `cookie_domain` | `nil` |  |
| `cookie_expiration` | `365` | Days. |
| `secure_cookie` | `false` |  |
| `session_timeout_minutes` | `30` |  |
| `min_id_length` | `nil` |  |
| `opt_out` | `false` |  |
| `debug` | `false` | `logLevel` Debug instead of None. |
| `flush_queue_size` | `30` |  |
| `flush_interval_millis` | `1000` |  |

Missing rows read as the defaults above (the PHP settings migration's values).

## Errors

The PHP package renders nothing when the settings can't be read; `Render` returns the `error` instead.

## Testing

```bash
go test ./...
```

## License

The MIT License (MIT). See [LICENSE](LICENSE.md).
