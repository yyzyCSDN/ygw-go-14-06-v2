package verify

import "crypto/sha256"

func Digest(parts ...string) string {
	hash := sha256.New()
	for _, part := range parts {
		hash.Write([]byte(part))
		hash.Write([]byte{0})
	}
	return string(hash.Sum(nil))
}
