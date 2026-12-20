package models

import "testing"

func TestLikeContainsEscapesWildcards(t *testing.T) {
	cases := []struct {
		term string
		want string
	}{
		{term: "report", want: "%report%"},
		{term: "50% off", want: `%50\% off%`},
		{term: "file_name", want: `%file\_name%`},
		{term: `back\slash`, want: `%back\\slash%`},
		{term: `%_\`, want: `%\%\_\\%`},
	}

	for _, tc := range cases {
		if got := LikeContains(tc.term); got != tc.want {
			t.Errorf("LikeContains(%q) = %q, want %q", tc.term, got, tc.want)
		}
	}
}
