package vpn

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/SkyPierIO/skypier-vpn/pkg/utils"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
)

// useConfigFile points the core at a temporary configuration file holding content.
func useConfigFile(t *testing.T, content string) string {
	t.Helper()
	previous := utils.ConfigPath
	utils.ConfigPath = filepath.Join(t.TempDir(), "config.json")
	t.Cleanup(func() { utils.ConfigPath = previous })
	if err := os.WriteFile(utils.ConfigPath, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return utils.ConfigPath
}

func loadPeerID(t *testing.T) peer.ID {
	t.Helper()
	key, err := LoadPrivateKey()
	if err != nil {
		t.Fatalf("LoadPrivateKey: %v", err)
	}
	if key == nil {
		t.Fatal("LoadPrivateKey returned no key and no error")
	}
	id, err := peer.IDFromPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// A missing or invalid key is replaced, and the replacement is the one returned:
// loading again gives the same Peer ID.
func TestAMissingOrInvalidKeyIsReplacedOnce(t *testing.T) {
	notAKey := crypto.ConfigEncodeKey([]byte("not a key"))
	for name, content := range map[string]string{
		"fresh install": `{"nickname":"alice"}`,
		"empty":         `{"nickname":"alice","privateKey":""}`,
		"bad base64":    `{"nickname":"alice","privateKey":"%%%"}`,
		"not a key":     `{"nickname":"alice","privateKey":"` + notAKey + `"}`,
	} {
		t.Run(name, func(t *testing.T) {
			useConfigFile(t, content)

			first := loadPeerID(t)

			if second := loadPeerID(t); second != first {
				t.Errorf("Peer ID changed from %s to %s", first, second)
			}
			config, err := utils.LoadConfiguration(utils.ConfigPath)
			if err != nil || config.Nickname != "alice" {
				t.Errorf("settings lost: nickname=%q err=%v", config.Nickname, err)
			}
		})
	}
}

func TestAValidKeyIsKept(t *testing.T) {
	key := generateMockPrivateKey()
	marshalled, err := crypto.MarshalPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	useConfigFile(t, `{"privateKey":"`+crypto.ConfigEncodeKey(marshalled)+`"}`)
	want, err := peer.IDFromPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}

	if got := loadPeerID(t); got != want {
		t.Errorf("Peer ID = %s, want %s", got, want)
	}
}

// Failing to read the configuration must not rotate the identity.
func TestAnUnreadableConfigurationIsAnError(t *testing.T) {
	const damaged = `{"privateKey":"abc",`
	file := useConfigFile(t, damaged)

	key, err := LoadPrivateKey()

	if err == nil || key != nil {
		t.Errorf("key=%v err=%v, want only an error", key != nil, err)
	}
	if content, _ := os.ReadFile(file); string(content) != damaged {
		t.Errorf("configuration was overwritten: %s", content)
	}
}

// A key that cannot be saved would be a different one on every start.
func TestAKeyThatCannotBeSavedIsAnError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can write to read-only files")
	}
	file := useConfigFile(t, `{}`)
	if err := os.Chmod(file, 0400); err != nil {
		t.Fatal(err)
	}

	key, err := LoadPrivateKey()

	if err == nil || key != nil {
		t.Errorf("key=%v err=%v, want only an error", key != nil, err)
	}
}
