package booking_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/booking"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	fetchadmin "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/fetch/admin"
	jwtctx "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type bookingPrepare func(
	cancel *MockcancelUsecase,
	fetchAdmin *MockfetchadminUsecase,
	fetchUser *MockfetchuserUsecase,
	create *MockcreateUsecase,
)

func newCancelRequest(bookingID string, p *principal.Principal) *http.Request {
	url := "/bookings/" + bookingID + "/cancel"
	req := httptest.NewRequest(http.MethodPost, url, nil)

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("bookingId", bookingID)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)
	if p != nil {
		ctx = jwtctx.WithPrincipal(ctx, p)
	}

	return req.WithContext(ctx)
}

func newCreateRequest(body string, p *principal.Principal) *http.Request {
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	ctx := req.Context()
	if p != nil {
		ctx = jwtctx.WithPrincipal(ctx, p)
	}
	return req.WithContext(ctx)
}

func newFetchAdminRequest(rawQuery string, p *principal.Principal) *http.Request {
	url := "/bookings/list"
	if rawQuery != "" {
		url += "?" + rawQuery
	}
	req := httptest.NewRequest(http.MethodGet, url, nil)
	ctx := req.Context()
	if p != nil {
		ctx = jwtctx.WithPrincipal(ctx, p)
	}
	return req.WithContext(ctx)
}

func newFetchUserRequest(p *principal.Principal) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	ctx := req.Context()
	if p != nil {
		ctx = jwtctx.WithPrincipal(ctx, p)
	}
	return req.WithContext(ctx)
}

