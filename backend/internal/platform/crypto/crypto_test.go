package crypto

import (
	"bytes"
	"crypto/rand"
	"testing"
)

func TestEnvelopeEncryption(t *testing.T) {
	master := make([]byte, 32)
	_, _ = rand.Read(master)
	plain := []byte("private passport document")
	encrypted, wrapped, e := Encrypt(master, plain)
	if e != nil {
		t.Fatal(e)
	}
	if bytes.Contains(encrypted, plain) {
		t.Fatal("plaintext leaked")
	}
	got, e := Decrypt(master, encrypted, wrapped)
	if e != nil || !bytes.Equal(got, plain) {
		t.Fatal("roundtrip failed", e)
	}
	encrypted[0] ^= 1
	if _, e = Decrypt(master, encrypted, wrapped); e == nil {
		t.Fatal("tampering accepted")
	}
	encrypted[0] ^= 1
	wrapped[0] ^= 1
	if _, e = Decrypt(master, encrypted, wrapped); e == nil {
		t.Fatal("tampered wrapped key accepted")
	}
	if _, e = Decrypt(master, []byte{1}, wrapped); e == nil {
		t.Fatal("truncated payload accepted")
	}
}
func TestPasswordHash(t *testing.T) {
	hash := Password("a-valid-long-password")
	if !Verify("a-valid-long-password", hash) || Verify("incorrect-password", hash) || Verify("x", "invalid") {
		t.Fatal("password verification failed")
	}
	if Password("a-valid-long-password") == hash {
		t.Fatal("salt reused")
	}
}
