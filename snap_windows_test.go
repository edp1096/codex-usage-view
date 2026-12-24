package main

import "testing"

func TestSnapBounds(t *testing.T) {
	work := bounds{-1920, -1050, 0, -40}
	for _, tc := range []struct {
		name string
		in   bounds
		want bounds
	}{
		{"top left", bounds{-1908, -1056, -1590, -490}, bounds{-1920, -1050, -1602, -484}},
		{"bottom right", bounds{-312, -618, 6, -52}, bounds{-318, -606, 0, -40}},
		{"horizontal only", bounds{-329, -800, -11, -234}, bounds{-318, -800, 0, -234}},
		{"vertical only", bounds{-1000, -599, -682, -33}, bounds{-1000, -606, -682, -40}},
		{"outside threshold", bounds{-1907, -1037, -1589, -471}, bounds{-1907, -1037, -1589, -471}},
		{"nearest edges", bounds{-1910, -1049, -2, -47}, bounds{-1908, -1050, 0, -48}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := snapBounds(tc.in, work, 12); got != tc.want {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}
