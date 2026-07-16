package repository

import "testing"

func TestNormalizeSearchLimit(t *testing.T) {
	tests := []struct {
		name string
		in   int
		want int
	}{
		{name: "default", in: 0, want: 8},
		{name: "negative", in: -1, want: 8},
		{name: "keeps valid", in: 12, want: 12},
		{name: "caps max", in: 50, want: 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := normalizeSearchLimit(tt.in); got != tt.want {
				t.Fatalf("normalizeSearchLimit(%d)=%d want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestNormalizeSearchTypes(t *testing.T) {
	got := normalizeSearchTypes([]string{"asset", " device ", "asset", "", "alert"})
	want := []string{"asset", "device", "alert"}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	defaults := normalizeSearchTypes(nil)
	if len(defaults) != 4 || defaults[0] != SearchTypeAsset || defaults[3] != SearchTypeAlert {
		t.Fatalf("unexpected defaults: %v", defaults)
	}
}

func TestMatchedSearchField(t *testing.T) {
	got := matchedSearchField("沪A", []searchField{
		{name: "code", value: "VH-SH-A1002"},
		{name: "plate_no", value: "沪A1002"},
	})
	if got != "plate_no" {
		t.Fatalf("expected plate_no, got %q", got)
	}
	if got = matchedSearchField("missing", []searchField{{name: "name", value: "沪A1002"}}); got != "" {
		t.Fatalf("expected empty match, got %q", got)
	}
}
