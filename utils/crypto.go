package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"strings"
)

func EncryptJSON(value interface{}, secret string, prefix string) (string, error) {
	plaintext, err := json.Marshal(value)
	if err != nil {
		return "", err
	}

	gcm, err := newAESGCM(secret)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	encrypted := gcm.Seal(nonce, nonce, plaintext, nil)
	encoded := base64.RawURLEncoding.EncodeToString(encrypted)
	if prefix == "" {
		return encoded, nil
	}
	return prefix + "-" + encoded, nil
}

func DecryptJSON(value string, secret string, destination interface{}) error {
	encoded := value
	if prefixIndex := strings.Index(value, "-"); prefixIndex >= 0 {
		encoded = value[prefixIndex+1:]
	}

	encrypted, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return errors.New("invalid encrypted value")
	}

	gcm, err := newAESGCM(secret)
	if err != nil {
		return err
	}
	if len(encrypted) < gcm.NonceSize() {
		return errors.New("invalid encrypted value")
	}

	nonce, ciphertext := encrypted[:gcm.NonceSize()], encrypted[gcm.NonceSize():]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return errors.New("invalid encrypted value")
	}

	if err := json.Unmarshal(plaintext, destination); err != nil {
		return errors.New("invalid encrypted value")
	}
	return nil
}

func newAESGCM(secret string) (cipher.AEAD, error) {
	key := sha256.Sum256([]byte(secret))
	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
