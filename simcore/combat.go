package main

const (
	slash uint32 = iota + 1
	rising
	finisher
	aerial
	counter
	dash
)

type strike struct {
	duration, start, end, reach, height, push, lift, stop, pressure float32
	damage                                                          int32
}

var moves = [...]strike{
	slash:    {.22, .04, .12, 74, 48, 60, 0, .033, 28, 22},
	rising:   {.30, .075, .18, 79, 82, 90, 260, .05, 34, 26},
	finisher: {.46, .15, .29, 103, 88, 510, 185, .10, 45, 44},
	aerial:   {.32, .05, .21, 81, 102, 220, 0, .06, 38, 31},
	counter:  {.31, .025, .17, 125, 88, 320, 160, .075, 100, 50},
}

type combat struct {
	move, tap, queued                                             uint32
	tapTime, dashCD, evade, guard, jump, coyote, inv, dir, recoil float32
	airUsed                                                       bool
	swing                                                         int32
	lastHit                                                       [MaxEntities]int32
	pressure                                                      [MaxEntities]float32
}

func (c *combat) begin(e *Entities, pl *PlayerState, id uint32) {
	c.swing++
	c.move = id
	pl.Buffer = 0
	e.State[16] = StateAttack
	e.Timer[16] = moves[id].duration
}
func (c *combat) input(e *Entities, pl *PlayerState, mask, press uint32, dt float32) bool {
	const p = PlayerIdx
	c.tapTime -= dt
	c.dashCD -= dt
	c.evade -= dt
	c.guard -= dt
	c.jump -= dt
	c.inv -= dt
	c.coyote -= dt
	if pl.OnGround {
		c.coyote = .1
		c.airUsed = false
	}
	if press&InputJump != 0 {
		c.jump = .13
	}
	if press&InputParry != 0 {
		c.guard = .15
	}
	if key := press & (InputLeft | InputRight); key == InputLeft || key == InputRight {
		if key == c.tap && c.tapTime > 0 {
			c.evade = .16
			c.dir = 1
			if key == InputLeft {
				c.dir = -1
			}
			c.tapTime = 0
		} else {
			c.tap = key
			c.tapTime = .22
		}
	}
	if e.Timer[p] <= 0 {
		c.move = 0
	}
	attacking := e.State[p] == StateAttack
	free := !attacking && e.State[p] != StateParry && c.move != dash
	cancel := free || attacking && e.Timer[p] <= moves[c.move].duration-moves[c.move].end
	e.VX[p] = 0
	if free && c.jump > 0 && c.coyote > 0 {
		e.VY[p] = -690
		pl.OnGround = false
		c.jump = 0
		c.coyote = 0
	}
	if cancel && c.evade > 0 && c.dashCD <= 0 {
		c.evade = 0
		c.move = dash
		c.inv = .15
		c.dashCD = .46
		e.State[p] = StateRun
		e.Timer[p] = .19
		if c.dir > 0 {
			e.Flags[p] |= 1
		} else {
			e.Flags[p] &^= 1
		}
	} else if cancel && c.guard > 0 && e.Cooldown[p] <= 0 {
		c.guard = 0
		c.move = 0
		e.State[p] = StateParry
		e.Timer[p] = ParryWindow
		e.Cooldown[p] = .45
	} else if free {
		if mask&InputLeft != 0 {
			e.VX[p] = -260
			e.Flags[p] &^= 1
		}
		if mask&InputRight != 0 {
			e.VX[p] = 260
			e.Flags[p] |= 1
		}
		if pl.Buffer > 0 || mask&InputAttack != 0 {
			if pl.OnGround {
				pl.Combo = pl.Combo%3 + 1
				pl.Chain = .75
				c.begin(e, pl, uint32(pl.Combo))
			} else if !c.airUsed {
				c.airUsed = true
				c.begin(e, pl, aerial)
			}
		}
	}
	if c.move == dash {
		e.VX[p] = c.dir * 710
	} else if e.State[p] == StateAttack {
		e.VX[p] = 0
		if mask&(InputLeft|InputRight) != 0 {
			e.VX[p] = 175
			if e.Flags[p]&1 == 0 {
				e.VX[p] *= -1
			}
		}
	}
	e.VX[p] += c.recoil
	c.recoil *= max(0, 1-10*dt)
	return e.State[p] == StateAttack || e.State[p] == StateParry || c.move == dash
}

func (c *combat) hit(e *Entities, clock *Clock, xp, i int32, dx, dy float32) bool {
	if e.State[16] != StateAttack || c.lastHit[i] == c.swing {
		return false
	}
	a := moves[c.move]
	t := a.duration - e.Timer[16]
	if t < a.start || t >= a.end || abs(dx) > a.reach || dy > a.height {
		return false
	}
	if c.move != finisher && ((e.Flags[16]&1 != 0 && dx > 10) || (e.Flags[16]&1 == 0 && dx < -10)) {
		return false
	}
	c.lastHit[i] = c.swing
	dmg := a.damage + xp/80*5
	if e.State[i] == StateStunned {
		dmg += dmg / 2
	} else {
		c.pressure[i] = min(100, c.pressure[i]+a.pressure)
		if c.pressure[i] >= 100 {
			e.State[i] = StateStunned
			e.Timer[i] = 1.8
		}
	}
	e.HP[i] -= dmg
	e.Cooldown[i] = .32
	e.Flags[i] |= FlagHitFlash
	e.VX[i] = a.push
	if dx > 0 {
		e.VX[i] *= -1
	}
	e.VY[i] = -a.lift
	clock.HitstopRem = max(clock.HitstopRem, a.stop)
	return true
}
