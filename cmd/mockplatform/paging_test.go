package main

import (
	"cmp"
	"net/url"
	"slices"
	"testing"
)

func TestNewPageRange(t *testing.T) {
	abc := []string{"a", "b", "c"}

	tests := []struct {
		name    string
		query   string
		ids     []string
		want    pageRange
		wantErr bool
	}{
		{name: "no parameters", query: "", ids: abc, want: pageRange{start: 0, end: 3}},
		{name: "first page", query: "limit=2", ids: abc, want: pageRange{start: 0, end: 2, next: "b"}},
		{name: "cursor in the middle", query: "limit=1&cursor=a", ids: abc, want: pageRange{start: 1, end: 2, next: "b"}},
		{name: "last page", query: "limit=2&cursor=b", ids: abc, want: pageRange{start: 2, end: 3}},
		{name: "cursor at the last item", query: "cursor=c", ids: abc, want: pageRange{start: 3, end: 3}},
		{name: "cursor between two items", query: "cursor=ab", ids: abc, want: pageRange{start: 1, end: 3}},
		{name: "cursor before the first item", query: "cursor=0", ids: abc, want: pageRange{start: 0, end: 3}},
		{name: "empty list", query: "", ids: nil, want: pageRange{}},
		{name: "limit at the maximum", query: "limit=100", ids: abc, want: pageRange{start: 0, end: 3}},
		{name: "limit above the maximum", query: "limit=101", ids: abc, wantErr: true},
		{name: "limit zero", query: "limit=0", ids: abc, wantErr: true},
		{name: "limit not a number", query: "limit=abc", ids: abc, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, err := url.ParseQuery(tt.query)
			if err != nil {
				t.Fatalf("parse query: %v", err)
			}

			got, err := newPageRange(query, len(tt.ids), func(i int) string { return tt.ids[i] })

			if (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, want error: %t", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("page = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// The cursor logic needs every list to be sorted by ID, so a page can start
// right after the cursor.
func TestMockDataIsSortedByID(t *testing.T) {
	if !slices.IsSortedFunc(campaigns, func(a, b campaign) int { return cmp.Compare(a.ID, b.ID) }) {
		t.Error("campaigns are not sorted by ID")
	}
	if !slices.IsSortedFunc(adGroups, func(a, b adGroup) int { return cmp.Compare(a.ID, b.ID) }) {
		t.Error("ad groups are not sorted by ID")
	}
	if !slices.IsSortedFunc(ads, func(a, b ad) int { return cmp.Compare(a.ID, b.ID) }) {
		t.Error("ads are not sorted by ID")
	}
}
