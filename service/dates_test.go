package service

import "testing"

func TestNormalizeDueDate(t *testing.T) {
	tests := []struct {
		input   string
		want    string
		wantErr bool
	}{
		{input: "", want: ""},
		{input: "2026-12-31", want: "2026-12-31T00:00:00Z"},
		{input: "2026-12-31T00:00:00Z", want: "2026-12-31T00:00:00Z"},
		{input: "not-a-date", wantErr: true},
	}

	for _, test := range tests {
		got, err := normalizeDueDate(test.input)
		if test.wantErr {
			if err == nil {
				t.Fatalf("normalizeDueDate(%q) should fail", test.input)
			}
			continue
		}
		if err != nil {
			t.Fatalf("normalizeDueDate(%q): %v", test.input, err)
		}
		if got != test.want {
			t.Fatalf("normalizeDueDate(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}
