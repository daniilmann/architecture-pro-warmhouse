package service

import "testing"

func TestHashPasswordDoesNotStorePlainText(t *testing.T) {
	hash, err := hashPassword(defaultPassword)
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}
	if hash == defaultPassword {
		t.Fatal("hashPassword() returned plain text password")
	}
	if !checkPassword(hash, defaultPassword) {
		t.Fatal("checkPassword() rejected default password")
	}
}
