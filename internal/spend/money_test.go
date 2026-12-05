package spend

import (
	"math"
	"testing"
)

func TestMicrosString(t *testing.T) {
	tests := []struct {
		name string
		in   Micros
		want string
	}{
		{name: "zero", in: 0, want: "0.000000"},
		{name: "smallest amount", in: 1, want: "0.000001"},
		{name: "whole units", in: 3 * MicrosPerUnit, want: "3.000000"},
		{name: "units and fraction", in: 12_500_000, want: "12.500000"},
		{name: "negative", in: -12_500_000, want: "-12.500000"},
		{name: "minimum int64", in: math.MinInt64, want: "-9223372036854.775808"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.in.String(); got != tt.want {
				t.Errorf("Micros(%d).String() = %q, want %q", int64(tt.in), got, tt.want)
			}
		})
	}
}
