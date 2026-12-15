package secret

import "testing"

func TestPasswordAndEncryptionRoundTrip(t *testing.T) {
	encoded, err := HashPassword("correct-horse1")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword("correct-horse1", encoded) || VerifyPassword("wrong-horse1", encoded) {
		t.Fatal("password verify")
	}
	key := []byte("dev-only-encryption-key-32bytes!")
	sealed, err := Encrypt(key, []byte("campaign-secret"))
	if err != nil {
		t.Fatal(err)
	}
	opened, err := Decrypt(key, sealed)
	if err != nil || string(opened) != "campaign-secret" {
		t.Fatalf("%s %v", opened, err)
	}
}

func TestHMACAndMockAddress(t *testing.T) {
	sig := SignHMAC("secret", "payload")
	if !VerifyHMAC("secret", "payload", sig) || VerifyHMAC("secret", "other", sig) {
		t.Fatal("hmac")
	}
	a := MockAddress(1, []byte("key"))
	b := MockAddress(1, []byte("key"))
	c := MockAddress(2, []byte("key"))
	if a != b || a == c || len(a) != 34 || a[0] != 'T' {
		t.Fatalf("%s %s", a, c)
	}
}
