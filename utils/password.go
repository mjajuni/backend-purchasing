package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(p string) string {
	h, _ := bcrypt.GenerateFromPassword([]byte(p), 12)
	return string(h)
}

func ComparePassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}
