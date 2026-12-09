package schema

import "testing"

func TestParseTable(t *testing.T) {
	for _, tc := range []struct {
		in string
		ok bool
	}{
		{"core.units", true}, {"public.users", true}, {"units", false}, {"core.units;DROP", false}, {"core..users", false}, {"core.\"users\"", false},
	} {
		_, _, err := ParseTable(tc.in)
		if (err == nil) != tc.ok {
			t.Errorf("ParseTable(%q) err=%v", tc.in, err)
		}
	}
}