func TestBookingHandler_Cancel(t *testing.T) {
	t.Parallel()

	user := &principal.Principal{UserID: "u-1", Role: domain.RoleUser}
	admin := &principal.Principal{UserID: "a-1", Role: domain.RoleAdmin}
	created := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	// Usecase returns the persisted booking after cancel (or unchanged if already cancelled).
	cancelledBooking := domain.Booking{
		ID:        "b-1",
		SlotID:    "s-1",
		UserID:    user.UserID,
		Status:    domain.BookingStatusCancelled,
		CreatedAt: created,
	}

	tests := []struct {
		name        string
		req         *http.Request
		prepare     bookingPrepare
		expectation func(t *testing.T, rr *httptest.ResponseRecorder)
	}{
		{
			name: "unauthorized: principal missing",
			req:  newCancelRequest("b-1", nil),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnauthorized, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeUnauthorized, Message: "unauthorized"},
				}, got)
			},
		},
		{
			name: "bad request: booking id is required",
			req:  newCancelRequest("", user),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: "booking id is required"},
				}, got)
			},
		},
		{
			name: "forbidden: admin cannot cancel (endpoint is user-only)",
			req:  newCancelRequest("b-1", admin),
			prepare: func(cancel *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				cancel.EXPECT().Cancel(gomock.Any(), gomock.Eq("b-1"), gomock.Eq(*admin)).
					Return(domain.Booking{}, domain.ErrForbidden)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusForbidden, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeForbidden, Message: domain.ErrForbidden.Error()},
				}, got)
			},
		},
		{
			name: "forbidden: cancel returns ErrForbidden",
			req:  newCancelRequest("b-1", user),
			prepare: func(cancel *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				cancel.EXPECT().Cancel(gomock.Any(), gomock.Eq("b-1"), gomock.Eq(*user)).
					Return(domain.Booking{}, domain.ErrForbidden)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusForbidden, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeForbidden, Message: domain.ErrForbidden.Error()},
				}, got)
			},
		},
		{
			name: "forbidden: cancel returns ErrNotYourBooking",
			req:  newCancelRequest("b-2", user),
			prepare: func(cancel *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				cancel.EXPECT().Cancel(gomock.Any(), gomock.Eq("b-2"), gomock.Eq(*user)).
					Return(domain.Booking{}, domain.ErrNotYourBooking)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusForbidden, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeForbidden, Message: domain.ErrNotYourBooking.Error()},
				}, got)
			},
		},
		{
			name: "not found: cancel returns ErrBookingNotFound",
			req:  newCancelRequest("b-missing", user),
			prepare: func(cancel *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				cancel.EXPECT().Cancel(gomock.Any(), gomock.Eq("b-missing"), gomock.Eq(*user)).
					Return(domain.Booking{}, domain.ErrBookingNotFound)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeBookingNotFound, Message: domain.ErrBookingNotFound.Error()},
				}, got)
			},
		},
		{
			name: "internal: cancel returns arbitrary error",
			req:  newCancelRequest("b-err", user),
			prepare: func(cancel *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				cancel.EXPECT().Cancel(gomock.Any(), gomock.Eq("b-err"), gomock.Eq(*user)).
					Return(domain.Booking{}, errors.New("db down"))
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInternal, Message: "internal server error"},
				}, got)
			},
		},
		{
			name: "success: booking becomes cancelled",
			req:  newCancelRequest("b-1", user),
			prepare: func(cancel *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				cancel.EXPECT().Cancel(gomock.Any(), gomock.Eq("b-1"), gomock.Eq(*user)).
					Return(cancelledBooking, nil)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				bodyBytes := rr.Body.Bytes()
				assert.Contains(t, string(bodyBytes), `"booking"`)
				var payload struct {
					Booking struct {
						ID        string `json:"id"`
						SlotID    string `json:"slotId"`
						UserID    string `json:"userId"`
						Status    string `json:"status"`
						CreatedAt string `json:"createdAt"`
					} `json:"booking"`
				}
				require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&payload))
				assert.Equal(t, cancelledBooking.ID, payload.Booking.ID)
				assert.Equal(t, cancelledBooking.SlotID, payload.Booking.SlotID)
				assert.Equal(t, cancelledBooking.UserID, payload.Booking.UserID)
				assert.Equal(t, domain.BookingStatusCancelled, payload.Booking.Status)
				assert.Equal(t, created.UTC().Format(time.RFC3339), payload.Booking.CreatedAt)
			},
		},
		{
			name: "success: idempotent already cancelled booking returns 200 and status cancelled",
			req:  newCancelRequest("b-already-cancelled", user),
			prepare: func(cancel *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				already := cancelledBooking
				already.ID = "b-already-cancelled"
				cancel.EXPECT().Cancel(gomock.Any(), gomock.Eq("b-already-cancelled"), gomock.Eq(*user)).
					Return(already, nil)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var payload struct {
					Booking struct {
						ID     string `json:"id"`
						Status string `json:"status"`
					} `json:"booking"`
				}
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&payload))
				assert.Equal(t, "b-already-cancelled", payload.Booking.ID)
				assert.Equal(t, domain.BookingStatusCancelled, payload.Booking.Status)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			cancelM := NewMockcancelUsecase(ctrl)
			fetchAdminM := NewMockfetchadminUsecase(ctrl)
			fetchUserM := NewMockfetchuserUsecase(ctrl)
			createM := NewMockcreateUsecase(ctrl)
			tc.prepare(cancelM, fetchAdminM, fetchUserM, createM)

			rr := httptest.NewRecorder()
			h := booking.NewBookingHandler(cancelM, fetchAdminM, fetchUserM, createM)
			h.Cancel(rr, tc.req)

			tc.expectation(t, rr)
		})
	}
}

