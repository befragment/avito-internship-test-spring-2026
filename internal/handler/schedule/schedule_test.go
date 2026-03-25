package schedule_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/schedule"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	schedulecreate "github.com/avito-internships/test-backend-1-befragment/internal/usecase/schedule/create"
	jwtctx "github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/principal"
	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type schedulePrepare func(m *MockcreateScheduleUsecase)

func newCreateScheduleRequest(roomID, body string, p *principal.Principal) *http.Request {
	url := "/rooms/" + roomID + "/schedule/create"
	req := httptest.NewRequest(http.MethodPost, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	routeCtx := chi.NewRouteContext()
	routeCtx.URLParams.Add("roomId", roomID)
	ctx := context.WithValue(req.Context(), chi.RouteCtxKey, routeCtx)
	if p != nil {
		ctx = jwtctx.WithPrincipal(ctx, p)
	}

	return req.WithContext(ctx)
}

func TestScheduleHandler_Create(t *testing.T) {
	t.Parallel()

	admin := &principal.Principal{UserID: "a-1", Role: domain.RoleAdmin}
	user := &principal.Principal{UserID: "u-1", Role: domain.RoleUser}

	validBody := `{"daysOfWeek":[1,2,3],"startTime":"09:00","endTime":"18:00"}`
	wantIn := schedulecreate.ScheduleCreateIn{
		RoomID:     "room-1",
		DaysOfWeek: []int{1, 2, 3},
		StartTime:  domain.TimeOfDay{Hour: 9, Minute: 0},
		EndTime:    domain.TimeOfDay{Hour: 18, Minute: 0},
	}
	sampleSchedule := domain.Schedule{
		ID:         "sch-1",
		RoomID:     "room-1",
		DaysOfWeek: []int{1, 2, 3},
		StartTime:  wantIn.StartTime,
		EndTime:    wantIn.EndTime,
	}

	tests := []struct {
		name        string
		req         *http.Request
		prepare     schedulePrepare
		expectation func(t *testing.T, rr *httptest.ResponseRecorder)
	}{
		{
			name: "unauthorized",
			req:  newCreateScheduleRequest("room-1", validBody, nil),
			prepare: func(*MockcreateScheduleUsecase) {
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
			req:  newCreateScheduleRequest("room-1", `{`, admin),
			prepare: func(*MockcreateScheduleUsecase) {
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
			name: "bad request: room id is required",
			req:  newCreateScheduleRequest("", validBody, admin),
			prepare: func(*MockcreateScheduleUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: "room id is required"},
				}, got)
			},
		},
		{
			name: "bad request: invalid start time",
			req:  newCreateScheduleRequest("room-1", `{"daysOfWeek":[1],"startTime":"09:5","endTime":"18:00"}`, admin),
			prepare: func(*MockcreateScheduleUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: domain.ErrInvalidScheduleWindow.Error()},
				}, got)
			},
		},
		{
			name: "bad request: invalid end time",
			req:  newCreateScheduleRequest("room-1", `{"daysOfWeek":[1],"startTime":"09:00","endTime":"18:x"}`, admin),
			prepare: func(*MockcreateScheduleUsecase) {
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: domain.ErrInvalidScheduleWindow.Error()},
				}, got)
			},
		},
		{
			name: "forbidden: user cannot create schedule (admin only)",
			req:  newCreateScheduleRequest("room-1", validBody, user),
			prepare: func(m *MockcreateScheduleUsecase) {
				m.EXPECT().Create(gomock.Any(), gomock.Eq(wantIn), gomock.Eq(*user)).
					Return(domain.Schedule{}, domain.ErrForbidden)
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
			name: "bad request: usecase returns invalid days range",
			req:  newCreateScheduleRequest("room-1", validBody, admin),
			prepare: func(m *MockcreateScheduleUsecase) {
				m.EXPECT().Create(gomock.Any(), gomock.Eq(wantIn), gomock.Eq(*admin)).
					Return(domain.Schedule{}, domain.ErrInvalidScheduleDaysRange)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusBadRequest, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeInvalidRequest, Message: domain.ErrInvalidScheduleDaysRange.Error()},
				}, got)
			},
		},
		{
			name: "conflict: schedule already exists",
			req:  newCreateScheduleRequest("room-1", validBody, admin),
			prepare: func(m *MockcreateScheduleUsecase) {
				m.EXPECT().Create(gomock.Any(), gomock.Eq(wantIn), gomock.Eq(*admin)).
					Return(domain.Schedule{}, domain.ErrScheduleAlreadyExists)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusConflict, rr.Code)
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeScheduleExists, Message: domain.ErrScheduleAlreadyExists.Error()},
				}, got)
			},
		},
		{
			name: "not found: room does not exist",
			req:  newCreateScheduleRequest("missing-room", validBody, admin),
			prepare: func(m *MockcreateScheduleUsecase) {
				wantMissing := schedulecreate.ScheduleCreateIn{
					RoomID:     "missing-room",
					DaysOfWeek: []int{1, 2, 3},
					StartTime:  domain.TimeOfDay{Hour: 9, Minute: 0},
					EndTime:    domain.TimeOfDay{Hour: 18, Minute: 0},
				}
				m.EXPECT().Create(gomock.Any(), gomock.Eq(wantMissing), gomock.Eq(*admin)).
					Return(domain.Schedule{}, domain.ErrRoomNotFound)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusNotFound, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var got utils.ErrorResponse
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&got))
				assert.Equal(t, utils.ErrorResponse{
					Error: utils.ErrorBody{Code: utils.ErrCodeRoomNotFound, Message: domain.ErrRoomNotFound.Error()},
				}, got)
			},
		},
		{
			name: "internal",
			req:  newCreateScheduleRequest("room-1", validBody, admin),
			prepare: func(m *MockcreateScheduleUsecase) {
				m.EXPECT().Create(gomock.Any(), gomock.Eq(wantIn), gomock.Eq(*admin)).
					Return(domain.Schedule{}, errors.New("db down"))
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
			req:  newCreateScheduleRequest("room-1", validBody, admin),
			prepare: func(m *MockcreateScheduleUsecase) {
				m.EXPECT().Create(gomock.Any(), gomock.Eq(wantIn), gomock.Eq(*admin)).
					Return(sampleSchedule, nil)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusCreated, rr.Code)
				assert.Contains(t, rr.Header().Get("Content-Type"), "application/json")
				var payload struct {
					Schedule struct {
						ID         string `json:"id"`
						RoomID     string `json:"roomId"`
						DaysOfWeek []int  `json:"daysOfWeek"`
						StartTime  string `json:"startTime"`
						EndTime    string `json:"endTime"`
					} `json:"schedule"`
				}
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&payload))
				assert.Equal(t, sampleSchedule.ID, payload.Schedule.ID)
				assert.Equal(t, sampleSchedule.RoomID, payload.Schedule.RoomID)
				assert.Equal(t, sampleSchedule.DaysOfWeek, payload.Schedule.DaysOfWeek)
				assert.Equal(t, "09:00", payload.Schedule.StartTime)
				assert.Equal(t, "18:00", payload.Schedule.EndTime)
			},
		},
		{
			name: "success: time range 00:00 to 23:30",
			req:  newCreateScheduleRequest("room-1", `{"daysOfWeek":[5],"startTime":"00:00","endTime":"23:30"}`, admin),
			prepare: func(m *MockcreateScheduleUsecase) {
				wantEdge := schedulecreate.ScheduleCreateIn{
					RoomID:     "room-1",
					DaysOfWeek: []int{5},
					StartTime:  domain.TimeOfDay{Hour: 0, Minute: 0},
					EndTime:    domain.TimeOfDay{Hour: 23, Minute: 30},
				}
				sch := domain.Schedule{
					ID:         "sch-edge",
					RoomID:     "room-1",
					DaysOfWeek: []int{5},
					StartTime:  wantEdge.StartTime,
					EndTime:    wantEdge.EndTime,
				}
				m.EXPECT().Create(gomock.Any(), gomock.Eq(wantEdge), gomock.Eq(*admin)).
					Return(sch, nil)
			},
			expectation: func(t *testing.T, rr *httptest.ResponseRecorder) {
				assert.Equal(t, http.StatusCreated, rr.Code)
				var payload struct {
					Schedule struct {
						StartTime string `json:"startTime"`
						EndTime   string `json:"endTime"`
					} `json:"schedule"`
				}
				require.NoError(t, json.NewDecoder(bytes.NewReader(rr.Body.Bytes())).Decode(&payload))
				assert.Equal(t, "00:00", payload.Schedule.StartTime)
				assert.Equal(t, "23:30", payload.Schedule.EndTime)
			},
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctrl := gomock.NewController(t)
			createM := NewMockcreateScheduleUsecase(ctrl)
			tc.prepare(createM)

			rr := httptest.NewRecorder()
			h := schedule.NewScheduleHandler(createM)
			h.Create(rr, tc.req)

			tc.expectation(t, rr)
		})
	}
}
