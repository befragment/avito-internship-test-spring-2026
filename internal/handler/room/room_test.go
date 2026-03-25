package room_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	domain "github.com/avito-internships/test-backend-1-befragment/internal/domain"
	roomh "github.com/avito-internships/test-backend-1-befragment/internal/handler/room"
	roomcreate "github.com/avito-internships/test-backend-1-befragment/internal/usecase/rooms/create"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	jwtctx "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoomHandler_List(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)

	cap0 := 0
	cap10 := 10
	desc10 := "desc"

	rooms := []domain.Room{
		{ID: "room-1", Name: "small", Description: "", Capacity: 0, CreatedAt: now},
		{ID: "room-2", Name: "big", Description: "desc", Capacity: 10, CreatedAt: now},
	}

	wantListResp := roomh.ListRoomsResponse{
		Rooms: []roomh.RoomItem{
			{
				ID:          "room-1",
				Name:        "small",
				Description: nil,
				Capacity:    &cap0,
				CreatedAt:   now,
			},
			{
				ID:          "room-2",
				Name:        "big",
				Description: &desc10,
				Capacity:    &cap10,
				CreatedAt:   now,
			},
		},
	}

	emptyRooms := []domain.Room{}
	wantEmptyListResp := roomh.ListRoomsResponse{
		Rooms: []roomh.RoomItem{},
	}

	tests := []struct {
		name            string
		actor           *principal.Principal
		mockPrepare     func(fetchMock *MockfetchRoomUsecase)
		wantStatusCode  int
		wantError       *utils.ErrorResponse
		wantListPayload *roomh.ListRoomsResponse
	}{
		{
			name:      "unauthorized: principal missing",
			actor:     nil,
			mockPrepare: func(fetchMock *MockfetchRoomUsecase) {
				fetchMock.EXPECT().
					Fetch(gomock.Any(), gomock.Any()).
					Times(0)
			},
			wantStatusCode: http.StatusUnauthorized,
			wantError: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeUnauthorized,
					Message: "unauthorized",
				},
			},
		},
		{
			name: "forbidden: fetch returns domain.ErrForbidden",
			actor: &principal.Principal{
				UserID: "u-1",
				Role:   "unknown",
			},
			mockPrepare: func(fetchMock *MockfetchRoomUsecase) {
				fetchMock.EXPECT().
					Fetch(gomock.Any(), gomock.Eq(principal.Principal{UserID: "u-1", Role: "unknown"})).
					Return(nil, domain.ErrForbidden)
			},
			wantStatusCode: http.StatusForbidden,
			wantError: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeForbidden,
					Message: domain.ErrForbidden.Error(),
				},
			},
		},
		{
			name: "internal: fetch returns arbitrary error",
			actor: &principal.Principal{
				UserID: "u-2",
				Role:   domain.RoleUser,
			},
			mockPrepare: func(fetchMock *MockfetchRoomUsecase) {
				fetchMock.EXPECT().
					Fetch(gomock.Any(), gomock.Eq(principal.Principal{UserID: "u-2", Role: domain.RoleUser})).
					Return(nil, errors.New("db down"))
			},
			wantStatusCode: http.StatusInternalServerError,
			wantError: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeInternal,
					Message: "internal server error",
				},
			},
		},
		{
			name: "success: returns list of rooms",
			actor: &principal.Principal{
				UserID: "u-3",
				Role:   domain.RoleUser,
			},
			mockPrepare: func(fetchMock *MockfetchRoomUsecase) {
				fetchMock.EXPECT().
					Fetch(gomock.Any(), gomock.Eq(principal.Principal{UserID: "u-3", Role: domain.RoleUser})).
					Return(rooms, nil)
			},
			wantStatusCode: http.StatusOK,
			wantListPayload: &wantListResp,
		},
		{
			name: "success: returns empty list of rooms",
			actor: &principal.Principal{
				UserID: "u-4",
				Role:   domain.RoleUser,
			},
			mockPrepare: func(fetchMock *MockfetchRoomUsecase) {
				fetchMock.EXPECT().
					Fetch(gomock.Any(), gomock.Eq(principal.Principal{UserID: "u-4", Role: domain.RoleUser})).
					Return(emptyRooms, nil)
			},
			wantStatusCode: http.StatusOK,
			wantListPayload: &wantEmptyListResp,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			fetchMock := NewMockfetchRoomUsecase(ctrl)
			if tc.mockPrepare != nil {
				tc.mockPrepare(fetchMock)
			}

			ctx := context.Background()
			if tc.actor != nil {
				ctx = jwtctx.WithPrincipal(ctx, tc.actor)
			}

			req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil).WithContext(ctx)
			rr := httptest.NewRecorder()

			h := roomh.NewRoomHandler(fetchMock, nil)
			h.List(rr, req)

			assert.Equal(t, tc.wantStatusCode, rr.Code)
			assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")

			bodyBytes := rr.Body.Bytes()
			bodyStr := string(bodyBytes)

			if tc.wantError != nil {
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
				assert.Equal(t, *tc.wantError, got)
				assert.Contains(t, bodyStr, `"error"`)
				return
			}

			require.NotNil(t, tc.wantListPayload)
			var got roomh.ListRoomsResponse
			require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
			assert.Contains(t, bodyStr, `"rooms"`)
			assert.Equal(t, *tc.wantListPayload, got)
		})
	}
}

