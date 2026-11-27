package security

import (
	"strings"
	"testing"
	"time"
)

// корректно созданный токен должен успешно проходить проверку
func TestTokenGenerateAndParse(t *testing.T) {
	manager := NewTokenManager([]byte("test-secret-with-at-least-thirty-two-bytes"), time.Hour)
	// генерация токена
	token, _, err := manager.Generate(42)
	if err != nil {
		t.Fatal(err)
	}
	// извлечение из него идентификатора пользователя
	userID, err := manager.Parse(token)
	if err != nil {
		t.Fatal(err)
	}
	if userID != 42 {
		t.Fatalf("got user id %d, want 42", userID)
	}
}

// система отклоняет JWT, содержимое которого было изменено после генерации
func TestTokenRejectsTampering(t *testing.T) {
	manager := NewTokenManager([]byte("test-secret-with-at-least-thirty-two-bytes"), time.Hour)
	token, _, err := manager.Generate(42)
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(token, ".")
	// меняем содержимое токена
	parts[1] = parts[1][:len(parts[1])-1] + "A"
	// проверяем изменённый токен
	if _, err := manager.Parse(strings.Join(parts, ".")); err == nil {
		t.Fatal("tampered token accepted")
	}
}
