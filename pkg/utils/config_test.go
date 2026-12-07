package utils

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const storedKey = "CAISIH-not-a-real-key"

// useConfigFile points the config handlers at a temporary file holding content.
func useConfigFile(t *testing.T, content string) string {
	t.Helper()
	previous := ConfigPath
	ConfigPath = filepath.Join(t.TempDir(), "config.json")
	t.Cleanup(func() { ConfigPath = previous })
	if err := os.WriteFile(ConfigPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return ConfigPath
}

func captureLog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var logged bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&logged)
	t.Cleanup(func() { log.SetOutput(previous) })
	return &logged
}

func serve(handler gin.HandlerFunc, method, body string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Handle(method, "/", handler)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(method, "/", strings.NewReader(body)))
	return rec
}

func keyOnDisk(t *testing.T, file string) string {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var saved map[string]any
	if err := json.Unmarshal(content, &saved); err != nil {
		t.Fatal(err)
	}
	key, _ := saved["privateKey"].(string)
	return key
}

func TestGetConfigurationNeverRevealsThePrivateKey(t *testing.T) {
	useConfigFile(t, `{"nickname":"alice","privateKey":"`+storedKey+`"}`)
	logged := captureLog(t)

	rec := serve(GetConfiguration, http.MethodGet, "")

	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "alice") {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), storedKey) || strings.Contains(rec.Body.String(), "privateKey") {
		t.Errorf("response exposes the private key: %s", rec.Body)
	}
	if strings.Contains(logged.String(), storedKey) {
		t.Errorf("log exposes the private key: %s", logged)
	}
}

func TestSavingSettingsWithoutAKeyKeepsTheStoredKey(t *testing.T) {
	for _, body := range []string{`{"nickname":"bob"}`, `{"nickname":"bob","privateKey":""}`} {
		file := useConfigFile(t, `{"nickname":"alice","privateKey":"`+storedKey+`"}`)

		rec := serve(UpdateConfiguration, http.MethodPost, body)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status=%d body=%s", body, rec.Code, rec.Body)
		}
		if got := keyOnDisk(t, file); got != storedKey {
			t.Errorf("%s: stored key = %q, want it unchanged", body, got)
		}
	}
}

// Writing a keyless config over an unreadable one would destroy the identity.
func TestSavingSettingsFailsWhenTheStoredKeyCannotBeRead(t *testing.T) {
	const damaged = `{"privateKey":"` + storedKey + `",`
	file := useConfigFile(t, damaged)

	rec := serve(UpdateConfiguration, http.MethodPost, `{"nickname":"bob"}`)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status=%d, want 500", rec.Code)
	}
	if content, _ := os.ReadFile(file); string(content) != damaged {
		t.Errorf("config file was overwritten: %s", content)
	}
}

func TestInvalidSettingsAreNotLogged(t *testing.T) {
	useConfigFile(t, `{}`)
	logged := captureLog(t)

	serve(UpdateConfiguration, http.MethodPost, `{"privateKey":"`+storedKey+`","logLevel":5}`)

	if strings.Contains(logged.String(), storedKey) {
		t.Errorf("log exposes the private key: %s", logged)
	}
}

func TestConfigurationFileIsOnlyReadableByItsOwner(t *testing.T) {
	fresh := filepath.Join(t.TempDir(), "config.json")
	existing := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(existing, []byte(`{}`), 0600); err != nil {
		t.Fatal(err)
	}
	// Set explicitly, so the umask cannot hide the problem.
	if err := os.Chmod(existing, 0664); err != nil {
		t.Fatal(err)
	}

	for _, file := range []string{fresh, existing} {
		if err := InitConfiguration(file); err != nil {
			t.Fatal(err)
		}
		info, err := os.Stat(file)
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode().Perm(); got != 0600 {
			t.Errorf("mode = %o, want 600", got)
		}
	}
}
