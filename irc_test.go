package main

import "testing"

func TestIsCommand(t *testing.T) {
	cases := []struct {
		msg  string
		want bool
	}{
		{"", false},
		{"?", false},
		{"!", false},
		{"?help", true},
		{"!deploy now", true},
		{"hello", false},
		{" ?help", false},
	}
	for _, c := range cases {
		if got := isCommand(c.msg); got != c.want {
			t.Errorf("isCommand(%q) = %v, want %v", c.msg, got, c.want)
		}
	}
}
