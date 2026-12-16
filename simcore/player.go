package main

func stepPlayer(e *Entities, pl *PlayerState, c *combat, mask, justPressed uint32, dt float32) {
	const pw, ph float32 = 28, 48
	p := PlayerIdx

	pl.Hurt -= dt
	pl.Chain -= dt
	pl.Buffer -= dt
	if pl.Chain <= 0 {
		pl.Combo = 0
	}
	if justPressed&InputAttack != 0 {
		pl.Buffer = .15
	}
	if e.Cooldown[p] > 0 {
		e.Cooldown[p] -= dt
	}
	if e.Timer[p] > 0 {
		e.Timer[p] -= dt
		if e.Timer[p] <= 0 {
			if e.State[p] == StateAscend {
				e.Y[p] = pl.AscendTarget
				e.VY[p] = 0
			}
			e.State[p] = StateIdle
		}
	}

	if e.State[p] == StateAscend {
		e.Y[p] += (pl.AscendTarget - e.Y[p]) * 0.28
		return
	}

	if e.Timer[p] <= 0 && pl.OnGround && (justPressed&InputAscend != 0) {
		if targetY, ok := findAscendTarget(e, e.X[p], e.Y[p], pw, ph); ok {
			c.move = 0
			pl.AscendTarget = targetY
			e.State[p] = StateAscend
			e.Timer[p] = 0.30
			e.VX[p], e.VY[p] = 0, 0
			return
		}
	}

	isAction := c.input(e, pl, mask, justPressed, dt)
	e.VY[p] += Gravity * dt
	if e.VY[p] > 900 {
		e.VY[p] = 900
	}

	oldX := e.X[p]
	e.X[p] += e.VX[p] * dt
	for i := EnemyStart; i < EnemyEnd; i++ {
		if c.move == dash || i == p || e.HP[i] <= 0 || abs(e.Y[p]-e.Y[i]) > 46 {
			continue
		}
		if oldX <= e.X[i]-32 && e.X[p] > e.X[i]-32 {
			e.X[p] = e.X[i] - 32
		}
		if oldX >= e.X[i]+32 && e.X[p] < e.X[i]+32 {
			e.X[p] = e.X[i] + 32
		}
	}
	if e.X[p] < 0 {
		e.X[p] = 0
	} else if e.X[p] > 6372 {
		e.X[p] = 6372
	}

	e.Y[p] += e.VY[p] * dt
	pl.OnGround = false
	for i := PlatStart; i < TotalEnts; i++ {
		if e.State[i] != StatePlatform {
			continue
		}
		px, py, platW, platH := e.X[i], e.Y[i], e.VX[i], e.VY[i]
		if aabb(e.X[p], e.Y[p], pw, ph, px, py, platW, platH) {
			if e.VY[p] > 0 && e.Y[p]+ph-e.VY[p]*dt <= py+.1 {
				e.Y[p] = py - ph
				e.VY[p] = 0
				pl.OnGround = true

			}
		}
	}

	if !isAction {
		if !pl.OnGround {
			if e.VY[p] < 0 {
				e.State[p] = StateJump
			} else {
				e.State[p] = StateFall
			}
		} else if e.VX[p] != 0 {
			e.State[p] = StateRun
		} else {
			e.State[p] = StateIdle
		}
	}
}

func findAscendTarget(e *Entities, px, py, pw, ph float32) (float32, bool) {
	cx := px + pw*0.5
	const maxReach float32 = 240
	var bestY float32 = -1
	found := false

	for i := PlatStart; i < TotalEnts; i++ {
		if e.State[i] != StatePlatform {
			continue
		}
		platX, platY, platW, platH := e.X[i], e.Y[i], e.VX[i], e.VY[i]
		if cx >= platX+8 && cx <= platX+platW-8 {
			dist := py - (platY + platH)
			if dist >= 0 && dist <= maxReach {
				targetY := platY - ph
				if !found || targetY > bestY {
					bestY = targetY
					found = true
				}
			}
		}
	}
	return bestY, found
}
