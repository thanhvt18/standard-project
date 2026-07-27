package cipher

import (
	"crypto/aes"
	stdcipher "crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

const (
	GCMInformation = "AES/GCM/NoPadding"
	GCMIVLength    = 12
	GCMTagLength   = 128

	CTRInformation = "AES/CTR/NoPadding"
	CTRIVLength    = aes.BlockSize

	CBCInformation = "AES/CBC/PKCS5Padding"
	CBCIVLength    = aes.BlockSize
)

type aesMode int

const (
	aesModeCTR aesMode = iota
	aesModeCBC
	aesModeGCM
)

type AESCipher struct {
	block          stdcipher.Block
	transformation string
	ivLength       int
	useRandomIV    bool
	staticIV       []byte
}

func NewAESCipher(secretKeyStr string) (*AESCipher, error) {
	return NewAESCipherWithOptions(secretKeyStr, "", CTRIVLength, CTRInformation, true)
}

func NewAESCipherWithTransformation(secretKeyStr string, ivLength int, transformation string) (*AESCipher, error) {
	return NewAESCipherWithOptions(secretKeyStr, "", ivLength, transformation, true)
}

func NewAESCipherWithSalt(secretKeyStr string, saltStr string) (*AESCipher, error) {
	return NewAESCipherWithOptions(secretKeyStr, saltStr, CTRIVLength, CTRInformation, false)
}

func NewAESCipherWithOptions(secretKeyStr string, saltStr string, ivLength int, transformation string, useRandomIV bool) (*AESCipher, error) {
	key := make([]byte, 32)
	copy(key, []byte(secretKeyStr))

	return newAESCipher(key, saltStr, ivLength, transformation, useRandomIV)
}

func (c *AESCipher) Encrypt(plaintext string) (string, error) {
	iv, err := c.iv()
	if err != nil {
		return "", fmt.Errorf("error while encrypting data: %w", err)
	}

	encryptedBytes, err := c.encryptBytes([]byte(plaintext), iv)
	if err != nil {
		return "", fmt.Errorf("error while encrypting data: %w", err)
	}

	if c.useRandomIV {
		payload := make([]byte, 0, len(iv)+len(encryptedBytes))
		payload = append(payload, iv...)
		payload = append(payload, encryptedBytes...)
		return base64.StdEncoding.EncodeToString(payload), nil
	}

	return base64.StdEncoding.EncodeToString(encryptedBytes), nil
}

func (c *AESCipher) Decrypt(rawText string) (string, error) {
	decodedBytes, err := base64.StdEncoding.DecodeString(rawText)
	if err != nil {
		return "", fmt.Errorf("invalid Base64 input or data format: %w", err)
	}

	iv, cipherBytes, err := c.splitEncryptedPayload(decodedBytes)
	if err != nil {
		return "", err
	}

	decryptedBytes, err := c.decryptBytes(cipherBytes, iv)
	if err != nil {
		return "", fmt.Errorf("error while decrypting data: %w", err)
	}

	return string(decryptedBytes), nil
}

func newAESCipher(key []byte, saltStr string, ivLength int, transformation string, useRandomIV bool) (*AESCipher, error) {
	mode, err := parseAESTransformation(transformation)
	if err != nil {
		return nil, err
	}

	if err := validateAESIVLength(mode, ivLength); err != nil {
		return nil, err
	}

	keyCopy := append([]byte(nil), key...)
	block, err := aes.NewCipher(keyCopy)
	if err != nil {
		return nil, fmt.Errorf("error init cipher failed: %w", err)
	}

	aesCipher := &AESCipher{
		block:          block,
		transformation: transformation,
		ivLength:       ivLength,
		useRandomIV:    useRandomIV,
	}

	if !useRandomIV {
		aesCipher.staticIV = make([]byte, ivLength)
		if saltStr != "" {
			copy(aesCipher.staticIV, []byte(saltStr))
		}
	}

	return aesCipher, nil
}

func parseAESTransformation(transformation string) (aesMode, error) {
	switch transformation {
	case CTRInformation:
		return aesModeCTR, nil
	case CBCInformation:
		return aesModeCBC, nil
	case GCMInformation:
		return aesModeGCM, nil
	default:
		return 0, fmt.Errorf("unsupported AES transformation: %s", transformation)
	}
}

func validateAESIVLength(mode aesMode, ivLength int) error {
	if ivLength <= 0 {
		return fmt.Errorf("invalid AES IV length: %d", ivLength)
	}

	switch mode {
	case aesModeCTR, aesModeCBC:
		if ivLength != aes.BlockSize {
			return fmt.Errorf("invalid AES IV length: %d, want %d", ivLength, aes.BlockSize)
		}
	}

	return nil
}

func (c *AESCipher) iv() ([]byte, error) {
	if !c.useRandomIV {
		return append([]byte(nil), c.staticIV...), nil
	}

	iv := make([]byte, c.ivLength)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return nil, fmt.Errorf("error init IV failed: %w", err)
	}

	return iv, nil
}

