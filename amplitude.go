// Package amplitude renders the Amplitude browser SDK for Laravel for Go, configured from the database.
//
// [Settings] is stored with laravel-go-settings in the same amplitude group as the PHP package.
// [Render] returns the HTML for your layout, [Script] renders given settings.
package amplitude

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"
)

// Settings is the amplitude settings group.
type Settings struct {
	// APIKey is the API key. Empty = no script.
	APIKey *string `json:"api_key"`
	// ServerZone is US or EU (ignored when ServerURL is set).
	ServerZone string  `json:"server_zone"`
	ServerURL  *string `json:"server_url"`
	// CustomLibURL is a self-hosted browser SDK URL, instead of cdn.amplitude.com/script/<key>.js.
	CustomLibURL *string `json:"custom_lib_url"`
	Autocapture  bool    `json:"autocapture"`
	// IdentityStorage is cookie, localStorage, sessionStorage, memory or none.
	IdentityStorage string  `json:"identity_storage"`
	CookieDomain    *string `json:"cookie_domain"`
	// CookieExpiration is in days.
	CookieExpiration      int64  `json:"cookie_expiration"`
	SecureCookie          bool   `json:"secure_cookie"`
	SessionTimeoutMinutes int64  `json:"session_timeout_minutes"`
	MinIDLength           *int64 `json:"min_id_length"`
	OptOut                bool   `json:"opt_out"`
	// Debug sets logLevel Debug instead of None.
	Debug               bool  `json:"debug"`
	FlushQueueSize      int64 `json:"flush_queue_size"`
	FlushIntervalMillis int64 `json:"flush_interval_millis"`
}

// Group is the settings group, the same as the PHP package's.
func (Settings) Group() string { return "amplitude" }

// Defaults are the PHP settings migration's values, used for properties without a row.
func (Settings) Defaults() Settings {
	return Settings{
		ServerZone:            "US",
		Autocapture:           true,
		IdentityStorage:       "cookie",
		CookieExpiration:      365,
		SessionTimeoutMinutes: 30,
		FlushQueueSize:        30,
		FlushIntervalMillis:   1000,
	}
}

// JSConfig returns the amplitude.init options.
func (s Settings) JSConfig() map[string]any {
	config := map[string]any{}
	if url := deref(s.ServerURL); url != "" {
		config["serverUrl"] = url
	} else {
		config["serverZone"] = s.ServerZone
	}
	cookie := map[string]any{"expiration": s.CookieExpiration, "secure": s.SecureCookie}
	if domain := deref(s.CookieDomain); domain != "" {
		cookie["domain"] = domain
	}
	config["cookieOptions"] = cookie
	config["identityStorage"] = s.IdentityStorage
	config["autocapture"] = s.Autocapture
	config["optOut"] = s.OptOut
	config["sessionTimeout"] = s.SessionTimeoutMinutes * 60_000
	if s.MinIDLength != nil {
		config["minIdLength"] = *s.MinIDLength
	}
	config["flushQueueSize"] = s.FlushQueueSize
	config["flushIntervalMillis"] = s.FlushIntervalMillis
	return config
}

// Script returns the Amplitude SDK and amplitude.init(...), or "" without an API key.
// nonce is the CSP nonce, "" for none.
func Script(s Settings, nonce string) template.HTML {
	key := deref(s.APIKey)
	if key == "" {
		return ""
	}
	n := nonceAttribute(nonce)
	src := cmp.Or(deref(s.CustomLibURL), "https://cdn.amplitude.com/script/"+key+".js")
	level := "None"
	if s.Debug {
		level = "Debug"
	}
	return template.HTML(fmt.Sprintf(`<script%s src="%s"></script>
<script%s>
    (function () {
        var config = %s;
        config.logLevel = window.amplitude.Types.LogLevel.%s;
        window.amplitude.init(%s, config);
    })();
</script>`, n, e(src), n, js(s.JSConfig()), level, js(key)))
}

// Render is [Script] with the stored settings and the request's CSP nonce ([vite.CSPNonce], set by
// e.g. laravel-go-security-headers). It fails when the settings can't be read.
func Render(ctx context.Context) (template.HTML, error) {
	s, err := settings.Get[Settings](ctx)
	if err != nil {
		return "", err
	}
	return Script(s, vite.CSPNonce(ctx)), nil
}

var htmlEscaper = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#039;")

// e HTML-escapes text for content and quoted attributes, like Blade's {{ }}.
func e(text string) string { return htmlEscaper.Replace(text) }

func nonceAttribute(nonce string) string {
	if nonce == "" {
		return ""
	}
	return ` nonce="` + e(nonce) + `"`
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

var jsEscaper = strings.NewReplacer("<", `\u003C`, ">", `\u003E`, "&", `\u0026`, "'", `\u0027`)

// js encodes value as JSON safe inside a <script>, like Laravel's Js::from.
func js(value any) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(value) // ponytail: maps, strings and numbers only, they always encode
	return jsEscaper.Replace(strings.TrimSuffix(b.String(), "\n"))
}
