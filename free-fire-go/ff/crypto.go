package ff

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
)

var (
	aesKey = []byte("Yg&tc%DEuh6%Zc^8")
	aesIV  = []byte("6oyZDr22E3ychjM%")
)

func pkcs7Pad(src []byte, blockSize int) []byte {
	padLen := blockSize - (len(src) % blockSize)
	pad := bytes.Repeat([]byte{byte(padLen)}, padLen)
	return append(src, pad...)
}

func EncryptAES(plain []byte) ([]byte, error) {
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}
	padded := pkcs7Pad(plain, aes.BlockSize)
	out := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, aesIV).CryptBlocks(out, padded)
	return out, nil
}

func hmacSHA256Hex(key, data string) string {
	h := hmac.New(sha256.New, []byte(key))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func makePassword() string {
	const charset = "0123456789abcdefghijklmnopqrstuvwxyz!@#$%^&*()"
	var raw strings.Builder
	for i := 0; i < 64; i++ {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		raw.WriteByte(charset[n.Int64()])
	}
	sum := sha256.Sum256([]byte(raw.String()))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func newUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

func xorOpenID(openID string) []byte {
	stream := []byte("00020170000020170000020170000020")
	src := []byte(openID)
	out := make([]byte, len(src))
	for i := range src {
		out[i] = src[i] ^ stream[i%len(stream)]
	}
	return out
}
