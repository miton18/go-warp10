package base

import (
	"math"
	"testing"
)

func Test_getVal_doubles(t *testing.T) {
	tests := []struct {
		in   any
		want string
	}{
		{float64(100), "100.0"},
		{float64(-3), "-3.0"},
		{float64(0), "0.0"},
		{99.5, "99.5"},
		{float32(0.1), "0.1"},
		{float32(2), "2.0"},
		{1e21, "1e+21"},
		{1.5e-7, "1.5e-07"},
		{math.NaN(), "NaN"},
		{math.Inf(1), "Infinity"},
		{math.Inf(-1), "-Infinity"},
		{int64(100), "100"},
	}

	for _, tt := range tests {
		if got := getVal(tt.in); got != tt.want {
			t.Errorf("getVal(%v) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
