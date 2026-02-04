package service

import "errors"

var (
	ErrNotFound           = errors.New("not found")
	ErrNoActiveBooking    = errors.New("no active booking")
	ErrBookingIntersect   = errors.New("booking intersect")
	ErrBookingInPast      = errors.New("booking in past")
	ErrBookingStarted     = errors.New("booking already started")
	ErrRoomNotFound       = errors.New("room not found")
	ErrInvalidCredentials = errors.New("invalid credentials")
)
