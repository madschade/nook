package models

import "math/bits"

// Digit is 1 to 9, or Empty.
type Digit uint8

// Empty is the digit of a cell with nothing in it.
const Empty Digit = 0

// Digits is a set of digits: bit d is digit d.
type Digits uint16

// AllDigits is 1 to 9.
const AllDigits Digits = 0b11_1111_1110

// DigitsOf is the set of the given digits.
func DigitsOf(digits ...Digit) Digits {
	var s Digits
	for _, d := range digits {
		s |= 1 << d
	}
	return s
}

// Has reports whether d is in the set.
func (s Digits) Has(d Digit) bool { return s&(1<<d) != 0 }

// With is the set and every digit in other.
func (s Digits) With(other Digits) Digits { return s | other }

// Without is the set less every digit in other.
func (s Digits) Without(other Digits) Digits { return s &^ other }

// Toggle is the set with d added if missing, removed if there.
func (s Digits) Toggle(d Digit) Digits { return s ^ 1<<d }

// Count is how many digits are in the set.
func (s Digits) Count() int { return bits.OnesCount16(uint16(s)) }

// Lowest is the smallest digit in a set that has one.
func (s Digits) Lowest() Digit { return Digit(bits.TrailingZeros16(uint16(s))) }
