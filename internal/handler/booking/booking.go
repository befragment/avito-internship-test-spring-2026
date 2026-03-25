package booking

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
	fetchadmin "github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/fetch/admin"
	"github.com/avito-internships/test-backend-1-befragment/pkg/auth/jwtprovider"
	"github.com/go-chi/chi/v5"
)

type BookingHandler struct {
	cancelUC     cancelUsecase
	fetchadminUC fetchadminUsecase
	fetchuserUC  fetchuserUsecase
	createUC     createUsecase
}

func NewBookingHandler(
	cancelUC cancelUsecase,
	fetchadminUC fetchadminUsecase,
	fetchuserUC fetchuserUsecase,
	createUC createUsecase,
) *BookingHandler {
	return &BookingHandler{
		cancelUC:     cancelUC,
		fetchadminUC: fetchadminUC,
		fetchuserUC:  fetchuserUC,
		createUC:     createUC,
	}
}

// Cancel godoc
// @Summary Отменить бронь (только своя бронь, только user)
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param bookingId path string true "Booking ID"
// @Success 200 {object} CancelBookingResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /bookings/{bookingId}/cancel [post]
func (h *BookingHandler) Cancel(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := jwtprovider.PrincipalFromContext(ctx)
	if !ok || p == nil {
		utils.RespondUnauthorized(w, "unauthorized")
		return
	}

	bookingID := chi.URLParam(r, "bookingId")
	if bookingID == "" {
		utils.RespondBadRequest(w, "booking id is required")
		return
	}

	booking, err := h.cancelUC.Cancel(ctx, bookingID, *p)
	if err != nil {
		handleBookingCancelError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, toCancelBookingResponse(booking))
}

// Create godoc
// @Summary Создать бронь на слот (только user)
// @Tags Bookings
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateBookingRequest true "Create booking request"
// @Success 201 {object} CreateBookingResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Failure 409 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /bookings/create [post]
func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := jwtprovider.PrincipalFromContext(ctx)
	if !ok || p == nil {
		utils.RespondUnauthorized(w, "unauthorized")
		return
	}

	var req CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.RespondBadRequest(w, "invalid request body")
		return
	}

	if req.SlotID == "" {
		utils.RespondBadRequest(w, "slotId is required")
		return
	}

	booking, err := h.createUC.Create(ctx, req.SlotID, *p)
	if err != nil {
		handleBookingCreateError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusCreated, toCreateBookingResponse(booking))
}

// FetchAdmin godoc
// @Summary Список всех броней с пагинацией (только admin)
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1) minimum(1)
// @Param pageSize query int false "Page size" default(20) minimum(1) maximum(100)
// @Success 200 {object} FetchAdminBookingsResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /bookings/list [get]
func (h *BookingHandler) FetchAdmin(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	p, ok := jwtprovider.PrincipalFromContext(ctx)
	if !ok || p == nil {
		utils.RespondUnauthorized(w, "unauthorized")
		return
	}

	page, pageSize, err := parsePaginationParams(r)
	if err != nil {
		utils.RespondBadRequest(w, err.Error())
		return
	}

	out, err := h.fetchadminUC.FetchMany(ctx, *p, fetchadmin.FetchBookingsAdminIn{
		Page:     page,
		PageSize: pageSize,
	})
	if err != nil {
		handleBookingFetchAdminError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, toFetchAdminBookingsResponse(out))
}

func parsePaginationParams(r *http.Request) (int, int, error) {
	page := 1
	pageSize := 20

	if rawPage := r.URL.Query().Get("page"); rawPage != "" {
		parsedPage, err := strconv.Atoi(rawPage)
		if err != nil || parsedPage <= 0 {
			return 0, 0, domain.ErrInvalidPagination
		}
		page = parsedPage
	}

	if rawPageSize := r.URL.Query().Get("pageSize"); rawPageSize != "" {
		parsedPageSize, err := strconv.Atoi(rawPageSize)
		if err != nil || parsedPageSize <= 0 {
			return 0, 0, domain.ErrInvalidPagination
		}
		pageSize = parsedPageSize
	}

	return page, pageSize, nil
}

// FetchUser godoc
// @Summary Список броней текущего пользователя (только user)
// @Tags Bookings
// @Security BearerAuth
// @Produce json
// @Success 200 {object} FetchUserBookingsResponse
// @Failure 401 {object} utils.ErrorResponse
// @Failure 403 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /bookings/my [get]
func (h *BookingHandler) FetchUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	p, ok := jwtprovider.PrincipalFromContext(ctx)
	if !ok || p == nil {
		utils.RespondUnauthorized(w, "unauthorized")
		return
	}

	bookings, err := h.fetchuserUC.FetchMany(ctx, *p)
	if err != nil {
		handleBookingFetchUserError(w, err)
		return
	}

	utils.RespondWithJSON(w, http.StatusOK, toFetchUserBookingsResponse(bookings))
}
