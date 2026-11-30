package jwtutil

import (
	"testing"
	"time"
)

func TestSignParse(t *testing.T) {
	secret := []byte("01234567890123456789012345678901")
	tok, _, err := Sign(secret, "user-1", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := Parse(secret, tok); err != nil || id != "user-1" {
		t.Fatalf("Parse = %q, %v", id, err)
	}
	if _, err := Parse([]byte("secret-lain-0123456789012345678901"), tok); err == nil {
		t.Error("secret salah harus ditolak")
	}
	expired, _, _ := Sign(secret, "user-1", -time.Minute)
	if _, err := Parse(secret, expired); err == nil {
		t.Error("token kedaluwarsa harus ditolak")
	}
	// alg none / tanpa signature
	if _, err := Parse(secret, "eyJhbGciOiJub25lIn0.eyJzdWIiOiJ4In0."); err == nil {
		t.Error("alg none harus ditolak")
	}
}
