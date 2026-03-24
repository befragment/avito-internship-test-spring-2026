package auth_test

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/usecase/auth/auth"
	"github.com/avito-internships/test-backend-1-befragment/pkg/crypto/bcrypt"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
)

func TestAuthUsecase_Register(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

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
			now:      now,
			passHash: "some-hash",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrUserNotFound)

				passhasher.
					EXPECT().
					Hash(gomock.Any(), "secret-pass").
					Return("some-hash", nil)

				uuidGen.EXPECT().New().Return("uuid-123")
				clock.EXPECT().Now().Return(now)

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
				assert.Equal(t, now, result.CreatedAt)
			},
		},
		{
			tname: "fail: user already exists",
			email: "exists@email.ru",
			pass:  "secret-pass",
			role:  domain.RoleUser,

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
		{
			tname: "fail: password hasher invalid password",
			email: "non-existsing@email.ru",
			pass:  "secret-pass",
			role:  domain.RoleUser,

			uuid:     "uuid-irrelevant",
			now:      now,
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
					GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrUserNotFound)

				passhasher.
					EXPECT().
					Hash(gomock.Any(), "secret-pass").
					Return("", bcrypt.ErrInvalidPassword)
			},

			expectations: func(t *testing.T, result domain.User, err error) {
				assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
				assert.Equal(t, domain.User{}, result)
			},
		},
		{
			tname: "fail: password hasher error",
			email: "non-existsing@email.ru",
			pass:  "secret-pass",
			role:  domain.RoleUser,

			uuid:     "uuid-irrelevant",
			now:      now,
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
					GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrUserNotFound)

				passhasher.
					EXPECT().
					Hash(gomock.Any(), "secret-pass").
					Return("", domain.ErrForbidden)
			},

			expectations: func(t *testing.T, result domain.User, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Equal(t, domain.User{}, result)
			},
		},
		{
			tname: "fail: invalid email",
			email: "bad-email",
			pass:  "secret-pass",
			role:  domain.RoleUser,

			uuid:     "uuid-123",
			now:      now,
			passHash: "some-hash",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "bad-email").
					Return(domain.User{}, domain.ErrUserNotFound)

				passhasher.
					EXPECT().
					Hash(gomock.Any(), "secret-pass").
					Return("some-hash", nil)

				uuidGen.EXPECT().New().Return("uuid-123")
				clock.EXPECT().Now().Return(now)
			},

			expectations: func(t *testing.T, result domain.User, err error) {
				assert.ErrorIs(t, err, domain.ErrInvalidEmail)
				assert.Equal(t, domain.User{}, result)
			},
		},
		{
			tname: "fail: invalid role",
			email: "non-existsing@email.ru",
			pass:  "secret-pass",
			role:  "unknown-role",

			uuid:     "uuid-123",
			now:      now,
			passHash: "some-hash",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrUserNotFound)

				passhasher.
					EXPECT().
					Hash(gomock.Any(), "secret-pass").
					Return("some-hash", nil)

				uuidGen.EXPECT().New().Return("uuid-123")
				clock.EXPECT().Now().Return(now)
			},

			expectations: func(t *testing.T, result domain.User, err error) {
				assert.ErrorIs(t, err, domain.ErrInvalidRole)
				assert.Equal(t, domain.User{}, result)
			},
		},
		{
			tname: "fail: repository create error",
			email: "non-existsing@email.ru",
			pass:  "secret-pass",
			role:  domain.RoleUser,

			uuid:     "uuid-123",
			now:      now,
			passHash: "some-hash",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrUserNotFound)

				passhasher.
					EXPECT().
					Hash(gomock.Any(), "secret-pass").
					Return("some-hash", nil)

				uuidGen.EXPECT().New().Return("uuid-123")
				clock.EXPECT().Now().Return(now)

				userrepo.
					EXPECT().Create(gomock.Any(), gomock.Any()).
					Return(domain.ErrForbidden)
			},

			expectations: func(t *testing.T, result domain.User, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Equal(t, domain.User{}, result)
			},
		},
		{
			tname: "fail: repository create already exists",
			email: "non-existsing@email.ru",
			pass:  "secret-pass",
			role:  domain.RoleUser,

			uuid:     "uuid-123",
			now:      now,
			passHash: "some-hash",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrUserNotFound)

				passhasher.
					EXPECT().
					Hash(gomock.Any(), "secret-pass").
					Return("some-hash", nil)

				uuidGen.EXPECT().New().Return("uuid-123")
				clock.EXPECT().Now().Return(now)

				userrepo.
					EXPECT().Create(gomock.Any(), gomock.Any()).
					Return(domain.ErrUserAlreadyExists)
			},

			expectations: func(t *testing.T, result domain.User, err error) {
				assert.ErrorIs(t, err, domain.ErrUserAlreadyExists)
				assert.Equal(t, domain.User{}, result)
			},
		},
		{
			tname: "fail: repository get by email error",
			email: "non-existsing@email.ru",
			pass:  "secret-pass",
			role:  domain.RoleUser,

			uuid:     "uuid-irrelevant",
			now:      now,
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
					GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrForbidden)
			},

			expectations: func(t *testing.T, result domain.User, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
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
				mockUserRepo,
				mockPassHasher,
				mockUuidGen,
				mockJwtProvider,
				mockClock,
			)

			if tc.prepare != nil {
				tc.prepare(mockUserRepo, mockPassHasher, mockUuidGen, mockJwtProvider, mockClock)
			}

			ctx := context.Background()
			result, err := uc.Register(ctx, tc.email, tc.pass, tc.role)

			if tc.expectations != nil {
				tc.expectations(t, result, err)
			}
		})
	}
}