func TestBookingHandler_Create(t *testing.T) {
	t.Parallel()

	user := &principal.Principal{UserID: "u-1", Role: domain.RoleUser}
	admin := &principal.Principal{UserID: "a-1", Role: domain.RoleAdmin}
	created := time.Date(2026, 3, 2, 15, 0, 0, 0, time.UTC)
	sampleBooking := domain.Booking{
		ID:        "b-new",
		SlotID:    "slot-99",
		UserID:    user.UserID,
		Status:    domain.BookingStatusActive,
		CreatedAt: created,
	}

	tests := []struct {
		name        string
		req         *http.Request
		prepare     bookingPrepare
		expectation func(t *testing.T, rr *httptest.ResponseRecorder)
	}{
		{
			name: "unauthorized",
			req:  newCreateRequest(`{"slotId":"slot-99"}`, nil),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnauthorized, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeUnauthorized, Message: "unauthorized"},
				}, got)
			},
		},
		{
			name: "bad request: invalid json",
			req:  newCreateRequest(`{`, user),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: "invalid request body"},
				}, got)
			},
		},
		{
			name: "bad request: slotId required",
			req:  newCreateRequest(`{"slotId":""}`, user),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: "slotId is required"},
				}, got)
			},
		},
		{
			name: "forbidden: admin cannot create booking (user only)",
			req:  newCreateRequest(`{"slotId":"slot-1"}`, admin),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, create *MockcreateUsecase) {
				create.EXPECT().Create(gomock.Any(), gomock.Eq("slot-1"), gomock.Eq(*admin)).
					Return(domain.Booking{}, domain.ErrForbidden)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusForbidden, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeForbidden, Message: domain.ErrForbidden.Error()},
				}, got)
			},
		},
		{
			name: "forbidden: usecase returns ErrForbidden",
			req:  newCreateRequest(`{"slotId":"slot-1"}`, user),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, create *MockcreateUsecase) {
				create.EXPECT().Create(gomock.Any(), gomock.Eq("slot-1"), gomock.Eq(*user)).
					Return(domain.Booking{}, domain.ErrForbidden)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusForbidden, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeForbidden, Message: domain.ErrForbidden.Error()},
				}, got)
			},
		},
		{
			name: "bad request: slot in past",
			req:  newCreateRequest(`{"slotId":"slot-past"}`, user),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, create *MockcreateUsecase) {
				create.EXPECT().Create(gomock.Any(), gomock.Eq("slot-past"), gomock.Eq(*user)).
					Return(domain.Booking{}, domain.ErrSlotInPast)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: domain.ErrSlotInPast.Error()},
				}, got)
			},
		},
		{
			name: "conflict: slot already booked",
			req:  newCreateRequest(`{"slotId":"slot-taken"}`, user),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, create *MockcreateUsecase) {
				create.EXPECT().Create(gomock.Any(), gomock.Eq("slot-taken"), gomock.Eq(*user)).
					Return(domain.Booking{}, domain.ErrSlotAlreadyBooked)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusConflict, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeSlotAlreadyBooked, Message: domain.ErrSlotAlreadyBooked.Error()},
				}, got)
			},
		},
		{
			name: "not found: slot",
			req:  newCreateRequest(`{"slotId":"slot-missing"}`, user),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, create *MockcreateUsecase) {
				create.EXPECT().Create(gomock.Any(), gomock.Eq("slot-missing"), gomock.Eq(*user)).
					Return(domain.Booking{}, domain.ErrSlotNotFound)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeSlotNotFound, Message: domain.ErrSlotNotFound.Error()},
				}, got)
			},
		},
		{
			name: "internal",
			req:  newCreateRequest(`{"slotId":"slot-x"}`, user),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, create *MockcreateUsecase) {
				create.EXPECT().Create(gomock.Any(), gomock.Eq("slot-x"), gomock.Eq(*user)).
					Return(domain.Booking{}, errors.New("db down"))
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInternal, Message: "internal server error"},
				}, got)
			},
		},
		{
			name: "success",
			req:  newCreateRequest(`{"slotId":"slot-99"}`, user),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, _ *MockfetchuserUsecase, create *MockcreateUsecase) {
				create.EXPECT().Create(gomock.Any(), gomock.Eq("slot-99"), gomock.Eq(*user)).
					Return(sampleBooking, nil)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusCreated, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var payload struct {
					Booking struct {
						ID             string `json:"id"`
						SlotID         string `json:"slotId"`
						UserID         string `json:"userId"`
						Status         string `json:"status"`
						ConferenceLink string `json:"conferenceLink"`
						CreatedAt      string `json:"createdAt"`
					} `json:"booking"`
				}
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&payload))
				assert.Equal(t, sampleBooking.ID, payload.Booking.ID)
				assert.Equal(t, sampleBooking.SlotID, payload.Booking.SlotID)
				assert.Equal(t, user.UserID, payload.Booking.UserID)
				assert.Equal(t, domain.BookingStatusActive, payload.Booking.Status)
				assert.Equal(t, sampleBooking.ConferenceLink, payload.Booking.ConferenceLink)
				assert.Equal(t, created.UTC().Format(time.RFC3339), payload.Booking.CreatedAt)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			cancelM := NewMockcancelUsecase(ctrl)
			fetchAdminM := NewMockfetchadminUsecase(ctrl)
			fetchUserM := NewMockfetchuserUsecase(ctrl)
			createM := NewMockcreateUsecase(ctrl)
			tc.prepare(cancelM, fetchAdminM, fetchUserM, createM)

			rr := httptest.NewRecorder()
			h := booking.NewBookingHandler(cancelM, fetchAdminM, fetchUserM, createM)
			h.Create(rr, tc.req)

			tc.expectation(t, rr)
		})
	}
}

