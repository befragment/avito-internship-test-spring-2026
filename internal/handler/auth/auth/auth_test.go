package auth_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	authh "github.com/avito-internships/test-backend-1-befragment/internal/handler/auth/auth"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthHandler_Register(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	createdAt := now.UTC().Format(time.RFC3339)

	user := domain.User{
		ID:           "u-1",
		Email:        "user@example.com",
		Role:         domain.RoleAdmin,
		PasswordHash: "hash",
		CreatedAt:    now,
	}

	wantResp := authh.ResponseRegister{
		User: authh.UserResponse{
			ID:        user.ID,
			Email:     user.Email,
			Role:      string(user.Role),
			CreatedAt: createdAt,
		},
	}

	tests := []struct {
		name                   string
		body                   string
		setupMocks             func(mock *MockauthUsecase)
		wantStatusCode         int
		wantErrCode            string
		wantErrMessage         string
		wantErrNonEmptyMessage bool
		wantResp               *authh.ResponseRegister
	}{
		{
			name:                   "bad request: broken json",
			body:                   `{"email":`,
			wantStatusCode:         http.StatusBadRequest,
			wantErrCode:            utils.ErrCodeInvalidRequest,
			wantErrNonEmptyMessage: true,
			setupMocks: func(mock *MockauthUsecase) {
				mock.EXPECT().Register(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
				mock.EXPECT().Login(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
		},
		{
			name:           "bad request: user already exists",
			body:           `{"email":"user@example.com","password":"pass","role":"admin"}`,
			wantStatusCode: http.StatusBadRequest,
			wantErrCode:    utils.ErrCodeInvalidRequest,
			wantErrMessage: "invalid request",
			setupMocks: func(mock *MockauthUsecase) {
				mock.EXPECT().
					Register(gomock.Any(), "user@example.com", "pass", "admin").
					Return(domain.User{}, domain.ErrUserAlreadyExists)
				mock.EXPECT().Login(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
		},
		{
			name:           "internal: register arbitrary error",
			body:           `{"email":"user@example.com","password":"pass","role":"admin"}`,
			wantStatusCode: http.StatusInternalServerError,
			wantErrCode:    utils.ErrCodeInternal,
			wantErrMessage: "internal server error",
			setupMocks: func(mock *MockauthUsecase) {
				mock.EXPECT().
					Register(gomock.Any(), "user@example.com", "pass", "admin").
					Return(domain.User{}, errors.New("db down"))
				mock.EXPECT().Login(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
		},
		{
			name:           "success: returns created user",
			body:           `{"email":"user@example.com","password":"pass","role":"admin"}`,
			wantStatusCode: http.StatusCreated,
			wantResp:       &wantResp,
			setupMocks: func(mock *MockauthUsecase) {
				mock.EXPECT().
					Register(gomock.Any(), "user@example.com", "pass", "admin").
					Return(user, nil)
				mock.EXPECT().Login(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mock := NewMockauthUsecase(ctrl)

			tc.setupMocks(mock)

			ctx := context.Background()
			req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewReader([]byte(tc.body))).WithContext(ctx)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			h := authh.NewAuthHandler(mock)
			h.Register(rr, req)

			assert.Equal(t, tc.wantStatusCode, rr.Code)
			assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")

			bodyBytes := rr.Body.Bytes()
			if tc.wantResp != nil {
				var got authh.ResponseRegister
				require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
				assert.Equal(t, *tc.wantResp, got)
				return
			}

			var got utils.ErrorResponse
			require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
			assert.Equal(t, tc.wantErrCode, got.Error.Code)

			if tc.wantErrNonEmptyMessage {
				assert.NotEmpty(t, got.Error.Message)
				return
			}
			assert.Equal(t, tc.wantErrMessage, got.Error.Message)
		})
	}
}

func TestAuthHandler_Login(t *testing.T) {
	t.Parallel()

	token := "token-123"

	tests := []struct {
		name                   string
		body                   string
		setupMocks             func(mock *MockauthUsecase)
		wantStatusCode         int
		wantErrCode            string
		wantErrMessage         string
		wantErrNonEmptyMessage bool
		wantResp               *authh.ResponseLogin
	}{
		{
			name:                   "bad request: broken json",
			body:                   `{"email":`,
			wantStatusCode:         http.StatusBadRequest,
			wantErrCode:            utils.ErrCodeInvalidRequest,
			wantErrNonEmptyMessage: true,
			setupMocks: func(mock *MockauthUsecase) {
				mock.EXPECT().Login(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
				mock.EXPECT().Register(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
		},
		{
			name:           "unauthorized: invalid credentials",
			body:           `{"email":"user@example.com","password":"wrong"}`,
			wantStatusCode: http.StatusUnauthorized,
			wantErrCode:    utils.ErrCodeUnauthorized,
			wantErrMessage: "invalid request",
			setupMocks: func(mock *MockauthUsecase) {
				mock.EXPECT().
					Login(gomock.Any(), "user@example.com", "wrong").
					Return("", domain.ErrInvalidCredentials)
				mock.EXPECT().Register(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
		},
		{
			name:           "internal: login arbitrary error",
			body:           `{"email":"user@example.com","password":"pass"}`,
			wantStatusCode: http.StatusInternalServerError,
			wantErrCode:    utils.ErrCodeInternal,
			wantErrMessage: "internal server error",
			setupMocks: func(mock *MockauthUsecase) {
				mock.EXPECT().
					Login(gomock.Any(), "user@example.com", "pass").
					Return("", errors.New("db down"))
				mock.EXPECT().Register(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
		},
		{
			name:           "success: returns token",
			body:           `{"email":"user@example.com","password":"pass"}`,
			wantStatusCode: http.StatusOK,
			wantResp:       &authh.ResponseLogin{Token: token},
			setupMocks: func(mock *MockauthUsecase) {
				mock.EXPECT().
					Login(gomock.Any(), "user@example.com", "pass").
					Return(token, nil)
				mock.EXPECT().Register(gomock.Any(), gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			defer ctrl.Finish()
			mock := NewMockauthUsecase(ctrl)

			tc.setupMocks(mock)

			ctx := context.Background()
			req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewReader([]byte(tc.body))).WithContext(ctx)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			h := authh.NewAuthHandler(mock)
			h.Login(rr, req)

			assert.Equal(t, tc.wantStatusCode, rr.Code)
			assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")

			bodyBytes := rr.Body.Bytes()
			if tc.wantResp != nil {
				var got authh.ResponseLogin
				require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
				assert.Equal(t, *tc.wantResp, got)
				return
			}

			var got utils.ErrorResponse
			require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
			assert.Equal(t, tc.wantErrCode, got.Error.Code)

			if tc.wantErrNonEmptyMessage {
				assert.NotEmpty(t, got.Error.Message)
				return
			}
			assert.Equal(t, tc.wantErrMessage, got.Error.Message)
		})
	}
}
