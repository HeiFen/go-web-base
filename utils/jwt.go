package utils

import (
	"errors"
	"my-go-api/common"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// 定义加密密钥 (实际生产中应该从环境变量或配置文件读取)
// 类似于 Laravel .env 里的 JWT_SECRET
var jwtSecret = []byte(common.Config.Jwt.Secret)

// GenerateToken 生成 JWT
func GenerateToken(userId uint) (string, error) {
	expSecond := common.Config.Jwt.Expire

	// 1. 定义载荷 (Payload)
	claims := jwt.MapClaims{
		"user_id": userId,
		"exp":     time.Now().Add(time.Second * time.Duration(expSecond)).Unix(), // 24小时过期
		"iss":     "my-go-api",                                                   // 签发人
	}

	// 2. 创建token对象
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 3. 使用密钥签名生成字符串
	return token.SignedString(jwtSecret)
}

// ParseToken 解析 JWT
func ParseToken(tokenString string) (float64, error) {
	// 1. 解析token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// 验证签名算法是否是我们预期的 HMAC
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return 0, err
	}

	// 2. 验证 token 是否有效并提取 claims
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// 注意：JSON 数字在 JWT 解析后默认是 float64
		return claims["user_id"].(float64), nil
	}

	return 0, errors.New("invalid token")
}
