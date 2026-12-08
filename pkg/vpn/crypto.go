package vpn

import (
	"crypto/rand"
	"fmt"

	"github.com/SkyPierIO/skypier-vpn/pkg/utils"
	"github.com/libp2p/go-libp2p/core/crypto"
)

// Returns the new Secp256k1 key in crypto.Privkey struct format
// and in the base64 encoded format (for config file)
func generateNewSecp256k1PrivateKey() (crypto.PrivKey, string, error) {
	privKey, _, err := crypto.GenerateSecp256k1Key(rand.Reader)
	if err != nil {
		return nil, "", err
	}
	marshalledPrivKey, err := crypto.MarshalPrivateKey(privKey)
	if err != nil {
		return nil, "", err
	}
	return privKey, crypto.ConfigEncodeKey(marshalledPrivKey), nil
}

func decodePrivateKey(encoded string) (crypto.PrivKey, error) {
	marshalled, err := crypto.ConfigDecodeKey(encoded)
	if err != nil {
		return nil, err
	}
	return crypto.UnmarshalPrivateKey(marshalled)
}

// LoadPrivateKey returns the Peer's stored key. A missing or invalid key is
// replaced by a new one, which is saved first. A configuration that cannot be
// read, or a new key that cannot be saved, is an error, so that the identity does
// not change by accident.
func LoadPrivateKey() (crypto.PrivKey, error) {
	// TODO turn function private
	config, err := utils.LoadConfiguration(utils.ConfigPath)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", utils.ConfigPath, err)
	}

	if config.PrivateKey != "" {
		privKey, err := decodePrivateKey(config.PrivateKey)
		if err == nil {
			return privKey, nil
		}
		p2pLog.Warn("Stored private key is invalid, generating a new one: %v", err)
	}

	privKey, encoded, err := generateNewSecp256k1PrivateKey()
	if err != nil {
		return nil, fmt.Errorf("generating a private key: %w", err)
	}
	config.PrivateKey = encoded
	if err := utils.SaveConfig(config); err != nil {
		return nil, fmt.Errorf("saving the new private key: %w", err)
	}
	return privKey, nil
}
