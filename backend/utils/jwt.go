package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/cast"

	"easyload/config"
)

type Claims struct {
	AdminID  uint   `json:"admin_id"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken 生成管理员JWT Token
func GenerateToken(adminID uint, username string) (string, error) {
	cfg := config.Cfg
	claims := Claims{
		AdminID:  adminID,
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.JWT.ExpireHour) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			Issuer:    "easyload",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(cfg.JWT.Secret))
}

// ParseToken 解析JWT Token
func ParseToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Cfg.JWT.Secret), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, jwt.ErrSignatureInvalid
}

// GenerateDownloadToken 生成下载专用Token
func GenerateDownloadToken(toolID, versionID uint, ip string) (string, error) {
	cfg := config.Cfg
	claims := jwt.RegisteredClaims{
		Subject:   cast.ToString(versionID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(cfg.Download.TokenExpireMinute) * time.Minute)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		Issuer:    "easyload-download",
	}
	// 自定义payload
	type DownloadClaims struct {
		ToolID    uint   `json:"tid"`
		VersionID uint   `json:"vid"`
		IP        string `json:"ip"`
		jwt.RegisteredClaims
	}
	dc := DownloadClaims{
		ToolID:          toolID,
		VersionID:       versionID,
		IP:              ip,
		RegisteredClaims: claims,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, dc)
	return token.SignedString([]byte(cfg.JWT.Secret + "-download"))
}

// ParseDownloadToken 解析下载Token
func ParseDownloadToken(tokenString string) (toolID, versionID uint, ip string, err error) {
	type DownloadClaims struct {
		ToolID    uint   `json:"tid"`
		VersionID uint   `json:"vid"`
		IP        string `json:"ip"`
		jwt.RegisteredClaims
	}
	token, err := jwt.ParseWithClaims(tokenString, &DownloadClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Cfg.JWT.Secret + "-download"), nil
	})
	if err != nil {
		return 0, 0, "", err
	}
	if dc, ok := token.Claims.(*DownloadClaims); ok && token.Valid {
		return dc.ToolID, dc.VersionID, dc.IP, nil
	}
	return 0, 0, "", jwt.ErrSignatureInvalid
}
