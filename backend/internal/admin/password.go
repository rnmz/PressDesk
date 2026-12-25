package admin

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"golang.org/x/crypto/argon2"
	"strings"
)

func digest(s string) []byte { d := sha256.Sum256([]byte(s)); return d[:] }

const format = "argon2id$v=19$m=65536,t=3,p=2$"

func derive(pass, salt string) string {
	return format + salt + "$" + base64.RawStdEncoding.EncodeToString(argon2.IDKey([]byte(pass), []byte(salt), 3, 64*1024, 2, 32))
}
func hash(pass string) string { return derive(pass, rand.Text()) }
func matches(pass, encoded string) bool {
	parts := strings.Split(encoded, "$")
	salt := "unregistered"
	if len(parts) == 5 {
		salt = parts[3]
	}
	return subtle.ConstantTimeCompare([]byte(derive(pass, salt)), []byte(encoded)) == 1
}

var workers = make(chan struct{}, 3)

func acquire() bool {
	select {
	case workers <- struct{}{}:
		return true
	default:
		return false
	}
}
func release() { <-workers }
