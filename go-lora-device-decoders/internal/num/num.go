// Package num provides small numeric helpers shared by decoder packages.
package num

import "math"

// Ptr returns a pointer to v.
func Ptr[T any](v T) *T { return &v }

// Round rounds v to the given number of decimal places.
func Round(v float64, places int) float64 {
	f := math.Pow10(places)
	return math.Round(v*f) / f
}
