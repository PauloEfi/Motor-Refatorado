package main

import "runtime/debug"

// world é a única instância global, exigida pela ABI C (SimInit/SimStep).
// Só este arquivo a referencia; os sistemas recebem o estado por parâmetro.
var world WorldState

// saved é a cópia do mundo feita na última ativação de checkpoint.
// Reached == 0 significa que não há cópia.
var saved WorldState

func InitCore() {
	debug.SetGCPercent(-1)
	debug.SetMemoryLimit(256 << 20) // 256 MiB

	saved = WorldState{}
	world = WorldState{}
	world.OnGround = true
	world.Potions = 3
	buildLevel(&world.Entities)
}

// StepInternal só coordena a ordem dos sistemas.
func StepInternal(inputMask uint32, dt float32, out []Snapshot) int32 {
	w := &world
	justPressed := inputMask &^ w.PrevInput
	w.PrevInput = inputMask

	if justPressed&InputRestart != 0 && (w.HP[PlayerIdx] <= 0 || w.Won) {
		restart(w)
		w.PrevInput = inputMask
	}
	justPressed = applyCommands(&w.Entities, &w.Session, &w.Progress, justPressed, dt)

	switch {
	case w.Cine > 0 || w.Menu || w.Talk != 0 || w.HP[PlayerIdx] <= 0 || w.Won:
		// simulação pausada
	case w.HitstopRem > 0:
		w.fight.queued |= justPressed
		w.HitstopRem = max(0, w.HitstopRem-dt)
	default:
		simulate(w, inputMask, justPressed, dt)
	}
	return writeSnapshot(w, out)
}

// restart volta ao último checkpoint após a morte; sem checkpoint, ou depois
// da vitória, começa uma sessão nova.
func restart(w *WorldState) {
	if w.Won || saved.Reached == 0 {
		InitCore()
		return
	}
	*w = saved
	prepareRespawn(&w.Entities, &w.PlayerState, &w.Session, &w.Clock, &w.fight, w.XP)
}

// simulate executa um tick de jogabilidade. A ordem faz parte do contrato.
func simulate(w *WorldState, inputMask, justPressed uint32, dt float32) {
	e := &w.Entities
	w.AnimClock += dt
	stepPlayer(e, &w.PlayerState, &w.fight, inputMask, justPressed|w.fight.queued, dt)
	w.fight.queued = 0
	stepEnemies(e, &w.PlayerState, &w.fight, &w.Progress, &w.Clock, dt)
	collectElixirs(e, &w.Progress)
	stepAllies(e, &w.Session, w.AnimClock, dt)
	updateHurtFlash(e, w.Hurt)
	checkVictory(e, &w.Session, w.XP)
	if activateCheckpoints(e, &w.Checkpoints, &w.Progress) {
		saved = *w
	}
}

// life devolve a vida máxima da sessão atual.
func life() int32 { return maxLife(world.XP) }
