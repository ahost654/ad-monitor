package money

import "testing"

func TestFormatAndParse(t *testing.T) {
	cases := []struct {
		micro int64
		text  string
	}{
		{2_000_000, "2.00"},
		{1_500_000, "1.50"},
		{1_250_000, "1.25"},
		{123, "0.000123"},
		{10_000_000, "10.00"},
	}
	for _, tc := range cases {
		if got := Format(tc.micro); got != tc.text {
			t.Fatalf("format %d = %s, want %s", tc.micro, got, tc.text)
		}
		parsed, err := Parse(tc.text)
		if err != nil {
			t.Fatal(err)
		}
		if parsed != tc.micro {
			t.Fatalf("parse %s = %d, want %d", tc.text, parsed, tc.micro)
		}
	}
}

func TestParseRejectsFloatNoise(t *testing.T) {
	if _, err := Parse("1.1234567"); err == nil {
		t.Fatal("expected rejection of extra precision")
	}
	if _, err := Parse("1e2"); err == nil {
		t.Fatal("expected rejection of exponent notation")
	}
}
