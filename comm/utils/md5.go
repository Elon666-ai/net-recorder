package utils 

import (
	"crypto/md5"
	"encoding/hex"
)

func MD5Sum(str string) string {
	s := md5.New()
	s.Write([]byte(str))
	return hex.EncodeToString(s.Sum(nil))
}

