// Package hash 封装密码哈希（bcrypt，cost=12）。
package hash

import "golang.org/x/crypto/bcrypt"

const cost = 12

func HashPassword(plain string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(plain), cost)
	return string(b), err
}

func CheckPassword(hashStr, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashStr), []byte(plain)) == nil
}
