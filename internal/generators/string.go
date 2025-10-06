package generators

import (
	"math/rand"

	"github.com/google/uuid"
	"github.com/teris-io/shortid"
	"go.uber.org/zap"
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

func GetShortId() string {
	id, err := shortid.Generate()
	if err != nil {
		zap.S().Error("cannot generate short id", zap.Error(err))
	}
	return id
}
