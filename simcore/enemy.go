package main

import "math"

func stepEnemies(e *Entities, pl *PlayerState, c *combat, prog *Progress, clock *Clock, dt float32) {
	p := PlayerIdx

	for i := EnemyStart; i < EnemyEnd; i++ {
		if i == PlayerIdx {
			continue
		}
		if e.HP[i] <= 0 {
			e.Flags[i] &^= FlagActive
			continue
		}
		if e.Cooldown[i] > 0 {
			e.Cooldown[i] -= dt
			if e.Cooldown[i] > .24 {
				e.Flags[i] |= FlagHitFlash
			} else {
				e.Flags[i] &^= FlagHitFlash
			}
		} else {
			e.Flags[i] &^= FlagHitFlash
		}

		e.X[i] = max(0, min(6366, e.X[i]+e.VX[i]*dt))
		e.VX[i] *= max(0, 1-8*dt)
		e.VY[i] += Gravity * dt
		e.Y[i] += e.VY[i] * dt
		if e.Y[i] >= 526 {
			e.Y[i] = 526
			e.VY[i] = 0
		}
		if e.State[i] != StateStunned && e.Cooldown[i] <= 0 {
			c.pressure[i] = max(0, c.pressure[i]-dt*8)
		}
		dx := e.X[p] - e.X[i]
		dy := abs(e.Y[p] - e.Y[i])
		if c.hit(e, clock, prog.XP, i, dx, dy) {
			if e.HP[i] <= 0 {
				defeatEnemy(e, prog, clock, i)
				continue
			}
		}
		switch e.State[i] {
		case StateStunned:
			e.Timer[i] -= dt
			if e.Timer[i] <= 0 {
				e.State[i] = StateIdle
				c.pressure[i] = 0
			}
		case StateIdle:
			if dx > 0 {
				e.Flags[i] |= 1
			} else {
				e.Flags[i] &^= 1
			}
			if abs(dx) < 345 && abs(dx) > 50 && dy < 65 {
				e.X[i] += float32(math.Copysign(float64(72+i*2), float64(dx))) * dt
			}
			if abs(dx) < 60 && dy < 48 {
				e.State[i] = StateEnemyTelegraph
				e.Timer[i] = .52 - float32(i-14)*.022
			}
		case StateEnemyTelegraph:
			e.Timer[i] -= dt
			if e.Timer[i] <= 0 {
				e.State[i] = StateEnemyStrike
				e.Timer[i] = 0.20
				if i == 22 {
					e.Timer[i] = .33
				}
			}
		case StateEnemyStrike:
			e.Timer[i] -= dt
			if (abs(dx) < 70 || (i == 22 && abs(dx) < 108)) && dy < 48 {
				if e.State[p] == StateParry {
					e.State[i] = StateStunned
					e.Timer[i] = 1.80
					c.pressure[i] = 100
					c.inv = .23
					if dx < 0 {
						e.Flags[p] |= 1
					} else {
						e.Flags[p] &^= 1
					}
					c.begin(e, pl, counter)
					clock.HitstopRem = .133
					continue
				}
				if pl.Hurt <= 0 && c.inv <= 0 {
					c.recoil = -240
					if dx > 0 {
						c.recoil = 240
					}
					e.HP[p] = max(0, e.HP[p]-12-(i-14)*2)
					pl.Hurt = .85
					clock.HitstopRem = HitstopDur
				}
			}
			if e.Timer[i] <= 0 {
				e.State[i] = StateIdle
			}
		}

	}
}

// defeatEnemy aplica a morte e a recompensa.
func defeatEnemy(e *Entities, prog *Progress, clock *Clock, i int32) {
	e.HP[i] = 0
	e.Flags[i] &^= FlagActive
	prog.XP += 40
	if prog.XP%80 == 0 {
		prog.Potions++
		e.HP[PlayerIdx] = min(maxLife(prog.XP), e.HP[PlayerIdx]+25)
	}
	clock.HitstopRem = .10
}
