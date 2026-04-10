package encrypt

import (
	"crypto/md5"
	"encoding/hex"
	"golang.org/x/crypto/bcrypt"
)

// Md5加密，暂时没用到
func Md5(str []byte) string {
	h := md5.New()
	h.Write(str)
	return hex.EncodeToString(h.Sum(nil))
}

// hash加密，基于bcrypt算法
func GenPasswordHash(password []byte) ([]byte, error) {
	//return bcrypt.GenerateFromPassword(password, bcrypt.DefaultCost)
	return []byte(Md5(password)), nil
}

// hash校验
func ValidatePasswordHash(password string, hashed string) bool {
	if err := bcrypt.CompareHashAndPassword([]byte(hashed), []byte(password)); err != nil {
		return false
	}
	return true
}
