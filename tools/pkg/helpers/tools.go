package helpers

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"math/rand"
	"time"

	"github.com/gofrs/uuid/v5"
)

// Md5Hash calculate md5 hash of string
func Md5Hash(s string) string {
	data := []byte(s)
	return fmt.Sprintf("%x", md5.Sum(data))
}

// ConvertStructs утилита для конвертации структур
func ConvertStructs(s1, s2 any) error {
	s1Packed, err := json.Marshal(s1)
	if err != nil {
		return err
	}
	return json.Unmarshal(s1Packed, s2)
}

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// RandStringBytesRmndr generate random string with length
func RandStringBytesRmndr(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.Int63()%int64(len(letterBytes))]
	}
	return string(b)
}

// RandomKey generate random md5 hash
func RandomKey() string {
	value := fmt.Sprintf("%v%v%v", time.Now().UnixNano(), rand.Int63(), RandStringBytesRmndr(64))
	return Md5Hash(value)
}

// RandomUUID generate random UUID
func RandomUUID() string {
	val, _ := uuid.NewV4()
	return val.String()
}
