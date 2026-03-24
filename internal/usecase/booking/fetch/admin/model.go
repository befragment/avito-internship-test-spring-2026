package fetch

import "github.com/avito-internships/test-backend-1-befragment/internal/domain"

type FetchBookingsAdminIn struct {
	Page     int
	PageSize int
}

type FetchBookingsAdminOut struct {
	Total    int
	Page     int
	PageSize int
	Bookings []domain.Booking
}
