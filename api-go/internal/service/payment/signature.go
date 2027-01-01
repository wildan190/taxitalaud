package payment

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/hex"
)

// VerifySignature memverifikasi signature_key notifikasi Midtrans.
//
// Midtrans menghitung sha512(order_id + status_code + gross_amount + server_key)
// lalu mengirim hasilnya dalam bentuk heksadesimal pada field signature_key.
// Perbandingan memakai hmac.Equal (perbandingan waktu-konstan) agar tahan
// terhadap serangan berbasis waktu.
func VerifySignature(orderID, statusCode, grossAmount, serverKey, signature string) bool {
	if signature == "" || serverKey == "" {
		return false
	}
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	expected := hex.EncodeToString(sum[:])
	return hmac.Equal([]byte(expected), []byte(signature))
}
