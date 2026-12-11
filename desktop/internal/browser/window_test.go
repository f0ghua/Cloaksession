package browser

import "testing"

func TestBrowserBounds(t *testing.T) {
	for _, test := range []struct {
		work, want [4]int
	}{
		{[4]int{0, 0, 1366, 728}, [4]int{102, 55, 1161, 618}},
		{[4]int{-1920, 40, 0, 1080}, [4]int{-1776, 118, 1632, 884}},
		{[4]int{0, -1080, 1920, -40}, [4]int{144, -1002, 1632, 884}},
	} {
		x, y, width, height := browserBounds(test.work[0], test.work[1], test.work[2], test.work[3])
		if got := [4]int{x, y, width, height}; got != test.want {
			t.Fatalf("work %v: got %v, want %v", test.work, got, test.want)
		}
	}
}
