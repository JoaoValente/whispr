package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"io"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/blowfish"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/scrypt"
)

type EncryptionService struct {
	key       []byte
	rsaPrivKey *rsa.PrivateKey
	rsaPubKey  *rsa.PublicKey
}

type Algorithm string

const (
	// Symmetric encryption algorithms
	AES256        Algorithm = "AES256"
	ChaCha20Poly1305 Algorithm = "ChaCha20Poly1305"
	Blowfish      Algorithm = "Blowfish"
	
	// Asymmetric encryption
	RSA2048       Algorithm = "RSA2048"
	
	// Hashing algorithms
	SHA256        Algorithm = "SHA256"
	SHA512        Algorithm = "SHA512"
	MD5           Algorithm = "MD5"
	Bcrypt        Algorithm = "Bcrypt"
	Scrypt        Algorithm = "Scrypt"
)

func NewEncryptionService(secretKey string) (*EncryptionService, error) {
	hash := sha256.Sum256([]byte(secretKey))
	
	// Generate RSA key pair
	rsaPrivKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	
	return &EncryptionService{
		key:        hash[:],
		rsaPrivKey: rsaPrivKey,
		rsaPubKey:  &rsaPrivKey.PublicKey,
	}, nil
}

// AES-256-GCM encryption
func (e *EncryptionService) EncryptAES(plaintext string) (string, error) {
	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

func (e *EncryptionService) DecryptAES(ciphertext string) (string, error) {
	data, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(e.key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertext_bytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext_bytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// ChaCha20-Poly1305 encryption (modern, fast alternative to AES)
func (e *EncryptionService) EncryptChaCha20(plaintext string) (string, error) {
	aead, err := chacha20poly1305.New(e.key[:32]) // ChaCha20 uses 32-byte keys
	if err != nil {
		return "", err
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := aead.Seal(nonce, nonce, []byte(plaintext), nil)
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

func (e *EncryptionService) DecryptChaCha20(ciphertext string) (string, error) {
	data, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	aead, err := chacha20poly1305.New(e.key[:32])
	if err != nil {
		return "", err
	}

	nonceSize := aead.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext too short")
	}

	nonce, ciphertext_bytes := data[:nonceSize], data[nonceSize:]
	plaintext, err := aead.Open(nil, nonce, ciphertext_bytes, nil)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// Blowfish encryption
func (e *EncryptionService) EncryptBlowfish(plaintext string) (string, error) {
	cipher, err := blowfish.NewCipher(e.key[:56]) // Blowfish uses up to 56-byte keys
	if err != nil {
		return "", err
	}

	// Pad the plaintext to be a multiple of the block size
	blockSize := cipher.BlockSize()
	padding := blockSize - len(plaintext)%blockSize
	padtext := plaintext
	for i := 0; i < padding; i++ {
		padtext += string(byte(padding))
	}

	ciphertext := make([]byte, len(padtext))
	for i := 0; i < len(padtext); i += blockSize {
		cipher.Encrypt(ciphertext[i:i+blockSize], []byte(padtext)[i:i+blockSize])
	}

	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

func (e *EncryptionService) DecryptBlowfish(ciphertext string) (string, error) {
	data, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	cipher, err := blowfish.NewCipher(e.key[:56])
	if err != nil {
		return "", err
	}

	blockSize := cipher.BlockSize()
	plaintext := make([]byte, len(data))
	
	for i := 0; i < len(data); i += blockSize {
		cipher.Decrypt(plaintext[i:i+blockSize], data[i:i+blockSize])
	}

	// Remove padding
	padding := int(plaintext[len(plaintext)-1])
	return string(plaintext[:len(plaintext)-padding]), nil
}

// RSA encryption
func (e *EncryptionService) EncryptRSA(plaintext string) (string, error) {
	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, e.rsaPubKey, []byte(plaintext))
	if err != nil {
		return "", err
	}
	return base64.URLEncoding.EncodeToString(ciphertext), nil
}

func (e *EncryptionService) DecryptRSA(ciphertext string) (string, error) {
	data, err := base64.URLEncoding.DecodeString(ciphertext)
	if err != nil {
		return "", err
	}

	plaintext, err := rsa.DecryptPKCS1v15(rand.Reader, e.rsaPrivKey, data)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// Get RSA public key in PEM format
func (e *EncryptionService) GetRSAPublicKeyPEM() (string, error) {
	pubKeyBytes, err := x509.MarshalPKIXPublicKey(e.rsaPubKey)
	if err != nil {
		return "", err
	}

	pubKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubKeyBytes,
	})

	return string(pubKeyPEM), nil
}

// Hash functions
func (e *EncryptionService) HashSHA256(data string) string {
	hash := sha256.Sum256([]byte(data))
	return base64.URLEncoding.EncodeToString(hash[:])
}

func (e *EncryptionService) HashSHA512(data string) string {
	hash := sha512.Sum512([]byte(data))
	return base64.URLEncoding.EncodeToString(hash[:])
}

func (e *EncryptionService) HashMD5(data string) string {
	hash := md5.Sum([]byte(data))
	return base64.URLEncoding.EncodeToString(hash[:])
}

// Password hashing with bcrypt
func (e *EncryptionService) HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func (e *EncryptionService) CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// Scrypt password hashing (more secure than bcrypt)
func (e *EncryptionService) HashPasswordScrypt(password string, salt []byte) (string, error) {
	if salt == nil {
		salt = make([]byte, 16)
		if _, err := io.ReadFull(rand.Reader, salt); err != nil {
			return "", err
		}
	}

	hash, err := scrypt.Key([]byte(password), salt, 32768, 8, 1, 32)
	if err != nil {
		return "", err
	}

	// Combine salt and hash
	result := append(salt, hash...)
	return base64.URLEncoding.EncodeToString(result), nil
}

func (e *EncryptionService) CheckPasswordScrypt(password, encodedHash string) bool {
	data, err := base64.URLEncoding.DecodeString(encodedHash)
	if err != nil {
		return false
	}

	if len(data) < 16 {
		return false
	}

	salt := data[:16]
	storedHash := data[16:]

	hash, err := scrypt.Key([]byte(password), salt, 32768, 8, 1, 32)
	if err != nil {
		return false
	}

	// Compare hashes
	if len(hash) != len(storedHash) {
		return false
	}

	for i := range hash {
		if hash[i] != storedHash[i] {
			return false
		}
	}

	return true
}

// Encrypt message with specified algorithm
func (e *EncryptionService) EncryptMessage(message string, algorithm Algorithm) (string, error) {
	switch algorithm {
	case AES256:
		return e.EncryptAES(message)
	case ChaCha20Poly1305:
		return e.EncryptChaCha20(message)
	case Blowfish:
		return e.EncryptBlowfish(message)
	case RSA2048:
		return e.EncryptRSA(message)
	case SHA256:
		return e.HashSHA256(message), nil
	case SHA512:
		return e.HashSHA512(message), nil
	case MD5:
		return e.HashMD5(message), nil
	default:
		return "", errors.New("unsupported encryption algorithm")
	}
}

// Decrypt message (only works for symmetric and asymmetric encryption)
func (e *EncryptionService) DecryptMessage(encryptedMessage string, algorithm Algorithm) (string, error) {
	switch algorithm {
	case AES256:
		return e.DecryptAES(encryptedMessage)
	case ChaCha20Poly1305:
		return e.DecryptChaCha20(encryptedMessage)
	case Blowfish:
		return e.DecryptBlowfish(encryptedMessage)
	case RSA2048:
		return e.DecryptRSA(encryptedMessage)
	default:
		return "", errors.New("decryption not supported for this algorithm")
	}
}

// Generate a random salt
func GenerateSalt(size int) ([]byte, error) {
	salt := make([]byte, size)
	_, err := io.ReadFull(rand.Reader, salt)
	return salt, err
}

// Generate a secure random key
func GenerateKey(size int) ([]byte, error) {
	key := make([]byte, size)
	_, err := io.ReadFull(rand.Reader, key)
	return key, err
}