func TestAuthUsecase_Login(t *testing.T) {
	t.Parallel()

	tests := []struct {
		tname string
		email string
		pass  string

		prepare func(
			userrepo *MockuserRepository,
			passhasher *MockpasswordHasher,
			uuidGen *MockuuidGen,
			jwtp *Mockjwtprovider,
			clock *Mockclock,
		)
		expectations func(t *testing.T, token string, err error)
	}{
		{
			tname: "success: login",
			email: "user@email.ru",
			pass:  "secret-pass",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "user@email.ru").
					Return(
						domain.User{
							ID:           "uuid-1",
							Email:        "user@email.ru",
							Role:         domain.RoleUser,
							PasswordHash: "pass-hash",
							CreatedAt:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
						},
						nil,
					)

				passhasher.
					EXPECT().
					Compare(gomock.Any(), "pass-hash", "secret-pass").
					Return(nil)

				jwtp.
					EXPECT().
					Generate(gomock.Any(), "uuid-1", domain.RoleUser).
					Return("token-1", nil)
			},

			expectations: func(t *testing.T, token string, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "token-1", token)
			},
		},
		{
			tname: "fail: user not found",
			email: "non-existsing@email.ru",
			pass:  "secret-pass",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "non-existsing@email.ru").
					Return(domain.User{}, domain.ErrInvalidCredentials)
			},

			expectations: func(t *testing.T, token string, err error) {
				assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
				assert.Empty(t, token)
			},
		},
		{
			tname: "fail: repository error",
			email: "user@email.ru",
			pass:  "secret-pass",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "user@email.ru").
					Return(domain.User{}, domain.ErrForbidden)
			},

			expectations: func(t *testing.T, token string, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Empty(t, token)
			},
		},
		{
			tname: "fail: password compare error",
			email: "user@email.ru",
			pass:  "wrong-pass",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "user@email.ru").
					Return(
						domain.User{
							ID:           "uuid-1",
							Email:        "user@email.ru",
							Role:         domain.RoleUser,
							PasswordHash: "pass-hash",
							CreatedAt:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
						},
						nil,
					)

				passhasher.
					EXPECT().
					Compare(gomock.Any(), "pass-hash", "wrong-pass").
					Return(bcrypt.ErrInvalidPassword)
			},

			expectations: func(t *testing.T, token string, err error) {
				assert.ErrorIs(t, err, domain.ErrInvalidCredentials)
				assert.Empty(t, token)
			},
		},
		{
			tname: "fail: jwt generate error",
			email: "user@email.ru",
			pass:  "secret-pass",

			prepare: func(
				userrepo *MockuserRepository,
				passhasher *MockpasswordHasher,
				uuidGen *MockuuidGen,
				jwtp *Mockjwtprovider,
				clock *Mockclock,
			) {
				userrepo.
					EXPECT().
					GetByEmail(gomock.Any(), "user@email.ru").
					Return(
						domain.User{
							ID:           "uuid-1",
							Email:        "user@email.ru",
							Role:         domain.RoleUser,
							PasswordHash: "pass-hash",
							CreatedAt:    time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC),
						},
						nil,
					)

				passhasher.
					EXPECT().
					Compare(gomock.Any(), "pass-hash", "secret-pass").
					Return(nil)

				jwtp.
					EXPECT().
					Generate(gomock.Any(), "uuid-1", domain.RoleUser).
					Return("", domain.ErrForbidden)
			},

			expectations: func(t *testing.T, token string, err error) {
				assert.ErrorIs(t, err, domain.ErrForbidden)
				assert.Empty(t, token)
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
				mockUserRepo,
				mockPassHasher,
				mockUuidGen,
				mockJwtProvider,
				mockClock,
			)

			tc.prepare(
				mockUserRepo,
				mockPassHasher,
				mockUuidGen,
				mockJwtProvider,
				mockClock,
			)

			ctx := context.Background()
			token, err := uc.Login(ctx, tc.email, tc.pass)
			tc.expectations(t, token, err)
		})
	}
}
