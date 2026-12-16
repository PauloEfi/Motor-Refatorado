package main

import "math"

// Regras do mundo: coletáveis, aliados e condição de vitória.

func maxLife(xp int32) int32 { return 100 + xp/80*15 }

func maxHP(i int32) int32 {
	if i == 22 {
		return 300
	}
	return 70 + (i-14)*12
}

func home(i int32) float32 {
	if i == 23 {
		return 280
	}
	return 3070
}

func collectElixirs(e *Entities, prog *Progress) {
	for i := PlatStart; i < TotalEnts; i++ {
		if e.State[i] == StatePlatform && e.HP[i] == 1 && abs(e.X[PlayerIdx]+14-e.X[i]-e.VX[i]*.5) < 34 && abs(e.Y[PlayerIdx]+48-e.Y[i]) < 24 {
			e.HP[i] = 0
			prog.Potions++
		}
	}
}

func stepAllies(e *Entities, ses *Session, animClock, dt float32) {
	ses.Near = 0
	for i := int32(23); i <= 24; i++ {
		phase := float64(animClock)*.42 + float64(i-23)*2
		x := home(i) + float32(math.Sin(phase))*85
		if abs(e.X[i]-e.X[PlayerIdx]) < 100 && abs(e.Y[PlayerIdx]-532) < 55 {
			ses.Near = i - 22
			x = e.X[i]
		}
		v := max(-46, min(46, (x-e.X[i])*3))
		e.X[i] += v * dt
		e.State[i] = StateIdle
		if abs(v) > 8 {
			e.State[i] = StateRun
		}
		if v > 0 || (v == 0 && e.X[PlayerIdx] > x) {
			e.Flags[i] |= FlagFacingRight
		} else {
			e.Flags[i] &^= FlagFacingRight
		}
	}
}

func updateHurtFlash(e *Entities, hurt float32) {
	e.Flags[PlayerIdx] &^= FlagHitFlash
	if hurt > .7 {
		e.Flags[PlayerIdx] |= FlagHitFlash
	}
}

func checkVictory(e *Entities, ses *Session, xp int32) {
	if xp == 320 && e.X[PlayerIdx] > 6150 {
		ses.Won = true
	}
}
