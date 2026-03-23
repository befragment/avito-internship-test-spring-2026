package domain_test

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
)

func TestNewUser(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	tests := []struct {
		tname string

		id           string
		email        string
		role         string
		passwordHash string
		createdAt    time.Time

		wantUser domain.User
		wantErr  error
	}{
		{
			tname: "success: admin user created",
			id:    "user-1",
			email: "admin@example.com",
			role:  domain.RoleAdmin,

			passwordHash: "hash-1",
			createdAt:    now,

			wantUser: domain.User{
				ID:           "user-1",
				Email:        "admin@example.com",
				Role:         domain.RoleAdmin,
				PasswordHash: "hash-1",
				CreatedAt:    now,
			},
		},
		{
			tname: "success: validates email with whitespace (stores original input)",
			id:    "user-2",
			email: "  user@example.com  ",
			role:  domain.RoleUser,

			passwordHash: "hash-2",
			createdAt:    now,

			wantUser: domain.User{
				ID:           "user-2",
				Email:        "  user@example.com  ",
				Role:         domain.RoleUser,
				PasswordHash: "hash-2",
				CreatedAt:    now,
			},
		},
		{
			tname:     "fail: invalid email - empty",
			id:        "user-3",
			email:     "",
			role:      domain.RoleUser,
			createdAt: now,

			passwordHash: "hash-3",

			wantErr: domain.ErrInvalidEmail,
		},
		{
			tname:     "fail: invalid email - malformed",
			id:        "user-4",
			email:     "not-an-email",
			role:      domain.RoleUser,
			createdAt: now,

			passwordHash: "hash-4",

			wantErr: domain.ErrInvalidEmail,
		},
		{
			tname:     "fail: invalid role",
			id:        "user-5",
			email:     "user@example.com",
			role:      "moderator",
			createdAt: now,

			passwordHash: "hash-5",

			wantErr: domain.ErrInvalidRole,
		},
		{
			tname:     "fail: invalid role - empty",
			id:        "user-6",
			email:     "user@example.com",
			role:      "",
			createdAt: now,

			passwordHash: "hash-6",

			wantErr: domain.ErrInvalidRole,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			user, err := domain.NewUser(
				tc.id,
				tc.email,
				tc.role,
				tc.passwordHash,
				tc.createdAt,
			)

			if tc.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tc.wantErr)
				}
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
				if !reflect.DeepEqual(domain.User{}, user) {
					t.Fatalf("expected empty user on error, got %#v", user)
				}
				return
			}

			if err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
			if !reflect.DeepEqual(tc.wantUser, user) {
				t.Fatalf("expected %#v, got %#v", tc.wantUser, user)
			}
		})
	}
}
