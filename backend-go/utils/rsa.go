package utils

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"log"
)

// 서버 전역 RSA 키쌍 (서버 시작 시 1번만 생성)
var (
	privateKey *rsa.PrivateKey
	publicKey  *rsa.PublicKey
)

// InitRSAKeys 서버 시작 시 RSA 키쌍을 생성한다
func InitRSAKeys() {
	var err error
	// 2048비트 RSA 키 생성
	privateKey, err = rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal("❌ RSA 키 생성 실패:", err)
	}
	publicKey = &privateKey.PublicKey
	log.Println("✅ RSA 키쌍 생성 완료!")
}

// GetPublicKeyPEM 공개키를 PEM 형식 문자열로 반환한다
// Flutter에서 이 값을 받아서 암호화에 사용
func GetPublicKeyPEM() (string, error) {
	pubASN1, err := x509.MarshalPKIXPublicKey(publicKey)
	if err != nil {
		return "", err
	}

	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: pubASN1,
	})

	return string(pubPEM), nil
}

// DecryptRSA Base64로 인코딩된 RSA 암호문을 복호화한다
// Flutter에서 RSA 공개키로 암호화 → Base64 인코딩해서 보낸 값을 복호화
func DecryptRSA(encryptedBase64 string) (string, error) {
	// 1. Base64 디코딩
	ciphertext, err := base64.StdEncoding.DecodeString(encryptedBase64)
	if err != nil {
		return "", err
	}

	// 2. RSA PKCS1v15로 복호화
	plaintext, err := rsa.DecryptPKCS1v15(rand.Reader, privateKey, ciphertext)
	if err != nil {
		return "", err
	}

	return string(plaintext), nil
}

// EncryptRSA 평문을 RSA 공개키로 암호화하고 Base64로 반환한다
// 테스트/개발용: 평문 비밀번호를 넣으면 암호화된 값을 돌려줌
func EncryptRSA(plaintext string) (string, error) {
	// 1. RSA PKCS1v15로 암호화
	ciphertext, err := rsa.EncryptPKCS1v15(rand.Reader, publicKey, []byte(plaintext))
	if err != nil {
		return "", err
	}

	// 2. Base64 인코딩
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}
