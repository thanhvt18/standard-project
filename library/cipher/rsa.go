package cipher

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"fmt"
)

type (
	RSACipher struct {
		pr *rsa.PrivateKey
		pu *rsa.PublicKey
	}
)

func NewRSACipher(privateKey string) (*RSACipher, error) {
	privateKeyDecode, err := base64.StdEncoding.DecodeString(privateKey)
	if err != nil {
		return nil, fmt.Errorf("decode rsa key failed » Origin Error: %v", err.Error())
	}

	block, _ := pem.Decode(privateKeyDecode)
	if block == nil {
		return nil, errors.New("failed to parse PEM block containing the key")
	}

	priv, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}

	return &RSACipher{
		pr: priv,
		pu: &priv.PublicKey,
	}, nil
}

func (s *RSACipher) Encrypt(plaintext string) (string, error) {
	if s.pu == nil {
		return "", errors.New("public key is nil")
	}

	cipherText, err := rsa.EncryptPKCS1v15(rand.Reader, s.pu, []byte(plaintext))
	if err != nil {
		return "", fmt.Errorf("error EncryptPKCS1v15: %s", err)
	}

	rawText := base64.StdEncoding.EncodeToString(cipherText)
	return rawText, nil
}

func (s *RSACipher) Decrypt(rawText string) (string, error) {
	if s.pr == nil {
		return "", errors.New("private key is nil")
	}

	cipherText, err := base64.StdEncoding.DecodeString(rawText)
	if err != nil {
		return "", fmt.Errorf("error decode base64: %s", rawText)
	}

	dataByte, err := rsa.DecryptPKCS1v15(rand.Reader, s.pr, cipherText)
	if err != nil {
		return "", fmt.Errorf("error DecryptPKCS1v15: %s", err)
	}
	return string(dataByte), nil
}
