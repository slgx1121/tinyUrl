package pkg

import (
	"crypto/md5"
	"encoding/hex"
)

func SumMD5(data []byte) string {
	h := md5.New()
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil)) //32位16进制
}
