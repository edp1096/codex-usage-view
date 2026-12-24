package main

import "unsafe"

func snapMoving(l uintptr) uintptr {
	if l == 0 || api("GetKeyState", 0x10)&0x8000 != 0 { // VK_SHIFT
		return 0
	}
	var r bounds
	if api("CopyRect", uintptr(unsafe.Pointer(&r)), l) == 0 {
		return 0
	}
	work := monitorWork(&r)
	r = snapBounds(r, work, int32(px(12)))
	return api("CopyRect", l, uintptr(unsafe.Pointer(&r)))
}

// Translate each axis independently. Work-area coordinates can be negative
// for monitors to the left of or above the primary display.
func snapBounds(r, work bounds, threshold int32) bounds {
	if work.l >= work.r || work.t >= work.b || r.l >= r.r || r.t >= r.b {
		return r
	}
	shift := func(start, end, lo, hi int32) int32 {
		abs := func(x int64) int64 {
			return max(x, -x)
		}
		delta := int64(lo) - int64(start)
		if other := int64(hi) - int64(end); abs(other) < abs(delta) {
			delta = other
		}
		if abs(delta) > int64(threshold) {
			return 0
		}
		return int32(delta)
	}
	dx := shift(r.l, r.r, work.l, work.r)
	dy := shift(r.t, r.b, work.t, work.b)
	return bounds{r.l + dx, r.t + dy, r.r + dx, r.b + dy}
}
