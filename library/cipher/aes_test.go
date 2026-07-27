package cipher

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestAESCipherMatchesJavaStaticIVFixtures(t *testing.T) {
	const (
		secret    = "short-secret"
		salt      = "fixed-salt"
		plaintext = "Sensitive payroll data"
	)

	tests := []struct {
		name           string
		ivLength       int
		transformation string
		want           string
	}{
		{
			name:           "ctr",
			ivLength:       CTRIVLength,
			transformation: CTRInformation,
			want:           "ojnSO8rGKjaFKjfV9O9NfTWB9ZzVcA==",
		},
		{
			name:           "cbc",
			ivLength:       CBCIVLength,
			transformation: CBCInformation,
			want:           "Ls2uzE+mwzE26zuD7rIkHsx58GJ2r20bEMH1gShD+Ys=",
		},
		{
			name:           "gcm",
			ivLength:       GCMIVLength,
			transformation: GCMInformation,
			want:           "vBteEg5xENWc6jaDiFWle6FgMfqp+EqNlvJ+jbbCm+c5s09c7lI=",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cipher, err := NewAESCipherWithOptions(secret, salt, tt.ivLength, tt.transformation, false)
			if err != nil {
				t.Fatalf("NewAESCipherWithOptions() error = %v", err)
			}

			got, err := cipher.Encrypt(plaintext)
			if err != nil {
				t.Fatalf("Encrypt() error = %v", err)
			}

			if got != tt.want {
				t.Fatalf("Encrypt() = %q, want %q", got, tt.want)
			}

			decrypted, err := cipher.Decrypt(tt.want)
			if err != nil {
				t.Fatalf("Decrypt() error = %v", err)
			}

			if decrypted != plaintext {
				t.Fatalf("Decrypt() = %q, want %q", decrypted, plaintext)
			}
		})
	}
}

func TestAESCipherDefaultUsesRandomIVPrefix(t *testing.T) {
	const plaintext = "Sensitive payroll data"

	cipher, err := NewAESCipher("short-secret")
	if err != nil {
		t.Fatalf("NewAESCipher() error = %v", err)
	}

	first, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt() first error = %v", err)
	}

	second, err := cipher.Encrypt(plaintext)
	if err != nil {
		t.Fatalf("Encrypt() second error = %v", err)
	}

	if first == second {
		t.Fatalf("Encrypt() produced the same ciphertext twice with random IV enabled")
	}

	raw, err := base64.StdEncoding.DecodeString(first)
	if err != nil {
		t.Fatalf("DecodeString() error = %v", err)
	}

	if got, want := len(raw), CTRIVLength+len([]byte(plaintext)); got != want {
		t.Fatalf("encrypted payload length = %d, want %d", got, want)
	}

	decrypted, err := cipher.Decrypt(first)
	if err != nil {
		t.Fatalf("Decrypt() error = %v", err)
	}

	if decrypted != plaintext {
		t.Fatalf("Decrypt() = %q, want %q", decrypted, plaintext)
	}
}

func TestAESCipherRejectsInvalidTransformation(t *testing.T) {
	_, err := NewAESCipherWithOptions("short-secret", "", CTRIVLength, "AES/ECB/NoPadding", true)
	if err == nil {
		t.Fatal("NewAESCipherWithOptions() error = nil, want error")
	}

	if !strings.Contains(err.Error(), "unsupported AES transformation") {
		t.Fatalf("error = %q, want unsupported transformation", err.Error())
	}
}
