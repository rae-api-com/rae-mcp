package main

import (
	"net/url"
	"testing"
)

func TestRandomOptions(t *testing.T) {
	t.Parallel()

	type testCase struct {
		name      string
		minLength int
		maxLength int
		want      string
	}

	cases := []testCase{
		{name: "no bounds", want: ""},
		{name: "both bounds", minLength: 4, maxLength: 6, want: "max_length=6&min_length=4"},
		{name: "only the lower bound", minLength: 4, want: "min_length=4"},
		{name: "only the upper bound", maxLength: 6, want: "max_length=6"},
		{name: "a bound below one is not sent", minLength: -1, maxLength: 0, want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			values := url.Values{}

			for _, opt := range randomOptions(tc.minLength, tc.maxLength) {
				opt(values)
			}

			if got := values.Encode(); got != tc.want {
				t.Errorf("query = %q, want %q", got, tc.want)
			}
		})
	}
}
