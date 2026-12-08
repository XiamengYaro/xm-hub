package frp

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

const secretPrefix = "enc:v1:"

type secretBox struct {
	mu      sync.Mutex
	keyPath string
	key     []byte
}

func newSecretBox(dataDir string) *secretBox {
	return &secretBox{
		keyPath: filepath.Join(dataDir, ".frp_key"),
	}
}

func (b *secretBox) loadOrCreateKey() ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.key) == 32 {
		return b.key, nil
	}

	raw, err := os.ReadFile(b.keyPath)
	if err == nil {
		if decoded, decErr := base64.RawStdEncoding.DecodeString(strings.TrimSpace(string(raw))); decErr == nil && len(decoded) == 32 {
			b.key = decoded
			return b.key, nil
		}
		if len(raw) == 32 {
			b.key = raw
			return b.key, nil
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}

	if err := os.MkdirAll(filepath.Dir(b.keyPath), 0o755); err != nil {
		return nil, err
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	encoded := base64.RawStdEncoding.EncodeToString(key)
	if err := os.WriteFile(b.keyPath, []byte(encoded), 0o600); err != nil {
		return nil, err
	}
	b.key = key
	return b.key, nil
}

// EncryptSecret encrypts non-empty plaintext using AES-256-GCM keyed by .frp_key.
func (b *secretBox) EncryptSecret(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	if strings.HasPrefix(plain, secretPrefix) {
		return plain, nil
	}
	key, err := b.loadOrCreateKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	sealed := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return secretPrefix + base64.RawStdEncoding.EncodeToString(sealed), nil
}

// DecryptSecret decrypts enc:v1: ciphertext and passes through legacy/env plaintext unchanged.
func (b *secretBox) DecryptSecret(val string) (string, error) {
	if val == "" || !strings.HasPrefix(val, secretPrefix) {
		return val, nil
	}
	key, err := b.loadOrCreateKey()
	if err != nil {
		return "", err
	}
	payload, err := base64.RawStdEncoding.DecodeString(strings.TrimPrefix(val, secretPrefix))
	if err != nil {
		return "", fmt.Errorf("decode encrypted secret: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(payload) < gcm.NonceSize() {
		return "", errors.New("corrupted encrypted secret payload")
	}
	nonce := payload[:gcm.NonceSize()]
	ciphertext := payload[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt secret failed: %w", err)
	}
	return string(plain), nil
}
