package redis

import (
	"crypto/rand"
	"encoding/hex"
)

// generateToken 生成唯一的token
func generateToken() string {
	b := make([]byte, 16)
	rand.Read(b)
	return hex.EncodeToString(b)
}
