package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"subscription-service/internal/domain"
	"subscription-service/internal/security"
)

func TestAuthRegisterNormalizesEmailAndStoresPasswordHash(t *testing.T) {
	var gotEmail, gotHash string
	svc := NewAuthService(stubUserRepository{
		createFn: func(_ context.Context, email, hash string) (domain.User, error) {
			gotEmail, gotHash = email, hash
			return domain.User{ID: 17, Email: email, PasswordHash: hash}, nil
		},
	})
	user, err := svc.Register(context.Background(), "  TEST@Example.COM  ", "CorrectHorseBattery")
	if err != nil {
		t.Fatal(err)
	}
	if gotEmail != "test@example.com" || user.Email != gotEmail {
		t.Fatalf("email not normalized: repo=%q user=%q", gotEmail, user.Email)
	}
	if gotHash == "" || gotHash == "CorrectHorseBattery" || !security.CheckPassword(gotHash, "CorrectHorseBattery") {
		t.Fatal("password was not stored as a verifiable hash")
	}
}

func TestAuthRegisterValidation(t *testing.T) {
	called := false
	svc := NewAuthService(stubUserRepository{
		createFn: func(context.Context, string, string) (domain.User, error) {
			called = true
			return domain.User{}, nil
		},
	})
	cases := []struct {
		name     string
		email    string
		password string
	}{
		{name: "empty email", email: "", password: "password123"},
		{name: "email too long", email: strings.Repeat("a", 245) + "@example.com", password: "password123"},
		{name: "invalid email", email: "not-an-email", password: "password123"},
		{name: "display name email", email: "Test Person <test@example.com>", password: "password123"},
		{name: "short password", email: "test@example.com", password: "short"},
		{name: "long password", email: "test@example.com", password: strings.Repeat("p", 73)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := svc.Register(context.Background(), tc.email, tc.password); !errors.Is(err, domain.ErrValidation) {
				t.Fatalf("error = %v, want validation error", err)
			}
		})
	}
	if called {
		t.Fatal("repository must not be called for invalid registration data")
	}
}

func TestAuthRegisterPropagatesRepositoryError(t *testing.T) {
	wantErr := domain.ErrConflict
	svc := NewAuthService(stubUserRepository{
		createFn: func(context.Context, string, string) (domain.User, error) { return domain.User{}, wantErr },
	})
	if _, err := svc.Register(context.Background(), "test@example.com", "password123"); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestAuthLoginMapsMissingUserAndRejectsBadPassword(t *testing.T) {
	svc := NewAuthService(stubUserRepository{
		byEmail: func(context.Context, string) (domain.User, error) { return domain.User{}, domain.ErrNotFound },
	})
	if _, err := svc.Login(context.Background(), "missing@example.com", "password123"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("missing-user error = %v, want unauthorized", err)
	}

	hash, err := security.HashPassword("correct-password")
	if err != nil {
		t.Fatal(err)
	}
	var receivedEmail string
	svc = NewAuthService(stubUserRepository{
		byEmail: func(_ context.Context, email string) (domain.User, error) {
			receivedEmail = email
			return domain.User{ID: 4, Email: email, PasswordHash: hash}, nil
		},
	})
	if _, err := svc.Login(context.Background(), "  TEST@Example.COM ", "wrong-password"); !errors.Is(err, domain.ErrUnauthorized) {
		t.Fatalf("wrong-password error = %v, want unauthorized", err)
	}
	if receivedEmail != "test@example.com" {
		t.Fatalf("email not normalized: %q", receivedEmail)
	}
}

func TestAuthLoginPassesThroughRepositoryErrorsAndAcceptsCorrectPassword(t *testing.T) {
	repoErr := errors.New("database unavailable")
	svc := NewAuthService(stubUserRepository{
		byEmail: func(context.Context, string) (domain.User, error) { return domain.User{}, repoErr },
	})
	if _, err := svc.Login(context.Background(), "test@example.com", "password123"); !errors.Is(err, repoErr) {
		t.Fatalf("repository error = %v, want %v", err, repoErr)
	}

	hash, err := security.HashPassword("correct-password")
	if err != nil {
		t.Fatal(err)
	}
	svc = NewAuthService(stubUserRepository{
		byEmail: func(context.Context, string) (domain.User, error) {
			return domain.User{ID: 8, Email: "test@example.com", PasswordHash: hash}, nil
		},
	})
	user, err := svc.Login(context.Background(), "test@example.com", "correct-password")
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != 8 {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestAuthGetUserPassesThroughRepository(t *testing.T) {
	want := domain.User{ID: 12, Email: "user@example.com"}
	svc := NewAuthService(stubUserRepository{
		byID: func(_ context.Context, id int64) (domain.User, error) {
			if id != 12 {
				t.Fatalf("id = %d, want 12", id)
			}
			return want, nil
		},
	})
	got, err := svc.GetUser(context.Background(), 12)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	wantErr := domain.ErrNotFound
	svc = NewAuthService(stubUserRepository{
		byID: func(context.Context, int64) (domain.User, error) { return domain.User{}, wantErr },
	})
	if _, err := svc.GetUser(context.Background(), 12); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}

func TestAuthRegisterPropagatesPasswordHashingError(t *testing.T) {
	wantErr := errors.New("random source unavailable")
	svc := &AuthService{
		users: stubUserRepository{},
		hashPassword: func(string) (string, error) {
			return "", wantErr
		},
	}
	if _, err := svc.Register(context.Background(), "test@example.com", "password123"); !errors.Is(err, wantErr) {
		t.Fatalf("error = %v, want %v", err, wantErr)
	}
}
