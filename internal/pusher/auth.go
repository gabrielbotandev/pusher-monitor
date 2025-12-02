package pusher

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// GenerateAuthSignature generates the authentication signature for private/presence channels
// The signature is computed as: key:HMAC-SHA256(secret, socket_id:channel_name)
func GenerateAuthSignature(key, secret, socketID, channel string) string {
	// Create the string to sign: "socket_id:channel_name"
	stringToSign := fmt.Sprintf("%s:%s", socketID, channel)

	// Compute HMAC-SHA256
	h := hmac.New(sha256.New, []byte(secret))
	h.Write([]byte(stringToSign))
	signature := hex.EncodeToString(h.Sum(nil))

	// Return in format: "key:signature"
	return fmt.Sprintf("%s:%s", key, signature)
}