func (c *AESCipher) splitEncryptedPayload(decodedBytes []byte) ([]byte, []byte, error) {
	if !c.useRandomIV {
		return append([]byte(nil), c.staticIV...), decodedBytes, nil
	}

	if len(decodedBytes) < c.ivLength {
		return nil, nil, errors.New("invalid encrypted data length: content is shorter than IV length")
	}

	iv := append([]byte(nil), decodedBytes[:c.ivLength]...)
	return iv, decodedBytes[c.ivLength:], nil
}

func (c *AESCipher) encryptBytes(plainBytes []byte, iv []byte) ([]byte, error) {
	switch c.transformation {
	case CTRInformation:
		cipherBytes := make([]byte, len(plainBytes))
		stream := stdcipher.NewCTR(c.block, iv)
		stream.XORKeyStream(cipherBytes, plainBytes)
		return cipherBytes, nil
	case CBCInformation:
		paddedBytes := pkcs5Pad(plainBytes, aes.BlockSize)
		cipherBytes := make([]byte, len(paddedBytes))
		stdcipher.NewCBCEncrypter(c.block, iv).CryptBlocks(cipherBytes, paddedBytes)
		return cipherBytes, nil
	case GCMInformation:
		gcm, err := stdcipher.NewGCMWithNonceSize(c.block, len(iv))
		if err != nil {
			return nil, fmt.Errorf("error init GCM failed: %w", err)
		}
		return gcm.Seal(nil, iv, plainBytes, nil), nil
	default:
		return nil, fmt.Errorf("unsupported AES transformation: %s", c.transformation)
	}
}

func (c *AESCipher) decryptBytes(cipherBytes []byte, iv []byte) ([]byte, error) {
	switch c.transformation {
	case CTRInformation:
		plainBytes := make([]byte, len(cipherBytes))
		stream := stdcipher.NewCTR(c.block, iv)
		stream.XORKeyStream(plainBytes, cipherBytes)
		return plainBytes, nil
	case CBCInformation:
		if len(cipherBytes) == 0 || len(cipherBytes)%aes.BlockSize != 0 {
			return nil, errors.New("invalid CBC ciphertext length")
		}

		paddedBytes := make([]byte, len(cipherBytes))
		stdcipher.NewCBCDecrypter(c.block, iv).CryptBlocks(paddedBytes, cipherBytes)
		return pkcs5Unpad(paddedBytes, aes.BlockSize)
	case GCMInformation:
		gcm, err := stdcipher.NewGCMWithNonceSize(c.block, len(iv))
		if err != nil {
			return nil, fmt.Errorf("error init GCM failed: %w", err)
		}
		return gcm.Open(nil, iv, cipherBytes, nil)
	default:
		return nil, fmt.Errorf("unsupported AES transformation: %s", c.transformation)
	}
}

func pkcs5Pad(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	if padding == 0 {
		padding = blockSize
	}

	padded := make([]byte, len(data)+padding)
	copy(padded, data)
	for i := len(data); i < len(padded); i++ {
		padded[i] = byte(padding)
	}

	return padded
}

func pkcs5Unpad(data []byte, blockSize int) ([]byte, error) {
	if len(data) == 0 || len(data)%blockSize != 0 {
		return nil, errors.New("invalid PKCS5 padding length")
	}

	padding := int(data[len(data)-1])
	if padding == 0 || padding > blockSize || padding > len(data) {
		return nil, errors.New("invalid PKCS5 padding")
	}

	for _, b := range data[len(data)-padding:] {
		if int(b) != padding {
			return nil, errors.New("invalid PKCS5 padding")
		}
	}

	return data[:len(data)-padding], nil
}
