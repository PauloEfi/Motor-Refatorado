package main

func aabb(ax, ay, aw, ah, bx, by, bw, bh float32) bool {
	return ax < bx+bw && ax+aw > bx && ay < by+bh && ay+ah > by
}

func abs(a float32) float32 {
	if a < 0 {
		return -a
	}
	return a
}
