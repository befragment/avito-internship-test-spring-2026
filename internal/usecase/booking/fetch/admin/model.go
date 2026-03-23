package fetch

import "github.com/avito-internships/test-backend-1-befragment/internal/domain"

type FetchBookingsAdminIn struct {
	Page     int
	PageSize int
}

type FetchBookingsAdminOut struct {
	Total    int
	Bookings []domain.Booking
}
