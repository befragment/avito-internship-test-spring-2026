package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/usecase/auth/auth"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestAuthUsecase_Register(t *testing.T) {
	t.Parallel()

	tests := []struct {
		tname string
		email string
		pass  string
		role  string

		uuid     string
		now      time.Time
		passHash string

		prepare func(
			userrepo *MockuserRepository,
			passhasher *MockpasswordHasher,
			uuidGen *MockuuidGen,
			jwtp *Mockjwtprovider,
			clock *Mockclock,
		)

		expectations func(t *testing.T, result domain.User, err error)
	}{
		{
			tname: "success: register new user",
			email: "non-existsing@email.ru",
			pass:  "secret-pass",
			role:  domain.RoleUser,

			uuid:     "uuid-123",
			now:      time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			passHash: "some-hash",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock) {

				userrepo.
					EXPECT().GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrInvalidCredentials)

				passhasher.
					EXPECT().Hash(gomock.Any(), "secret-pass").
					Return("some-hash", nil)

				uuidGen.EXPECT().New().Return("uuid-123")
				clock.EXPECT().Now().Return(time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC))

				userrepo.
					EXPECT().Create(gomock.Any(), gomock.Any()).
					Return(nil)

			},
			expectations: func(t *testing.T, result domain.User, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "uuid-123", result.ID)
				assert.Equal(t, "non-existsing@email.ru", result.Email)
				assert.Equal(t, "some-hash", result.PasswordHash)
				assert.Equal(t, domain.RoleUser, result.Role)
				assert.Equal(t, time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC), result.CreatedAt)
			},
		},
		{
			tname: "fail: user already exists",
			email: "exists@email.ru",
			pass:  "secret-pass",
			role:  domain.RoleUser,

			uuid:     "uuid-irrelevant",
			now:      time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
			passHash: "hash-irrelevant",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "exists@email.ru").
					Return(domain.User{}, nil)
			},

			expectations: func(t *testing.T, result domain.User, err error) {
				assert.ErrorIs(t, err, domain.ErrUserAlreadyExists)
				assert.Equal(t, domain.User{}, result)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.tname, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUserRepo := NewMockuserRepository(ctrl)
			mockPassHasher := NewMockpasswordHasher(ctrl)
			mockUuidGen := NewMockuuidGen(ctrl)
			mockJwtProvider := NewMockjwtprovider(ctrl)
			mockClock := NewMockclock(ctrl)

			uc := auth.NewAuthUseCase(
				mockUserRepo, mockPassHasher, mockUuidGen,
				mockJwtProvider, mockClock,
			)

			ctx := context.Background()

			if tc.prepare != nil {
				tc.prepare(
					mockUserRepo, mockPassHasher, mockUuidGen,
					mockJwtProvider, mockClock,
				)
			}

			result, err := uc.Register(ctx, tc.email, tc.pass, tc.role)
			if tc.expectations != nil {
				tc.expectations(t, result, err)
			}

		})
	}
}
