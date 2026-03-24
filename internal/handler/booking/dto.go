package booking

import (
	"time"

	"github.com/avito-internships/test-backend-1-befragment/internal/domain"
	"github.com/avito-internships/test-backend-1-befragment/internal/usecase/booking/fetch/admin"
)

type BookingResponse struct {
	ID             string `json:"id"`
	SlotID         string `json:"slotId"`
	UserID         string `json:"userId"`
	Status         string `json:"status"`
	ConferenceLink string `json:"conferenceLink,omitempty"`
	CreatedAt      string `json:"createdAt,omitempty"`
}

type CancelBookingResponse struct {
	Booking BookingResponse `json:"booking"`
}

func toBookingResponse(b domain.Booking) BookingResponse {
	resp := BookingResponse{
		ID:             b.ID,
		SlotID:         b.SlotID,
		UserID:         b.UserID,
		Status:         string(b.Status),
		ConferenceLink: b.ConferenceLink,
	}

	if !b.CreatedAt.IsZero() {
		resp.CreatedAt = b.CreatedAt.UTC().Format(time.RFC3339)
	}

	return resp
}

func toCancelBookingResponse(b domain.Booking) CancelBookingResponse {
	return CancelBookingResponse{
		Booking: toBookingResponse(b),
	}
}

type CreateBookingRequest struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type CreateBookingResponse struct {
	Booking BookingResponse `json:"booking"`
}

func toCreateBookingResponse(b domain.Booking) CreateBookingResponse {
	return CreateBookingResponse{
		Booking: toBookingResponse(b),
	}
}

type PaginationResponse struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

type FetchAdminBookingsResponse struct {
	Bookings   []BookingResponse  `json:"bookings"`
	Pagination PaginationResponse `json:"pagination"`
}

type FetchUserBookingsResponse struct {
	Bookings []BookingResponse `json:"bookings"`
}

func toFetchAdminBookingsResponse(out fetch.FetchBookingsAdminOut) FetchAdminBookingsResponse {
	resp := FetchAdminBookingsResponse{
		Bookings: make([]BookingResponse, 0, len(out.Bookings)),
		Pagination: PaginationResponse{
			Page:     out.Page,
			PageSize: out.PageSize,
			Total:    out.Total,
		},
	}

	for _, booking := range out.Bookings {
		resp.Bookings = append(resp.Bookings, toBookingResponse(booking))
	}

	return resp
}

func toFetchUserBookingsResponse(bookings []domain.Booking) FetchUserBookingsResponse {
	resp := FetchUserBookingsResponse{
		Bookings: make([]BookingResponse, 0, len(bookings)),
	}

	for _, booking := range bookings {
		resp.Bookings = append(resp.Bookings, toBookingResponse(booking))
	}

	return resp
}
