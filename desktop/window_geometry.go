package main

// startupBounds uses native work-area coordinates, including negative monitor
// origins. The outer window, title bar included, occupies 80% by 75%.
func startupBounds(left, top, right, bottom int) (x, y, width, height int) {
	width = (right - left) * 4 / 5
	height = (bottom - top) * 3 / 4
	x = left + (right-left-width)/2
	y = top + (bottom-top-height)/2
	return
}
