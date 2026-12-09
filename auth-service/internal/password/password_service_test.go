package password

import "testing"

func TestHashPassword(t *testing.T) {
	password := "StrongPassword123!"

	hash, err := HashPassword(password)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if hash == "" {
		t.Fatal("expected password hash, got empty string")
	}

	if hash == password {
		t.Fatal("password should not be stored as plaintext")
	}

	if !CheckPasswordHash(password, hash) {
		t.Fatal("password verification failed")
	}
}

func TestCheckPasswordHash_InvalidPassword(t *testing.T) {

	password := "StrongPassword123!"
	wrongPassword := "WrongPassword123!"

	hash, err := HashPassword(password)

	if err != nil {
		t.Fatal(err)
	}

	if CheckPasswordHash(wrongPassword, hash) {
		t.Fatal("expected incorrect password verification to fail")
	}
}
