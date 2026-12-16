package main

// buildLevel posiciona cenário, plataformas, inimigos, aliados e jogador.
func buildLevel(e *Entities) {
	e.Count = TotalEnts
	for i := int32(0); i < 10; i++ {
		e.X[i], e.Y[i], e.Z[i] = float32(i)*445+50, 175+float32(i%3)*54, 145
		e.VX[i], e.VY[i] = 240, 300
		e.State[i], e.Flags[i] = 12, FlagActive
	}
	plats := [][4]float32{{0, 580, 6400, 170}, {240, 410, 305, 35}, {565, 290, 240, 30}, {1050, 440, 280, 34},
		{1390, 335, 245, 36}, {1680, 225, 310, 35}, {1990, 430, 220, 36}, {2440, 425, 360, 42}, {2820, 300, 260, 35}, {3220, 425, 335, 37}, {3660, 330, 255, 35}, {4020, 430, 300, 35}, {4480, 420, 320, 38}, {4840, 300, 250, 35}, {5160, 200, 220, 36}, {5430, 430, 235, 38}, {5860, 355, 330, 35}}
	for j, r := range plats {
		i := int32(j) + PlatStart
		if i >= PlatEnd {
			i += 12
		}
		e.X[i], e.Y[i], e.VX[i], e.VY[i] = r[0], r[1], r[2], r[3]
		e.State[i], e.Flags[i] = StatePlatform, FlagActive
		if i == 12 || i == 27 || i == 30 || i == 32 || i == 36 || i == 38 {
			e.HP[i] = 1
		}
	}
	for j, px := range []float32{740, 1280, 2040, 2660, 3450, 4090, 5090, 5930} {
		i := int32(j) + 14
		if i >= 16 {
			i++
		}
		e.X[i], e.Y[i] = px, 526
		e.HP[i], e.Flags[i] = maxHP(i), FlagActive|FlagIsEnemy
	}
	for i := int32(23); i <= 24; i++ {
		e.Y[i] = 532
		e.Flags[i] = FlagActive | 16
		e.X[i] = home(i)
	}
	// 16: Jogador (Z = 0)
	e.X[PlayerIdx], e.Y[PlayerIdx], e.Z[PlayerIdx] = 140, 532, 0
	e.HP[PlayerIdx] = 100
	e.Flags[PlayerIdx] = FlagActive | FlagFacingRight
}
