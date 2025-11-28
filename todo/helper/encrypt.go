package helper

import "golang.org/x/crypto/bcrypt"

func Encrypt(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

// Compare verifies a plaintext password against a bcrypt hash.
func Compare(hashedPassword, candidate string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(candidate))
}
