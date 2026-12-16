package main

// Serialização do estado para a ABI de 32 bytes. Somente leitura do mundo.

// Snapshot possui layout binário idêntico a C.EntitySnapshot e Rust EntitySnapshot (32 bytes).
type Snapshot struct {
	X     float32 // offset 0
	Y     float32 // offset 4
	Z     float32 // offset 8
	VX    float32 // offset 12 (para state >= 10: Width)
	VY    float32 // offset 16 (para state >= 10: Height)
	State uint32  // offset 20
	Flags uint32  // offset 24
	HP    int32   // offset 28
}

const hudIdx = 25

// writeSnapshot copia as entidades para o buffer do host e devolve a quantidade.
func writeSnapshot(w *WorldState, out []Snapshot) int32 {
	e := &w.Entities
	n := e.Count
	if int(n) > len(out) {
		n = int32(len(out))
	}
	for i := int32(0); i < n; i++ {
		frame := computeAnimFrame(e, w.fight.move, w.AnimClock, i)
		packedFlags := (e.Flags[i] &^ AnimFrameMask) | ((frame & 0x3) << AnimFrameShift)
		out[i] = Snapshot{
			X:     e.X[i],
			Y:     e.Y[i],
			Z:     e.Z[i],
			VX:    e.VX[i],
			VY:    e.VY[i],
			State: e.State[i],
			Flags: packedFlags | w.fight.bits(e, w.Hurt, i),
			HP:    e.HP[i],
		}
	}
	if n > hudIdx {
		out[hudIdx] = hudSnapshot(w)
	}
	return n
}

// hudSnapshot codifica a interface na entrada reservada.
func hudSnapshot(w *WorldState) Snapshot {
	mode := uint32(0)
	if w.Menu {
		mode = 1
	}
	if w.Talk != 0 {
		mode = uint32(w.Talk) + 1
	}
	if w.HP[PlayerIdx] <= 0 {
		mode = 4
	}
	if w.Won {
		mode = 5
	}
	s := Snapshot{float32(w.XP), float32(w.Potions), float32(w.Near), w.AnimClock, float32(w.Combo), mode, 0, maxLife(w.XP)}
	if w.Cine > 0 {
		s.State = 6
		s.VX = w.Cine
	}
	return s
}

func computeAnimFrame(e *Entities, move uint32, animClock float32, i int32) uint32 {
	st := e.State[i]
	if st >= 10 {
		return 0
	}
	if (e.Flags[i] & FlagIsEnemy) != 0 {
		switch st {
		case StateEnemyTelegraph:
			return 1
		case StateEnemyStrike:
			return 2
		case StateStunned:
			return 3
		default:
			return 0
		}
	}
	switch st {
	case StateAttack:
		p := 1.0 - (e.Timer[i] / moves[move].duration)
		f := int32(p * 4.0)
		if f < 0 {
			f = 0
		} else if f > 3 {
			f = 3
		}
		return uint32(f)
	case StateParry:
		p := 1.0 - (e.Timer[i] / ParryWindow)
		f := int32(p * 4.0)
		if f < 0 {
			f = 0
		} else if f > 3 {
			f = 3
		}
		return uint32(f)
	case StateAscend:
		return uint32(animClock*16.0) & 3
	case StateRun:
		return uint32(animClock*12.0) & 3
	case StateJump:
		if e.VY[i] < -340 {
			return 0
		}
		return 1
	case StateFall:
		if e.VY[i] < 260 {
			return 2
		}
		return 3
	default:
		return uint32(animClock*4.0) & 3
	}
}

// flags 10..12 movement, 13 invulnerable, 14..15 phase, 16..22 pressure.
func (c *combat) bits(e *Entities, hurt float32, i int32) uint32 {
	if i == PlayerIdx {
		v := c.move << 10
		if c.inv > 0 || hurt > 0 {
			v |= 1 << 13
		}
		if e.State[i] == StateAttack {
			a := moves[c.move]
			t := a.duration - e.Timer[i]
			phase := uint32(1)
			if t >= a.start {
				phase = 2
			}
			if t >= a.end {
				phase = 3
			}
			v |= phase << 14
		}
		return v
	}
	if e.Flags[i]&FlagIsEnemy != 0 {
		return uint32(c.pressure[i]) << 16
	}
	return 0
}
