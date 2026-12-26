package service

import "testing"

func TestUpstreamHallCatalogItem_IsServiceable(t *testing.T) {
	tests := []struct {
		name string
		item UpstreamHallCatalogItem
		want bool
	}{
		{
			name: "actively probed available",
			item: UpstreamHallCatalogItem{Available: true, AvailabilityUnknown: false, VisibleInHall: true},
			want: true,
		},
		{
			name: "probe unknown but visible in hall stays serviceable",
			item: UpstreamHallCatalogItem{Available: false, AvailabilityUnknown: true, VisibleInHall: true},
			want: true,
		},
		{
			name: "probe unknown and hidden from hall is not serviceable",
			item: UpstreamHallCatalogItem{Available: false, AvailabilityUnknown: true, VisibleInHall: false},
			want: false,
		},
		{
			name: "probed unavailable even if visible in hall is not serviceable",
			item: UpstreamHallCatalogItem{Available: false, AvailabilityUnknown: false, VisibleInHall: true},
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.item.IsServiceable(); got != tc.want {
				t.Fatalf("IsServiceable() = %v, want %v", got, tc.want)
			}
		})
	}
}
