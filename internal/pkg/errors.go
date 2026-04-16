package pkg

import "errors"

// Auth
var ErrorUserAlreadyExists = errors.New("user with this email already exists")
var ErrorInvalidCredentials = errors.New("invalid credentials")
var ErrorUserNotFound = errors.New("user not found")

// Room
var ErrorInvalidRoomCapacity = errors.New("invalid capacity")
var ErrorRoomNotFound = errors.New("room not found")

// Schedule
var ErrorInvalidDaysOfWeek = errors.New("invalid days of week")
var ErrorInvalidStartTime = errors.New("invalid start time")
var ErrorInvalidEndTime = errors.New("invalid end time")
var ErrorScheduleExists = errors.New("schedule exists")
var ErrorScheduleNotFound = errors.New("schedule not found")

// Slot
var ErrorSlotNotFound = errors.New("slot not found")
var ErrorSlotAlreadyBooked = errors.New("slot already booked")

// Booking
var ErrorBookingNotFound = errors.New("booking not found")
var ErrorBookingForbidden = errors.New("cannot cancel another user's booking")
var ErrorInvalidPagination = errors.New("invalid pagination params")
