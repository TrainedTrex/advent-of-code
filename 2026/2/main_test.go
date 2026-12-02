package main

import "testing"

func TestTrvl(t *testing.T) {
	for program, want := range map[string]int{
		"obbvb":  16,
		"roygbv": 11,
		"vbgyor": 30,
		"vvvvvv": 35,
	} {
		if got := trvl("roygbv", program); got != want {
			t.Errorf("trvl(%q) = %d, want %d", program, got, want)
		}
	}
}

func TestRearrange(t *testing.T) {
	for _, tc := range []struct {
		program, want string // want "" = puzzle didn't show the rearranged string
		ttl           int
	}{
		{"rybryb", "rrbbyy", 32},
		{"vrvbvg", "rvvvbg", 33},
		{"groovyyoyo", "", 55},
		{"roygbvroygbvroygbv", "", 103},
	} {
		got := rearrange("roygbv", tc.program)
		if tc.want != "" && got != tc.want {
			t.Errorf("rearrange(%q) = %q, want %q", tc.program, got, tc.want)
		}
		if ttl := trvl("roygbv", got); ttl != tc.ttl {
			t.Errorf("trvl(rearrange(%q)) = %d, want %d", tc.program, ttl, tc.ttl)
		}
	}
}