func TestBookingHandler_FetchAdmin(t *testing.T) {
	t.Parallel()

	user := &principal.Principal{UserID: "u-1", Role: domain.RoleUser}
	admin := &principal.Principal{UserID: "a-1", Role: domain.RoleAdmin}
	out := fetchadmin.FetchBookingsAdminOut{
		Total:    2,
		Page:     1,
		PageSize: 20,
		Bookings: []domain.Booking{
			{ID: "b-1", SlotID: "s-1", UserID: "u-1", Status: domain.BookingStatusActive},
		},
	}

	tests := []struct {
		name        string
		req         *http.Request
		prepare     bookingPrepare
		expectation func(t *testing.T, rr *httptest.ResponseRecorder)
	}{
		{
			name: "unauthorized",
			req:  newFetchAdminRequest("", nil),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnauthorized, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeUnauthorized, Message: "unauthorized"},
				}, got)
			},
		},
		{
			name: "bad request: invalid page query",
			req:  newFetchAdminRequest("page=abc", admin),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: domain.ErrInvalidPagination.Error()},
				}, got)
			},
		},
		{
			name: "bad request: page zero",
			req:  newFetchAdminRequest("page=0", admin),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: domain.ErrInvalidPagination.Error()},
				}, got)
			},
		},
		{
			name: "forbidden: user cannot list all bookings (admin only)",
			req:  newFetchAdminRequest("", user),
			prepare: func(_ *MockcancelUsecase, fetchAdmin *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				fetchAdmin.EXPECT().FetchMany(
					gomock.Any(),
					gomock.Eq(*user),
					gomock.Eq(fetchadmin.FetchBookingsAdminIn{Page: 1, PageSize: 20}),
				).Return(fetchadmin.FetchBookingsAdminOut{}, domain.ErrForbidden)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusForbidden, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeForbidden, Message: domain.ErrForbidden.Error()},
				}, got)
			},
		},
		{
			name: "bad request: invalid pagination from usecase",
			req:  newFetchAdminRequest("pageSize=200", admin),
			prepare: func(_ *MockcancelUsecase, fetchAdmin *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				fetchAdmin.EXPECT().FetchMany(
					gomock.Any(),
					gomock.Eq(*admin),
					gomock.Eq(fetchadmin.FetchBookingsAdminIn{Page: 1, PageSize: 200}),
				).Return(fetchadmin.FetchBookingsAdminOut{}, domain.ErrInvalidPagination)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: domain.ErrInvalidPagination.Error()},
				}, got)
			},
		},
		{
			name: "internal",
			req:  newFetchAdminRequest("", admin),
			prepare: func(_ *MockcancelUsecase, fetchAdmin *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				fetchAdmin.EXPECT().FetchMany(
					gomock.Any(),
					gomock.Eq(*admin),
					gomock.Eq(fetchadmin.FetchBookingsAdminIn{Page: 1, PageSize: 20}),
				).Return(fetchadmin.FetchBookingsAdminOut{}, errors.New("db down"))
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInternal, Message: "internal server error"},
				}, got)
			},
		},
		{
			name: "success: default pagination",
			req:  newFetchAdminRequest("", admin),
			prepare: func(_ *MockcancelUsecase, fetchAdmin *MockfetchadminUsecase, _ *MockfetchuserUsecase, _ *MockcreateUsecase) {
				fetchAdmin.EXPECT().FetchMany(
					gomock.Any(),
					gomock.Eq(*admin),
					gomock.Eq(fetchadmin.FetchBookingsAdminIn{Page: 1, PageSize: 20}),
				).Return(out, nil)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				bodyBytes := rr.Body.Bytes()
				assert.Contains(t, string(bodyBytes), `"bookings"`)
				var payload struct {
					Bookings []struct {
						ID     string `json:"id"`
						SlotID string `json:"slotId"`
					} `json:"bookings"`
					Pagination struct {
						Page     int `json:"page"`
						PageSize int `json:"pageSize"`
						Total    int `json:"total"`
					} `json:"pagination"`
				}
				require.NoError(t, json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&payload))
				require.Len(t, payload.Bookings, 1)
				assert.Equal(t, out.Bookings[0].ID, payload.Bookings[0].ID)
				assert.Equal(t, out.Total, payload.Pagination.Total)
				assert.Equal(t, out.Page, payload.Pagination.Page)
				assert.Equal(t, out.PageSize, payload.Pagination.PageSize)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			cancelM := NewMockcancelUsecase(ctrl)
			fetchAdminM := NewMockfetchadminUsecase(ctrl)
			fetchUserM := NewMockfetchuserUsecase(ctrl)
			createM := NewMockcreateUsecase(ctrl)
			tc.prepare(cancelM, fetchAdminM, fetchUserM, createM)

			rr := httptest.NewRecorder()
			h := booking.NewBookingHandler(cancelM, fetchAdminM, fetchUserM, createM)
			h.FetchAdmin(rr, tc.req)

			tc.expectation(t, rr)
		})
	}
}

