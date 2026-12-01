package middlewares

import (
	"crypto/hmac"
	"crypto/sha256"
	"ecommerce/config"
	"ecommerce/util"
	"encoding/base64"
	"net/http"
	"strings"
)

func AuthenticateJWT(next http.Handler) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := r.Header.Get("Authorization")
		if header == "" {
			util.SendError(w, http.StatusUnauthorized, "Unauthorized: Missing Authorization header")
			return
		}

		headerArr := strings.Split(header, " ")

		if len(headerArr) != 2 {
			util.SendError(w, http.StatusUnauthorized, "Unauthorized: Invalid Authorization header format")
			return
		}

		accessToken := headerArr[1]

		tokenParts := strings.Split(accessToken, ".")
		if len(tokenParts) != 3 {
			util.SendError(w, http.StatusUnauthorized, "Unauthorized: Invalid JWT token format")
			return
		}

		jwtHeader := tokenParts[0]
		jwtPayload := tokenParts[1]
		jwtSignature := tokenParts[2]

		message := jwtHeader + "." + jwtPayload

		cnf := config.GetConfig()

		byteArraySecret := []byte(cnf.JWTSecretKey)
		byteArrayMessage := []byte(message)

		hmac := hmac.New(sha256.New, byteArraySecret)
		hmac.Write(byteArrayMessage)

		signature := hmac.Sum(nil)
		newSignature := base64UrlEncode(signature)

		if newSignature != jwtSignature {
			util.SendError(w, http.StatusUnauthorized, "Unauthorized: Invalid JWT signature")
			return
		}
		next.ServeHTTP(w, r)

	})
}

func base64UrlEncode(data []byte) string {
	// Base64 encode the data
	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(data)
}
