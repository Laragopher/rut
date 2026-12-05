package rut

import (
	"errors"
	"fmt"
)

var (
	// ErrEmpty matches the error returned when a text holds fewer than two
	// digits or K characters. Use [errors.Is]; the error itself is an [*EmptyError].
	ErrEmpty = errors.New("rut: the text needs at least 2 digits or K characters")

	// ErrInvalid is returned by [Rut.Validate] when the verification digit or
	// the number range is wrong.
	ErrInvalid = errors.New("rut: the number is out of range or the verification digit is wrong")

	// ErrCapacity matches the error returned when a unique [Generator] is asked
	// for more RUTs than its range holds. The error itself is a [*CapacityError].
	ErrCapacity = errors.New("rut: the generator was asked for more unique RUTs than its range holds")
)

// EmptyError reports how many valid characters a text had when it had too few.
type EmptyError struct {
	// Given is the count of characters left after removing the invalid ones.
	Given int
}

// Error returns the message with the count of given characters.
func (e *EmptyError) Error() string {
	return fmt.Sprintf("rut: the text needs at least 2 digits or K characters, but it had %d", e.Given)
}

// Is reports whether target is [ErrEmpty].
func (e *EmptyError) Is(target error) bool { return target == ErrEmpty }

// CapacityError reports a unique [Generator] asked for more RUTs than exist in
// its range.
type CapacityError struct {
	// Iterations is the count asked for.
	Iterations int
	// Possible is the count of distinct RUTs in the range.
	Possible int
}

// Error returns the message with both counts.
func (e *CapacityError) Error() string {
	return fmt.Sprintf("rut: the generator was asked for %d unique RUTs, but its range holds %d", e.Iterations, e.Possible)
}

// Is reports whether target is [ErrCapacity].
func (e *CapacityError) Is(target error) bool { return target == ErrCapacity }
