package cipher

type (
	Cipher interface {
		Encrypt(plaintext string) (string, error)
		Decrypt(rawText string) (string, error)
	}
)
