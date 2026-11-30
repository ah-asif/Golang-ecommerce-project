package util

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
)

type Header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

type Payload struct {
	Subject  int    `json:"sub"`
	Username string `json:"username"`
	Email    string `json:"email"`
	IsAdmin  bool   `json:"is_admin"`
}

func CreateJWT(secret string, data Payload) (string, error) {
	// Create the JWT header
	header := Header{
		Alg: "HS256",
		Typ: "JWT",
	}

	// Header converted to JSON and then base64 encoded
	byteArrayjsonHeader, err := json.Marshal(header)
	if err != nil {
		return "", err
	}

	headerBase64 := base64UrlEncode(byteArrayjsonHeader)

	// Payload converted to JSON and then base64 encoded
	byteArrayData, err := json.Marshal(data)
	if err != nil {
		return "", err
	}

	payloadBase64 := base64UrlEncode(byteArrayData)

	// Create the message to be signed
	message := headerBase64 + "." + payloadBase64

	// Convert the secret and message to byte arrays
	byteArraySecret := []byte(secret)
	byteArrayMessage := []byte(message)

	// Create the HMAC-SHA256 signature
	hmac := hmac.New(sha256.New, byteArraySecret)
	hmac.Write(byteArrayMessage)

	// Get the signature and encode it in base64
	signature := hmac.Sum(nil)
	signatureBase64 := base64UrlEncode(signature)

	// Create the final JWT
	jwt := headerBase64 + "." + payloadBase64 + "." + signatureBase64

	// Return the complete JWT
	return jwt, nil
}

func base64UrlEncode(data []byte) string {
	// Base64 encode the data
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(data)
}
