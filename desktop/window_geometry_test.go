package main

import "testing"

func TestStartupBounds(t *testing.T) {
	for _, test := range []struct {
		name string
		work [4]int
		want [4]int
	}{
		{"primary-taskbar", [4]int{0, 0, 1920, 1040}, [4]int{192, 130, 1536, 780}},
		{"left-monitor", [4]int{-1920, 0, 0, 1040}, [4]int{-1728, 130, 1536, 780}},
		{"above-monitor", [4]int{0, -1200, 1920, -40}, [4]int{192, -1055, 1536, 870}},
		{"small-work-area", [4]int{40, 0, 1064, 728}, [4]int{142, 91, 819, 546}},
	} {
		t.Run(test.name, func(t *testing.T) {
			x, y, width, height := startupBounds(test.work[0], test.work[1], test.work[2], test.work[3])
			if got := [4]int{x, y, width, height}; got != test.want {
				t.Fatalf("bounds %v, want %v", got, test.want)
			}
			if x < test.work[0] || y < test.work[1] || x+width > test.work[2] || y+height > test.work[3] {
				t.Fatal("window extends outside its monitor work area")
			}
		})
	}
}
