package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"

	"golang.org/x/crypto/argon2"
)

// HashPassword stores an Argon2id hash. The parameters are encoded in the result.
func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	sum := argon2.IDKey([]byte(password), salt, 2, 64*1024, 2, 32)
	return fmt.Sprintf("argon2id$v=19$m=65536,t=2,p=2$%s$%s",
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(sum)), nil
}

// VerifyPassword compares a password with a stored Argon2id hash.
func VerifyPassword(password, encoded string) bool {
	parts := splitHash(encoded)
	if parts == nil {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[0])
	if err != nil {
		return false
	}
	want, err := base64.RawStdEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	sum := argon2.IDKey([]byte(password), salt, 2, 64*1024, 2, 32)
	return hmac.Equal(sum, want)
}

func splitHash(encoded string) []string {
	const prefix = "argon2id$v=19$m=65536,t=2,p=2$"
	if len(encoded) <= len(prefix) || encoded[:len(prefix)] != prefix {
		return nil
	}
	rest := encoded[len(prefix):]
	for i := 0; i < len(rest); i++ {
		if rest[i] == '$' {
			return []string{rest[:i], rest[i+1:]}
		}
	}
	return nil
}

// Encrypt seals plaintext with AES-GCM. The key must be 32 bytes.
func Encrypt(key, plaintext []byte) (string, error) {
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
	sealed := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.RawStdEncoding.EncodeToString(sealed), nil
}

// Decrypt reverses Encrypt.
func Decrypt(key []byte, encoded string) ([]byte, error) {
	raw, err := base64.RawStdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(raw) < gcm.NonceSize() {
		return nil, fmt.Errorf("ciphertext is too short")
	}
	nonce, body := raw[:gcm.NonceSize()], raw[gcm.NonceSize():]
	return gcm.Open(nil, nonce, body, nil)
}

// Token returns a URL-safe random token and its SHA-256 hex digest.
func Token(bytes int) (raw, hash string, err error) {
	buf := make([]byte, bytes)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(sum[:]), nil
}

// HashToken hashes a token the same way Token does.
func HashToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// SignHMAC returns the hex HMAC-SHA256 of payload.
func SignHMAC(secret, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// VerifyHMAC compares a hex signature in constant time.
func VerifyHMAC(secret, payload, signature string) bool {
	expected := SignHMAC(secret, payload)
	return hmac.Equal([]byte(expected), []byte(signature))
}

// DailyIPHash avoids storing raw IP addresses.
func DailyIPHash(ip, day string, key []byte) string {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(day))
	_, _ = mac.Write([]byte("|"))
	_, _ = mac.Write([]byte(ip))
	return hex.EncodeToString(mac.Sum(nil))
}

// MockAddress builds a deterministic public-looking TRON address.
// It is not derived from a private key and cannot receive mainnet funds.
func MockAddress(index int, key []byte) string {
	mac := hmac.New(sha256.New, key)
	_, _ = fmt.Fprintf(mac, "mock-address-%d", index)
	sum := mac.Sum(nil)
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	buf := make([]byte, 33)
	for i := range buf {
		buf[i] = alphabet[int(sum[i%len(sum)])%len(alphabet)]
	}
	return "T" + string(buf)
}
