package browser

import "context"

var browserWindowPlacement func(context.Context, *cdpClient) error

func browserBounds(left, top, right, bottom int) (x, y, width, height int) {
	width = (right - left) * 85 / 100
	height = (bottom - top) * 85 / 100
	x = left + (right-left-width)/2
	y = top + (bottom-top-height)/2
	return
}
