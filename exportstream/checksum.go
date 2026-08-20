package exportstream

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

func Digest(data []byte) string    { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }
func VerifyChunk(chunk Chunk) bool { return chunk.Digest == Digest(chunk.Data) }

func BatchDigest(chunks []Chunk) string {
	hash := sha256.New()
	var sequence [8]byte
	for _, chunk := range chunks {
		binary.BigEndian.PutUint64(sequence[:], uint64(chunk.Sequence))
		hash.Write(sequence[:])
		hash.Write([]byte(chunk.Digest))
		if chunk.Final {
			hash.Write([]byte{1})
		} else {
			hash.Write([]byte{0})
		}
	}
	return hex.EncodeToString(hash.Sum(nil))
}
