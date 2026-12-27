// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package odt

import (
	"math"
	"testing"

	gofastcore "github.com/go-fast-docs/go-fast-core"
)

// TestRectOfHugeLengths: a corner too large to have hundredths stays where
// it is, on its side of the other corner, and a corner that is no number
// gives no box. A hundred times a length of 1e26 does not fit an int64, and
// the corner rounded through one came out below the other (found by
// FuzzDrawing: a connector from 199999999999999999999999999cm).
func TestRectOfHugeLengths(t *testing.T) {
	if got := rect(1.006, -2.004, 3.14159, 4); got != (gofastcore.Rect{X0: 1.01, Y0: -2, X1: 3.14, Y1: 4}) {
		t.Errorf("%+v", got)
	}
	for _, huge := range []float64{1 << 52, 1e19, 5.669e27, math.MaxFloat64} {
		got := rect(28.35, -huge, huge, 56.69)
		if got.X0 != 28.35 || got.X1 != huge || got.Y0 != -huge || got.Y1 != 56.69 {
			t.Errorf("%g: %+v", huge, got)
		}
	}
	for _, v := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
		if got := rect(0, 0, v, 1); got != (gofastcore.Rect{}) {
			t.Errorf("%g: %+v", v, got)
		}
	}
}
