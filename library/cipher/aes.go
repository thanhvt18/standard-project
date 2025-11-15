package cipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
)

type AESCTRCipher struct {
	key []byte
}

func NewAESCTRCipher(keyStr string) (*AESCTRCipher, error) {
	if len(keyStr) == 0 {
		return nil, errors.New("aes_ctr key not found")
	}

	key, err := base64.StdEncoding.DecodeString(keyStr)
	if err != nil {
		return nil, fmt.Errorf("error decode base 64: %s", err)
	}

	_, err = aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("error init cipher failed: %s", err)
	}

	return &AESCTRCipher{
		key: key,
	}, nil
}

func (c *AESCTRCipher) Encrypt(plaintext string) (string, error) {
	iv := make([]byte, aes.BlockSize)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", fmt.Errorf("error init IV failed: %s", err)
	}

	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", fmt.Errorf("error init cipher failed: %s", err)
	}

	cipherText := make([]byte, aes.BlockSize+len(plaintext))
	for i := 0; i < aes.BlockSize; i++ {
		cipherText[i] = iv[i]
	}

	stream := cipher.NewCTR(block, iv)
	stream.XORKeyStream(cipherText[aes.BlockSize:], []byte(plaintext))

	rawText := base64.StdEncoding.EncodeToString(cipherText)
	return rawText, nil
}

func (c *AESCTRCipher) Decrypt(rawText string) (string, error) {
	cipherText, err := base64.StdEncoding.DecodeString(rawText)
	if err != nil {
		return "", fmt.Errorf("error base64 decode string failed: %s", err)
	}

	block, err := aes.NewCipher(c.key)
	if err != nil {
		return "", fmt.Errorf("error init cipher failed: %s", err)
	}

	if len(cipherText) < aes.BlockSize {
		return "", errors.New("cipherText block size is too short")
	}

	iv := cipherText[:aes.BlockSize]
	cipherText = cipherText[aes.BlockSize:]

	stream := cipher.NewCTR(block, iv)
	stream.XORKeyStream(cipherText, cipherText)

	return string(cipherText), nil
}
