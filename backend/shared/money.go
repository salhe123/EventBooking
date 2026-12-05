package shared

import "math"

// PlatformFee computes the platform fee in minor units.
// bps is basis points: 500 means 5.00 percent. The remainder stays with the organizer.
func PlatformFee(gross int64, bps int) (int64, error) {
	if gross < 0 || bps < 0 || bps > 10000 {
		return 0, errMoney
	}
	if gross > 0 && int64(bps) > math.MaxInt64/gross {
		return 0, errMoney
	}
	return gross * int64(bps) / 10000, nil
}

// Add sums two minor-unit amounts and rejects overflow.
func Add(left, right int64) (int64, error) {
	if right > 0 && left > math.MaxInt64-right {
		return 0, errMoney
	}
	if right < 0 && left < math.MinInt64-right {
		return 0, errMoney
	}
	return left + right, nil
}

// LineTotal multiplies a unit price by a quantity without overflowing.
func LineTotal(unitCents int64, quantity int) (int64, error) {
	if unitCents < 0 || quantity <= 0 {
		return 0, errMoney
	}
	if unitCents > 0 && int64(quantity) > math.MaxInt64/unitCents {
		return 0, errMoney
	}
	return unitCents * int64(quantity), nil
}

type moneyError struct{}

func (moneyError) Error() string { return "invalid money calculation" }

var errMoney = moneyError{}
