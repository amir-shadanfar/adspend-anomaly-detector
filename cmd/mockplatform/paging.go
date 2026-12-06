package main

import (
	"errors"
	"net/url"
	"sort"
	"strconv"
)

const (
	defaultLimit = 50
	maxLimit     = 100
)

// pageRange is the part of a list that one request returns.
type pageRange struct {
	start int    // position of the first item
	end   int    // position after the last item
	next  string // cursor for the following page, empty on the last page
}

// newPageRange works out the page requested by the query parameters limit, the
// page size, and cursor, the ID of the last item of the previous page. The list
// has n items, sorted by ID, and idAt returns the ID of the item at position i.
//
// The page starts at the first item whose ID is greater than the cursor. A
// binary search finds it, so the cost does not grow with the size of the list.
// The cursor does not have to exist: a removed item still works as a starting
// point. It returns an error if the limit is not a number from 1 to maxLimit.
func newPageRange(query url.Values, n int, idAt func(i int) string) (pageRange, error) {
	limit, ok := parseLimit(query.Get("limit"))
	if !ok {
		return pageRange{}, errors.New("invalid limit")
	}

	start := 0
	if cursor := query.Get("cursor"); cursor != "" {
		start = sort.Search(n, func(i int) bool { return idAt(i) > cursor })
	}

	page := pageRange{start: start, end: min(start+limit, n)}
	if page.end < n {
		page.next = idAt(page.end - 1)
	}
	return page, nil
}

// parseLimit returns the page size requested by text, which may be empty.
// The second result is false if text is not a number from 1 to maxLimit.
func parseLimit(text string) (int, bool) {
	if text == "" {
		return defaultLimit, true
	}
	limit, err := strconv.Atoi(text)
	if err != nil || limit < 1 || limit > maxLimit {
		return 0, false
	}
	return limit, true
}
