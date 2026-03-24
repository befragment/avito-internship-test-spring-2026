package booking

import (
	"errors"
	"net/http"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/handler/utils"
)

func handleBookingCancelError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrForbidden), errors.Is(err, domain.ErrNotYourBooking):
		utils.RespondForbidden(w, err.Error())
	case errors.Is(err, domain.ErrBookingNotFound):
		utils.RespondBookingNotFound(w, err.Error())
	default:
		utils.RespondInternalServerError(w, err)
	}
}

func handleBookingCreateError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrForbidden):
		utils.RespondForbidden(w, err.Error())
	case errors.Is(err, domain.ErrSlotInPast):
		utils.RespondBadRequest(w, err.Error())
	case errors.Is(err, domain.ErrSlotAlreadyBooked):
		utils.RespondSlotAlreadyBooked(w, err.Error())
	case errors.Is(err, domain.ErrSlotNotFound):
		utils.RespondSlotNotFound(w, err.Error())
	default:
		utils.RespondInternalServerError(w, err)
	}
}

func handleBookingFetchAdminError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrForbidden):
		utils.RespondForbidden(w, err.Error())
	case errors.Is(err, domain.ErrInvalidPagination):
		utils.RespondBadRequest(w, err.Error())
	default:
		utils.RespondInternalServerError(w, err)
	}
}

func handleBookingFetchUserError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrForbidden):
		utils.RespondForbidden(w, err.Error())
	default:
		utils.RespondInternalServerError(w, err)
	}
}
