package generators

import (
	"math/rand"

	"github.com/google/uuid"
)

var charsets = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

func GetString(length int) string {
	bytes := make([]byte, length)
	for i := range bytes {
		bytes[i] = charsets[rand.Intn(len(charsets))]
	}
	return string(bytes)
}

func GetUUID() string {
	return uuid.New().String()
}
