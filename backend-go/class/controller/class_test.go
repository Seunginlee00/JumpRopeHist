package controller

import "testing"

func TestAlphabeticClassLabel(t *testing.T) {
	tests := []struct {
		index int
		want  string
	}{
		{index: 0, want: "A"},
		{index: 25, want: "Z"},
		{index: 26, want: "AA"},
		{index: 27, want: "AB"},
		{index: 51, want: "AZ"},
	}

	for _, test := range tests {
		if got := alphabeticClassLabel(test.index); got != test.want {
			t.Errorf("alphabeticClassLabel(%d) = %q, want %q", test.index, got, test.want)
		}
	}
}
