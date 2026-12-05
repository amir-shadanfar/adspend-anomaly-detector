package spend

import "testing"

func TestAd_Active(t *testing.T) {
	test := []struct {
		name string
		ad   Ad
		want bool
	}{
		{name: "active", ad: Ad{Status: StatusActive}, want: true},
		{name: "paused", ad: Ad{Status: StatusPaused}, want: false},
		{name: "unset", ad: Ad{}, want: false},
	}
	for _, tt := range test {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.ad.Active(); got != tt.want {
				t.Errorf("Ad.Active() = %v, want %v", got, tt.want)
			}
		})
	}
}
