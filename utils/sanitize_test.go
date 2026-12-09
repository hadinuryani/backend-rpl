package utils

import "testing"

func TestTrimStrings(t *testing.T) {
	a := "  hello  "
	b := "\t  \n"
	c := "world"
	TrimStrings(&a, &b, &c, nil)

	if a != "hello" {
		t.Fatalf("expected 'hello', got %q", a)
	}
	if b != "" {
		t.Fatalf("expected empty string, got %q", b)
	}
	if c != "world" {
		t.Fatalf("expected 'world', got %q", c)
	}
}

func TestParseStrictTimeHHMM(t *testing.T) {
	cases := []struct {
		input string
		want  string
		ok    bool
	}{
		{"08:00", "08:00", true},
		{" 8:05 ", "08:05", true},
		{"23:59", "23:59", true},
		{"24:00", "", false},
		{"08:00abc", "", false},
		{"08:5", "", false},
		{"", "", false},
	}

	for _, tc := range cases {
		got, ok := ParseStrictTimeHHMM(tc.input)
		if ok != tc.ok || got != tc.want {
			t.Errorf("ParseStrictTimeHHMM(%q) = (%q, %v), want (%q, %v)", tc.input, got, ok, tc.want, tc.ok)
		}
	}
}
