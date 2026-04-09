package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(p string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(p), 14)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

func CheckPassword(p, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(p))
}
