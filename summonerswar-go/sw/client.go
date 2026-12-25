package sw

import (
	"bytes"
	"compress/zlib"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	GameIndex        = 2624
	GatewayKey       = "Gr4S2eiNl7zq5MrU"
	LocationURL      = "https://summonerswar-gb.qpyou.cn/api/location_c2.php"
	DefaultProtoVer  = 13400
	VersionProtoVer  = 11610
	DefaultInfoCSV   = "4.08.64_Bs2K3n6M"
)

var (
	aesKey     = []byte(GatewayKey)
	aesIV      = make([]byte, 16)
	httpClient = &http.Client{Timeout: 20 * time.Second}
)

var RegionNames = map[int]string{
	1: "global",
	2: "korea",
	3: "japan",
	4: "china",
	5: "sea",
	6: "europe",
}

func pkcs7Pad(src []byte, blockSize int) []byte {
	pad := blockSize - (len(src) % blockSize)
	return append(src, bytes.Repeat([]byte{byte(pad)}, pad)...)
}

func pkcs7Unpad(src []byte) ([]byte, error) {
	if len(src) == 0 {
		return nil, fmt.Errorf("empty plaintext")
	}
	pad := int(src[len(src)-1])
	if pad == 0 || pad > len(src) {
		return nil, fmt.Errorf("invalid PKCS7 padding")
	}
	return src[:len(src)-pad], nil
}

func EncryptPayload(payload any) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return "", err
	}
	padded := pkcs7Pad(raw, aes.BlockSize)
	enc := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, aesIV).CryptBlocks(enc, padded)
	return base64.StdEncoding.EncodeToString(enc), nil
}

func DecryptPayload(b64Body string) (map[string]any, error) {
	rawEnc, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64Body))
	if err != nil {
		return nil, err
	}
	if len(rawEnc)%aes.BlockSize != 0 {
		return nil, fmt.Errorf("ciphertext is not a multiple of block size")
	}
	block, err := aes.NewCipher(aesKey)
	if err != nil {
		return nil, err
	}
	dec := make([]byte, len(rawEnc))
	cipher.NewCBCDecrypter(block, aesIV).CryptBlocks(dec, rawEnc)
	plain, err := pkcs7Unpad(dec)
	if err != nil {
		return nil, err
	}
	var out map[string]any
	if zr, err := zlib.NewReader(bytes.NewReader(plain)); err == nil {
		defer zr.Close()
		if inflated, err := io.ReadAll(zr); err == nil {
			if json.Unmarshal(inflated, &out) == nil {
				return out, nil
			}
		}
	}
	if err := json.Unmarshal(plain, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func PostEncrypted(targetURL string, payload any) (map[string]any, error) {
	body, err := EncryptPayload(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest("POST", targetURL, strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "text/plain")
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d on %s", resp.StatusCode, targetURL)
	}
	return DecryptPayload(string(raw))
}

func GetLocations() (map[string]any, error) {
	return PostEncrypted(LocationURL, map[string]any{})
}

func GetVersionInfo(versionURL string) (map[string]any, error) {
	return PostEncrypted(versionURL, map[string]any{
		"game_index":  GameIndex,
		"proto_ver":   VersionProtoVer,
		"channel_uid": 0,
	})
}

func GetServerStatus(statusURL string) (map[string]any, error) {
	return PostEncrypted(statusURL, map[string]any{
		"game_index": GameIndex,
	})
}

func GatewayRequest(gatewayURL, command string, params map[string]any) (map[string]any, error) {
	env := map[string]any{
		"command":     command,
		"game_index":  GameIndex,
		"proto_ver":   DefaultProtoVer,
		"infocsv":     DefaultInfoCSV,
		"channel_uid": 0,
		"ts_val":      time.Now().Unix(),
	}
	for k, v := range params {
		env[k] = v
	}
	return PostEncrypted(gatewayURL, env)
}
