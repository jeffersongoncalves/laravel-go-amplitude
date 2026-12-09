package amplitude_test

import (
	"html/template"
	"reflect"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"
	"go.laravel.com/vite"

	settings "github.com/jeffersongoncalves/laravel-go-settings"

	amplitude "github.com/jeffersongoncalves/laravel-go-amplitude"
)

func equal(t *testing.T, got template.HTML, want string) {
	t.Helper()
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}

func settingsWithKey() amplitude.Settings {
	s := amplitude.Settings{}.Defaults()
	s.APIKey = new("key123")
	return s
}

func TestBuildsTheInitConfig(t *testing.T) {
	config := settingsWithKey().JSConfig()
	if config["serverZone"] != "US" || config["sessionTimeout"] != int64(1_800_000) {
		t.Fatalf("config = %v", config)
	}
	if !reflect.DeepEqual(config["cookieOptions"], map[string]any{"expiration": int64(365), "secure": false}) {
		t.Fatalf("cookieOptions = %v", config["cookieOptions"])
	}
	if _, ok := config["minIdLength"]; ok {
		t.Fatal("minIdLength set")
	}

	s := settingsWithKey()
	s.ServerURL = new("https://proxy.example.com")
	s.CookieDomain = new(".example.com")
	s.MinIDLength = new(int64(5))
	config = s.JSConfig()
	if _, ok := config["serverZone"]; ok || config["serverUrl"] != "https://proxy.example.com" || config["minIdLength"] != int64(5) {
		t.Fatalf("config = %v", config)
	}
	if config["cookieOptions"].(map[string]any)["domain"] != ".example.com" {
		t.Fatalf("cookieOptions = %v", config["cookieOptions"])
	}
}

func TestRendersSDKAndInit(t *testing.T) {
	s := settingsWithKey()
	html := string(amplitude.Script(s, "n"))
	if !strings.HasPrefix(html, `<script nonce="n" src="https://cdn.amplitude.com/script/key123.js"></script>`) ||
		!strings.Contains(html, "LogLevel.None;") || !strings.Contains(html, `window.amplitude.init("key123", config);`) {
		t.Fatal(html)
	}

	s.Debug = true
	s.CustomLibURL = new("/js/amplitude.js")
	html = string(amplitude.Script(s, ""))
	if !strings.HasPrefix(html, `<script src="/js/amplitude.js">`) || !strings.Contains(html, "LogLevel.Debug;") {
		t.Fatal(html)
	}
	equal(t, amplitude.Script(amplitude.Settings{}.Defaults(), ""), "")
}

func TestEscapesValuesInsideTheScript(t *testing.T) {
	s := settingsWithKey()
	s.APIKey = new("</script><b>'&")
	html := string(amplitude.Script(s, ""))
	if !strings.Contains(html, `window.amplitude.init("\u003C/script\u003E\u003Cb\u003E\u0027\u0026", config);`) {
		t.Fatal(html)
	}
}

func TestRenderReadsTheStoredSettingsAndTheNonce(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{
		Drivers:  []db.Driver{sqlite.Driver},
		Packages: []laravel.Package{settings.New()},
	}, laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite::memory:"}), laraveltest.RefreshDatabase)
	ctx := vite.WithCSPNonce(client.Context(), "n")

	html, err := amplitude.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, "")

	configured := settingsWithKey()
	if err := settings.Save(ctx, configured); err != nil {
		t.Fatal(err)
	}
	html, err = amplitude.Render(ctx)
	if err != nil {
		t.Fatal(err)
	}
	equal(t, html, string(amplitude.Script(configured, "n")))
	if html == "" {
		t.Fatal("nothing rendered")
	}
}
