package slots_test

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
	slosh "github.com/avito-internships/test-backend-1-befragment/internal/handler/slots"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	fetchuc "github.com/avito-internships/test-backend-1-befragment/internal/usecase/slots/fetch"
	jwtctx "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newFetchRequest(roomID, dateStr string, p *principal.Principal) *http.Request {
	url := "/rooms/" + roomID + "/slots/list"
	if dateStr != "" {
		url += "?date=" + dateStr
	}

	req := httptest.NewRequest(http.MethodGet, url, nil)

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("roomId", roomID)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)

	if p != nil {
		ctx = jwtctx.WithPrincipal(ctx, p)
	}

	return req.WithContext(ctx)
}

func TestSlotsHandler_Fetch(t *testing.T) {
	t.Parallel()

	slotStart := time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)
	slotEnd := time.Date(2026, 3, 1, 10, 30, 0, 0, time.UTC)

	allowedPrincipal := &principal.Principal{UserID: "u-1", Role: domain.RoleUser}

	tests := []struct {
		name           string
		roomID         string
		dateStr        string
		principal      *principal.Principal
		mockPrepare    func(fetchMock *MockfetchAvailableSlotsUsecase)
		wantStatusCode int
		wantErr        *utils.ErrorResponse
		wantResp       *slosh.FetchAvailableSlotsResponse
		wantBodyKey    string
	}{
		{
			name:           "unauthorized: principal missing",
			roomID:         "room-1",
			dateStr:        "2026-03-01",
			principal:      nil,
			wantStatusCode: http.StatusUnauthorized,
			wantErr: &utils.ErrorResponse{
				Error: utils.ErrorBody{Code: utils.ErrCodeUnauthorized, Message: "unauthorized"},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				fetchMock.EXPECT().Fetch(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
			wantBodyKey: "error",
		},
		{
			name:           "bad request: room id is required",
			roomID:         "",
			dateStr:        "2026-03-01",
			principal:      allowedPrincipal,
			wantStatusCode: http.StatusBadRequest,
			wantErr: &utils.ErrorResponse{
				Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: "room id is required"},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				fetchMock.EXPECT().Fetch(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
			wantBodyKey: "error",
		},
		{
			name:           "bad request: date is required",
			roomID:         "room-1",
			dateStr:        "",
			principal:      allowedPrincipal,
			wantStatusCode: http.StatusBadRequest,
			wantErr: &utils.ErrorResponse{
				Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: "date is required"},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				fetchMock.EXPECT().Fetch(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
			wantBodyKey: "error",
		},
		{
			name:           "bad request: invalid date",
			roomID:         "room-1",
			dateStr:        "2026-99-01",
			principal:      allowedPrincipal,
			wantStatusCode: http.StatusBadRequest,
			wantErr: &utils.ErrorResponse{
				Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: "invalid date"},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				fetchMock.EXPECT().Fetch(gomock.Any(), gomock.Any(), gomock.Any()).Times(0)
			},
			wantBodyKey: "error",
		},
		{
			name:           "forbidden: fetch returns domain.ErrForbidden",
			roomID:         "room-1",
			dateStr:        "2026-03-01",
			principal:      allowedPrincipal,
			wantStatusCode: http.StatusForbidden,
			wantErr: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeForbidden,
					Message: domain.ErrForbidden.Error(),
				},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				expectedDate := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
				fetchMock.EXPECT().
					Fetch(
						gomock.Any(),
						gomock.Eq(fetchuc.FetchAvailableSlotsIn{RoomID: "room-1", Date: expectedDate}),
						gomock.Eq(*allowedPrincipal),
					).
					Return(nil, domain.ErrForbidden)
			},
			wantBodyKey: "error",
		},
		{
			name:           "not found: fetch returns domain.ErrRoomNotFound",
			roomID:         "room-2",
			dateStr:        "2026-03-01",
			principal:      allowedPrincipal,
			wantStatusCode: http.StatusNotFound,
			wantErr: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeRoomNotFound,
					Message: domain.ErrRoomNotFound.Error(),
				},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				expectedDate := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
				fetchMock.EXPECT().
					Fetch(
						gomock.Any(),
						gomock.Eq(fetchuc.FetchAvailableSlotsIn{RoomID: "room-2", Date: expectedDate}),
						gomock.Eq(*allowedPrincipal),
					).
					Return(nil, domain.ErrRoomNotFound)
			},
			wantBodyKey: "error",
		},
		{
			name:           "internal: fetch returns arbitrary error",
			roomID:         "room-3",
			dateStr:        "2026-03-01",
			principal:      allowedPrincipal,
			wantStatusCode: http.StatusInternalServerError,
			wantErr: &utils.ErrorResponse{
				Error: utils.ErrorBody{
					Code:    utils.ErrCodeInternal,
					Message: "internal server error",
				},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				expectedDate := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
				fetchMock.EXPECT().
					Fetch(
						gomock.Any(),
						gomock.Eq(fetchuc.FetchAvailableSlotsIn{RoomID: "room-3", Date: expectedDate}),
						gomock.Eq(*allowedPrincipal),
					).
					Return(nil, errors.New("db down"))
			},
			wantBodyKey: "error",
		},
		{
			name:           "success: returns slots",
			roomID:         "room-4",
			dateStr:        "2026-03-01",
			principal:      allowedPrincipal,
			wantStatusCode: http.StatusOK,
			wantResp: &slosh.FetchAvailableSlotsResponse{
				Slots: []slosh.SlotItem{
					{ID: "slot-1", RoomID: "room-4", Start: slotStart, End: slotEnd},
				},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				expectedDate := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
				fetchMock.EXPECT().
					Fetch(
						gomock.Any(),
						gomock.Eq(fetchuc.FetchAvailableSlotsIn{RoomID: "room-4", Date: expectedDate}),
						gomock.Eq(*allowedPrincipal),
					).
					Return([]domain.Slot{
						{ID: "slot-1", RoomID: "room-4", Start: slotStart, End: slotEnd},
					}, nil)
			},
			wantBodyKey: "slots",
		},
		{
			name:           "success: returns empty slots",
			roomID:         "room-5",
			dateStr:        "2026-03-01",
			principal:      allowedPrincipal,
			wantStatusCode: http.StatusOK,
			wantResp: &slosh.FetchAvailableSlotsResponse{
				Slots: []slosh.SlotItem{},
			},
			mockPrepare: func(fetchMock *MockfetchAvailableSlotsUsecase) {
				expectedDate := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
				fetchMock.EXPECT().
					Fetch(
						gomock.Any(),
						gomock.Eq(fetchuc.FetchAvailableSlotsIn{RoomID: "room-5", Date: expectedDate}),
						gomock.Eq(*allowedPrincipal),
					).
					Return([]domain.Slot{}, nil)
			},
			wantBodyKey: "slots",
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			fetchMock := NewMockfetchAvailableSlotsUsecase(ctrl)
			tc.mockPrepare(fetchMock)

			req := newFetchRequest(tc.roomID, tc.dateStr, tc.principal)
			rr := httptest.NewRecorder()

			h := slosh.NewSlotsHandler(fetchMock)
			h.Fetch(rr, req)

			assert.Equal(t, tc.wantStatusCode, rr.Code)
			assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")

			bodyBytes := rr.Body.Bytes()
			assert.Contains(t, string(bodyBytes), `"`+tc.wantBodyKey+`"`)

			if tc.wantErr != nil {
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
				assert.Equal(t, *tc.wantErr, got)
				return
			}

			require.NotNil(t, tc.wantResp)
			var got slosh.FetchAvailableSlotsResponse
			require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&got))
			assert.Equal(t, *tc.wantResp, got)
		})
	}
}
