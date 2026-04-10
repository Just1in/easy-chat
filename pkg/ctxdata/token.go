package ctxdata

import "github.com/golang-jwt/jwt/v4"

// 这个变量就是作为uid的key使用的，存储在jwt的payload中
const Identify = "easychat"

// 生成jwt的token，其中iat是生成时间，seconds是存活时间
func GenJwtToken(secretKey string, iat, seconds int64, uid string) (string, error) {
	claims := make(jwt.MapClaims)
	claims["exp"] = iat + seconds
	claims["iat"] = iat
	claims[Identify] = uid
	token := jwt.New(jwt.SigningMethodHS256)
	token.Claims = claims

	return token.SignedString([]byte(secretKey))
}