func TestRoomHandler_Create(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	cap0 := 0
	cap10 := 10
	desc := "room description"

	room := domain.Room{
		ID:          "room-1",
		Name:        "room-1",
		Description: desc,
		Capacity:    cap10,
		CreatedAt:   now,
	}

	wantCreateResp := roomh.CreateRoomResponse{
		Room: roomh.RoomItem{
			ID:          room.ID,
			Name:        room.Name,
			Description: &desc,
			Capacity:    &cap10,
			CreatedAt:   now,
		},
	}

	wantCreateRespNoDesc := roomh.CreateRoomResponse{
		Room: roomh.RoomItem{
			ID:          "room-2",
			Name:        "room-2",
			Description: nil,
			Capacity:    &cap0,
			CreatedAt:   now,
		},
	}

	wantCreateRespEmptyDesc := roomh.CreateRoomResponse{
		Room: roomh.RoomItem{
			ID:          "room-6",
			Name:        "room-6",
			Description: nil,
			Capacity:    &cap10,
			CreatedAt:   now,
		},
	}

	wantCreateRespCapacityNull := roomh.CreateRoomResponse{
		Room: roomh.RoomItem{
			ID:          "room-7",
			Name:        "room-7",
			Description: &desc,
			Capacity:    &cap0,
			CreatedAt:   now,
		},
	}

	tests := []struct {
		name            string
		actor           *principal.Principal
		body            string
		mockPrepare     func(fetchMock *MockcreateRoomUsecase)
		wantStatusCode  int
		wantError       *utils.ErrorResponse
		wantCreateResp  *roomh.CreateRoomResponse
	}{
		{
			name:           "unauthorized: principal missing",
			actor:          nil,
			body:           `{"name":"room-1"}`,
			wantStatusCode: http.StatusUnauthorized,
			wantError: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeUnauthorized,
					Message: "unauthorized",
				},
			},
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				createMock.EXPECT().
					Create(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
		},
		{
			name: "bad request: name is required",
			actor: &principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleAdmin,
			},
			body:            `{"name":"   "}`,
			wantStatusCode: http.StatusBadRequest,
			wantError: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeInvalidRequest,
					Message: "name is required",
				},
			},
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				createMock.EXPECT().
					Create(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
		},
		{
			name: "bad request: broken json",
			actor: &principal.Principal{
				UserID: "u-1",
				Role:   domain.RoleAdmin,
			},
			body: `{"name":`,
			wantStatusCode: http.StatusBadRequest,
			wantError: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeInvalidRequest,
					Message: "unexpected EOF",
				},
			},
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				createMock.EXPECT().
					Create(gomock.Any(), gomock.Any(), gomock.Any()).
					Times(0)
			},
		},
		{
			name: "forbidden: role user can't create",
			actor: &principal.Principal{
				UserID: "u-2",
				Role:   domain.RoleUser,
			},
			body:            `{"name":"room-1","description":"desc","capacity":10}`,
			wantStatusCode: http.StatusForbidden,
			wantError: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeForbidden,
					Message: domain.ErrForbidden.Error(),
				},
			},
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				descVal := "desc"
				capVal := 10
				createMock.EXPECT().
					Create(
						gomock.Any(),
						gomock.Eq(roomcreate.RoomCreateIn{Name: "room-1", Description: &descVal, Capacity: &capVal}),
						gomock.Eq(principal.Principal{UserID: "u-2", Role: domain.RoleUser}),
					).
					Return(domain.Room{}, domain.ErrForbidden)
			},
		},
		{
			name: "internal: createUC returns arbitrary error",
			actor: &principal.Principal{
				UserID: "u-3",
				Role:   domain.RoleAdmin,
			},
			body:            `{"name":"room-1","description":"desc","capacity":10}`,
			wantStatusCode: http.StatusInternalServerError,
			wantError: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeInternal,
					Message: "internal server error",
				},
			},
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				descVal := "desc"
				capVal := 10
				createMock.EXPECT().
					Create(
						gomock.Any(),
						gomock.Eq(roomcreate.RoomCreateIn{Name: "room-1", Description: &descVal, Capacity: &capVal}),
						gomock.Eq(principal.Principal{UserID: "u-3", Role: domain.RoleAdmin}),
					).
					Return(domain.Room{}, errors.New("db down"))
			},
		},
		{
			name: "success: creates room",
			actor: &principal.Principal{
				UserID: "u-4",
				Role:   domain.RoleAdmin,
			},
			body:            `{"name":" room-1 ","description":"room description","capacity":10}`,
			wantStatusCode: http.StatusCreated,
			wantCreateResp: &wantCreateResp,
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				descVal := "room description"
				capVal := 10
				createMock.EXPECT().
					Create(
						gomock.Any(),
						gomock.Eq(roomcreate.RoomCreateIn{Name: "room-1", Description: &descVal, Capacity: &capVal}),
						gomock.Eq(principal.Principal{UserID: "u-4", Role: domain.RoleAdmin}),
					).
					Return(room, nil)
			},
		},
		{
			name: "success: creates room with nil description",
			actor: &principal.Principal{
				UserID: "u-5",
				Role:   domain.RoleAdmin,
			},
			body:            `{"name":" room-2 ","capacity":0}`,
			wantStatusCode: http.StatusCreated,
			wantCreateResp: &wantCreateRespNoDesc,
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				capVal := 0
				createMock.EXPECT().
					Create(
						gomock.Any(),
						gomock.Eq(roomcreate.RoomCreateIn{Name: "room-2", Description: nil, Capacity: &capVal}),
						gomock.Eq(principal.Principal{UserID: "u-5", Role: domain.RoleAdmin}),
					).
					Return(domain.Room{ID: "room-2", Name: "room-2", Description: "", Capacity: capVal, CreatedAt: now}, nil)
			},
		},
		{
			name: "success: creates room with empty description",
			actor: &principal.Principal{
				UserID: "u-6",
				Role:   domain.RoleAdmin,
			},
			body:            `{"name":" room-6 ","description":"","capacity":10}`,
			wantStatusCode: http.StatusCreated,
			wantCreateResp: &wantCreateRespEmptyDesc,
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				descVal := ""
				capVal := 10
				createMock.EXPECT().
					Create(
						gomock.Any(),
						gomock.Eq(roomcreate.RoomCreateIn{Name: "room-6", Description: &descVal, Capacity: &capVal}),
						gomock.Eq(principal.Principal{UserID: "u-6", Role: domain.RoleAdmin}),
					).
					Return(domain.Room{ID: "room-6", Name: "room-6", Description: "", Capacity: capVal, CreatedAt: now}, nil)
			},
		},
		{
			name: "success: creates room with null capacity",
			actor: &principal.Principal{
				UserID: "u-7",
				Role:   domain.RoleAdmin,
			},
			body:            `{"name":" room-7 ","description":"room description","capacity":null}`,
			wantStatusCode: http.StatusCreated,
			wantCreateResp: &wantCreateRespCapacityNull,
			mockPrepare: func(createMock *MockcreateRoomUsecase) {
				descVal := "room description"
				createMock.EXPECT().
					Create(
						gomock.Any(),
						gomock.Eq(roomcreate.RoomCreateIn{Name: "room-7", Description: &descVal, Capacity: nil}),
						gomock.Eq(principal.Principal{UserID: "u-7", Role: domain.RoleAdmin}),
					).
					Return(domain.Room{ID: "room-7", Name: "room-7", Description: descVal, Capacity: 0, CreatedAt: now}, nil)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			createMock := NewMockcreateRoomUsecase(ctrl)
			if tc.mockPrepare != nil {
				tc.mockPrepare(createMock)
			}

			var bodyReader *bytes.Reader
			bodyReader = bytes.NewReader([]byte(tc.body))

			ctx := context.Background()
			if tc.actor != nil {
				ctx = jwtctx.WithPrincipal(ctx, tc.actor)
			}

			req := httptest.NewRequest(http.MethodPost, "/rooms/create", bodyReader).WithContext(ctx)
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			h := roomh.NewRoomHandler(nil, createMock)
			h.Create(rr, req)

			assert.Equal(t, tc.wantStatusCode, rr.Code)
			assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")

			bodyBytes := rr.Body.Bytes()

			if tc.wantError != nil {
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
				assert.Equal(t, *tc.wantError, got)
				assert.Contains(t, string(bodyBytes), `"error"`)
				return
			}

			require.NotNil(t, tc.wantCreateResp)
			var got roomh.CreateRoomResponse
			require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
			assert.Equal(t, *tc.wantCreateResp, got)
			assert.Contains(t, string(bodyBytes), `"room"`)
		})
	}
}

