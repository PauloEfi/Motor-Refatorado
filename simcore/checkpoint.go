package main

// Checkpoints: a bandeira salva a sessão e concede a recompensa uma única vez.

const (
	checkpointW    float32 = 12
	checkpointH    float32 = 200
	groundY        float32 = 580
	respawnGrace   float32 = 1.2 // segundos de invulnerabilidade ao renascer
	checkpointGift         = 1   // elixires concedidos na primeira ativação
)

// checkpointXs é dado de nível; fica entre os pontos de partida dos inimigos.
var checkpointXs = []float32{1000, 2350, 3800}

// Checkpoints registra as bandeiras já ativadas (um bit por bandeira).
type Checkpoints struct {
	Reached uint32
}

// buildCheckpoints acrescenta uma entidade marcadora por bandeira, após as
// entidades originais, sem deslocar nenhum índice existente.
// Convenção dos marcadores: VX/VY = largura/altura; HP = 1 quando ativada.
func buildCheckpoints(e *Entities) {
	for j, x := range checkpointXs {
		i := TotalEnts + int32(j)
		e.X[i], e.Y[i] = x, groundY-checkpointH
		e.VX[i], e.VY[i] = checkpointW, checkpointH
		e.State[i], e.Flags[i] = StateCheckpoint, FlagActive
	}
	e.Count = TotalEnts + int32(len(checkpointXs))
}

// activateCheckpoints ativa as bandeiras tocadas pelo jogador vivo e informa se
// alguma foi ativada agora. Tocar de novo não produz efeito (idempotente).
func activateCheckpoints(e *Entities, cp *Checkpoints, prog *Progress) bool {
	const p = PlayerIdx
	if e.HP[p] <= 0 {
		return false
	}
	activated := false
	for i := TotalEnts; i < e.Count; i++ {
		bit := uint32(1) << (i - TotalEnts)
		if cp.Reached&bit != 0 || !aabb(e.X[p], e.Y[p], 28, 48, e.X[i], e.Y[i], e.VX[i], e.VY[i]) {
			continue
		}
		cp.Reached |= bit
		e.HP[i] = 1
		e.HP[p] = maxLife(prog.XP)
		prog.Potions += checkpointGift
		activated = true
	}
	return activated
}

// prepareRespawn limpa o que é transitório num estado restaurado. Mundo,
// inimigos e progressão voltam exatamente como estavam na ativação.
func prepareRespawn(e *Entities, pl *PlayerState, ses *Session, clock *Clock, c *combat, xp int32) {
	const p = PlayerIdx
	e.HP[p] = maxLife(xp)
	e.VX[p], e.VY[p] = 0, 0
	e.State[p], e.Timer[p], e.Cooldown[p] = StateIdle, 0, 0
	*pl = PlayerState{OnGround: pl.OnGround, Hurt: respawnGrace}
	ses.Talk, ses.Cine, ses.Menu = 0, 0, false
	clock.HitstopRem = 0
	*c = combat{pressure: c.pressure}
}