func TestBookingHandler_FetchUser(t *testing.T) {
	t.Parallel()

	user := &principal.Principal{UserID: "u-1", Role: domain.RoleUser}
	admin := &principal.Principal{UserID: "a-1", Role: domain.RoleAdmin}
	created := time.Date(2026, 3, 10, 14, 0, 0, 0, time.UTC)
	bookings := []domain.Booking{
		{
			ID:             "b-1",
			SlotID:         "s-1",
			UserID:         user.UserID,
			Status:         domain.BookingStatusActive,
			CreatedAt:      created,
			ConferenceLink: "https://meet.example/x",
		},
	}

	tests := []struct {
		name        string
		req         *http.Request
		prepare     bookingPrepare
		expectation func(t *testing.T, rr *httptest.ResponseRecorder)
	}{
		{
			name: "unauthorized",
			req:  newFetchUserRequest(nil),
			prepare: func(*MockcancelUsecase, *MockfetchadminUsecase, *MockfetchuserUsecase, *MockcreateUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusUnauthorized, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeUnauthorized, Message: "unauthorized"},
				}, got)
			},
		},
		{
			name: "forbidden: admin cannot fetch user bookings (user only)",
			req:  newFetchUserRequest(admin),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, fetchUser *MockfetchuserUsecase, _ *MockcreateUsecase) {
				fetchUser.EXPECT().FetchMany(gomock.Any(), gomock.Eq(*admin)).
					Return(nil, domain.ErrForbidden)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusForbidden, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeForbidden, Message: domain.ErrForbidden.Error()},
				}, got)
			},
		},
		{
			name: "internal",
			req:  newFetchUserRequest(user),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, fetchUser *MockfetchuserUsecase, _ *MockcreateUsecase) {
				fetchUser.EXPECT().FetchMany(gomock.Any(), gomock.Eq(*user)).
					Return(nil, errors.New("db down"))
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusInternalServerError, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInternal, Message: "internal server error"},
				}, got)
			},
		},
		{
			name: "success",
			req:  newFetchUserRequest(user),
			prepare: func(_ *MockcancelUsecase, _ *MockfetchadminUsecase, fetchUser *MockfetchuserUsecase, _ *MockcreateUsecase) {
				fetchUser.EXPECT().FetchMany(gomock.Any(), gomock.Eq(*user)).
					Return(bookings, nil)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusOK, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var payload struct {
					Bookings []struct {
						ID             string `json:"id"`
						SlotID         string `json:"slotId"`
						UserID         string `json:"userId"`
						Status         string `json:"status"`
						ConferenceLink string `json:"conferenceLink"`
						CreatedAt      string `json:"createdAt"`
					} `json:"bookings"`
				}
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&payload))
				require.Len(t, payload.Bookings, 1)
				assert.Equal(t, bookings[0].ID, payload.Bookings[0].ID)
				assert.Equal(t, bookings[0].SlotID, payload.Bookings[0].SlotID)
				assert.Equal(t, bookings[0].UserID, payload.Bookings[0].UserID)
				assert.Equal(t, bookings[0].Status, payload.Bookings[0].Status)
				assert.Equal(t, bookings[0].ConferenceLink, payload.Bookings[0].ConferenceLink)
				assert.Equal(t, created.UTC().Format(time.RFC3339), payload.Bookings[0].CreatedAt)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			cancelM := NewMockcancelUsecase(ctrl)
			fetchAdminM := NewMockfetchadminUsecase(ctrl)
			fetchUserM := NewMockfetchuserUsecase(ctrl)
			createM := NewMockcreateUsecase(ctrl)
			tc.prepare(cancelM, fetchAdminM, fetchUserM, createM)

			rr := httptest.NewRecorder()
			h := booking.NewBookingHandler(cancelM, fetchAdminM, fetchUserM, createM)
			h.FetchUser(rr, tc.req)

			tc.expectation(t, rr)
		})
	}
}
