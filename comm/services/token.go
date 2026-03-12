package services

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/dgrijalva/jwt-go"
)

const (
	TOKEN_SECRET = "recorder@AAA.net"
)

func TokenCreate(m map[string]interface{}) string {
	var TokenSecret = []byte(TOKEN_SECRET)
	token := jwt.New(jwt.SigningMethodHS256)
	claims := make(jwt.MapClaims)

	for index, val := range m {
		claims[index] = val
	}
	token.Claims = claims
	tokenString, _ := token.SignedString(TokenSecret)
	return tokenString
}

func parseToken(tokenString string) (interface{}, bool) {
	var TokenSecret = []byte(TOKEN_SECRET)

	token, _ := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
		}
		return TokenSecret, nil
	})

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims, true
	} else {
		// fmt.Println(err)
		return claims, false
	}
}

func TokenCheck(tokenString string) (interface{}, string) {
	var tokenState string = "invalid"

	claims, _ := parseToken(tokenString)
	// fmt.Println("claims=",claims, ",ok=", ok)
	if true {
		if _, ok := claims.(jwt.MapClaims)["expiredAt"]; ok {
			expT, _ := strconv.ParseInt(claims.(jwt.MapClaims)["expiredAt"].(string), 10, 64)
			ct := time.Now().UTC().UnixNano()
			c := ct - expT
			if c > 0 {
				tokenState = "expired"
			} else {
				tokenState = "valid"
			}
		} else {
			tokenState = "invalid"
		}
	}

	return claims, tokenState
}

func MD5Sum(str string) string {
	s := md5.New()
	s.Write([]byte(str))
	return hex.EncodeToString(s.Sum(nil))
}

func GetTokenStr(table, round string) string {

	tsNow := time.Now().Add(180 * time.Second).Unix()
	md5String := fmt.Sprintf("%d%s%s", tsNow, table, round)
	md5Hex := MD5Sum(md5String)

	return md5Hex
}

// 16位随机字符串
var bytes16 = []byte{35, 46, 57, 24, 85, 35, 24, 74, 87, 35, 88, 98, 66, 32, 14, 05}

// 密钥长度决定采用算法强度。(16, 24, or 32， AES-128, AES-192, or AES-256)
// const MySecret string = "abc&1*~#^2^#s0^=)^^7%b34"
const MySecret string = "abc&1*~#^2^#s0^=)^^7%b3400008888"

// Base64编码和解码方法
func Encode(b []byte) string {
	return base64.StdEncoding.EncodeToString(b)
}

func Decode(s string) []byte {
	data, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		panic(err)
	}
	return data
}

// 加密方法
func Encrypt(text, MySecret string) (string, error) {
	block, err := aes.NewCipher([]byte(MySecret))
	if err != nil {
		return "", err
	}

	plainText := []byte(text)
	cfb := cipher.NewCFBEncrypter(block, bytes16)
	cipherText := make([]byte, len(plainText))
	cfb.XORKeyStream(cipherText, plainText)

	return Encode(cipherText), nil
}

// 解密方法
func Decrypt(text, MySecret string) (string, error) {
	block, err := aes.NewCipher([]byte(MySecret))
	if err != nil {
		return "", err
	}

	cipherText := Decode(text)
	cfb := cipher.NewCFBDecrypter(block, bytes16)
	plainText := make([]byte, len(cipherText))
	cfb.XORKeyStream(plainText, cipherText)

	return string(plainText), nil
}

func main() {
	StringToEncrypt := "HelloWorld!XORKeyStreamencrypting1112222"
	fmt.Printf("MySecret length is: %d\n", len(MySecret))

	encText, err := Encrypt(StringToEncrypt, MySecret)
	if err != nil {
		fmt.Println("error encrypting your classified text: ", err)
	}
	fmt.Printf("encrypt string(len=%d):%s\n", len(encText), encText)

	decText, err := Decrypt(encText, MySecret)
	if err != nil {
		fmt.Println("error decrypting your encrypted text: ", err)
	}

	fmt.Println("decrypt as: ", decText)
}
