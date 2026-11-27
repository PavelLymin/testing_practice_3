package security

import (
	"testing"
)

func TestPasswordHashVerifiesAndUsesRandomSalt(t *testing.T) {
	first, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	second, err := HashPassword("correct horse battery")
	if err != nil {
		t.Fatal(err)
	}
	if first == second {
		t.Fatal("password hashes should differ due to random salts")
	}
	if !CheckPassword(first, "correct horse battery") {
		t.Fatal("correct password rejected")
	}
	if CheckPassword(first, "wrong password") {
		t.Fatal("wrong password accepted")
	}
}
