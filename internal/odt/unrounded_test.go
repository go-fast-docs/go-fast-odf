// Copyright 2025-2026 Andrew O'Shei
// SPDX-License-Identifier: Apache-2.0

package odt

import (
	"strconv"
	"testing"

	"github.com/go-fast-docs/go-fast-core/numfmt"
)

// Where showsAll says that a text has every digit, numfmt.Unround leaves
// the text as it is.
func TestShowsAll(t *testing.T) {
	for _, c := range []struct {
		text, value string
		want        bool
	}{
		{"5", "5", true}, {"5.00", "5", true}, {"1,234.50", "1234.5", true}, {"50%", "0.5", true}, {"0,5", "0.5", true},
		{"-0.05 €", "-0.05", true}, {"(1 200)", "-1200", true}, {"0", "0", true}, {"0.00", "0", true}, {"100", "100", true},
		{"841", "840.582", false}, {"12.35", "12.349999", false}, {"29.54%", "0.29536178", false}, {"0", "0.4", false},
		{"25,586", "25586404.8", false}, {"1", "10", false}, {"10", "101", false}, {"5", "0", false}, {"5 of 7", "5", false}, {"", "5", false},
		{"0.00001", "1E-5", false}, {"seven", "7", false},
	} {
		if got := showsAll(c.text, c.value); got != c.want {
			t.Errorf("%q of %s: %v", c.text, c.value, got)
		}
	}
	texts := []string{"%", "€ ", ""}
	n := 0
	for i := range 4000 {
		v := float64(i*i%9973) / float64([]int{1, 2, 8, 10, 100, 1000}[i%6])
		value := strconv.FormatFloat(v, 'f', -1, 64)
		for places := range 4 {
			text := texts[i%3] + strconv.FormatFloat(v, 'f', places, 64)
			if !showsAll(text, value) {
				continue
			}
			n++
			for _, comma := range []bool{false, true} {
				if got, _ := numfmt.Unround(nil, text, v, comma); string(got) != text {
					t.Fatalf("%q of %s: %q", text, value, got)
				}
			}
		}
	}
	if n < 1000 {
		t.Errorf("only %d texts tried", n)
	}
}
