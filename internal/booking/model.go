// Package booking
package booking

import "errors"

var ErrSeatAlreadyBooked = errors.New("seat is already taken")

type Booking struct {
	ID      string
	MovieID string
	SeatID  string
	UserID  string
	Status  string
}
