package payment

import (
	"crypto/sha512"
	"encoding/hex"
	"testing"
)

func TestVerifySignatureCocok(t *testing.T) {
	const (
		orderID     = "TRIP-abcdef12-1700000000"
		statusCode  = "200"
		grossAmount = "25000.00"
		serverKey   = "SB-Mid-server-uji"
	)
	sum := sha512.Sum512([]byte(orderID + statusCode + grossAmount + serverKey))
	signature := hex.EncodeToString(sum[:])

	if !VerifySignature(orderID, statusCode, grossAmount, serverKey, signature) {
		t.Fatal("VerifySignature harus bernilai benar untuk signature yang cocok")
	}
}

func TestVerifySignatureTidakCocok(t *testing.T) {
	const (
		orderID     = "TRIP-abcdef12-1700000000"
		statusCode  = "200"
		grossAmount = "25000.00"
		serverKey   = "SB-Mid-server-uji"
	)
	cases := map[string]string{
		"signature salah":  "0000000000000000000000000000000000000000000000000000000000000000",
		"signature kosong": "",
	}
	for name, signature := range cases {
		t.Run(name, func(t *testing.T) {
			if VerifySignature(orderID, statusCode, grossAmount, serverKey, signature) {
				t.Fatalf("VerifySignature harus bernilai salah untuk %s", name)
			}
		})
	}

	// Server key kosong tidak dapat diverifikasi.
	if VerifySignature(orderID, statusCode, grossAmount, "", "apa-saja") {
		t.Fatal("VerifySignature harus bernilai salah saat server key kosong")
	}
}
