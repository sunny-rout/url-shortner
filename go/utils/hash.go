package utils

import (
	"crypto/md5"
)

const base62Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func GenerateShortCode(url string) string {
	hash := md5.Sum([]byte(url))
	// Use first 6 bytes of MD5 hash, map to base62
	var code [6]byte
	for i := 0; i < 6; i++ {
		code[i] = base62Chars[hash[i]%62]
	}
	return string(code[:])
}
