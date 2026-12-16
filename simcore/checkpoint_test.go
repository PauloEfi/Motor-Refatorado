package main

import "testing"

func step(mask uint32) []Snapshot {
	var buf [MaxEntities]Snapshot
	n := StepInternal(mask, 1./60, buf[:])
	return append([]Snapshot(nil), buf[:n]...)
}

func touchFlag(j int) {
	world.X[PlayerIdx], world.Y[PlayerIdx] = checkpointXs[j], 532
	step(0)
}

func die() {
	world.HP[PlayerIdx] = 0
	step(0)
}

func TestCheckpointRewardsOnce(t *testing.T) {
	InitCore()
	world.HP[PlayerIdx] = 40
	touchFlag(0)
	if world.HP[PlayerIdx] != 100 || world.Potions != 4 || world.HP[TotalEnts] != 1 {
		t.Fatalf("ativação: hp %d, elixires %d", world.HP[PlayerIdx], world.Potions)
	}
	world.HP[PlayerIdx] = 40
	for i := 0; i < 30; i++ {
		touchFlag(0)
	}
	world.X[PlayerIdx] = 100
	step(0)
	touchFlag(0)
	if world.HP[PlayerIdx] != 40 || world.Potions != 4 {
		t.Fatalf("recompensa repetida: hp %d, elixires %d", world.HP[PlayerIdx], world.Potions)
	}
}

func TestRespawnRestoresSavedProgress(t *testing.T) {
	InitCore()
	defeatEnemy(&world.Entities, &world.Progress, &world.Clock, 14)
	world.HitstopRem = 0
	touchFlag(0)
	// progresso posterior à bandeira deve ser desfeito, sem XP duplicado
	defeatEnemy(&world.Entities, &world.Progress, &world.Clock, 17)
	die()
	step(InputRestart)
	if world.XP != 40 || world.HP[14] != 0 || world.HP[17] <= 0 || world.Potions != 4 {
		t.Fatalf("xp %d, hp14 %d, hp17 %d, elixires %d", world.XP, world.HP[14], world.HP[17], world.Potions)
	}
	if world.HP[PlayerIdx] != life() || world.Hurt <= 0 || abs(world.X[PlayerIdx]-1000) > 20 {
		t.Fatalf("renascimento: hp %d, x %.1f", world.HP[PlayerIdx], world.X[PlayerIdx])
	}
}

func TestRespawnIsIdempotent(t *testing.T) {
	InitCore()
	touchFlag(0)
	var first []Snapshot
	for round := 0; round < 3; round++ {
		die()
		got := step(InputRestart)
		if round == 0 {
			first = got
			continue
		}
		for i := range got {
			if got[i] != first[i] {
				t.Fatalf("rodada %d, entidade %d: %+v != %+v", round, i, got[i], first[i])
			}
		}
	}
	// vivo, o comando não faz nada
	world.X[PlayerIdx] = 500
	step(0)
	step(InputRestart)
	if world.X[PlayerIdx] != 500 || world.Potions != 4 {
		t.Fatal("reiniciar vivo alterou o estado")
	}
}

func TestLatestCheckpointWins(t *testing.T) {
	InitCore()
	touchFlag(0)
	touchFlag(1)
	die()
	step(InputRestart)
	if abs(world.X[PlayerIdx]-2350) > 20 || world.Potions != 5 {
		t.Fatalf("x %.1f, elixires %d", world.X[PlayerIdx], world.Potions)
	}
}

func TestNoCheckpointOrNewSessionStartsOver(t *testing.T) {
	InitCore()
	die()
	step(InputRestart)
	if world.X[PlayerIdx] != 140 || world.Potions != 3 {
		t.Fatal("sem bandeira deve começar do início")
	}
	touchFlag(0)
	world.Won = true
	step(0)
	step(InputRestart)
	if world.Reached != 0 || world.X[PlayerIdx] != 140 {
		t.Fatal("após a vitória a sessão deve ser nova")
	}
	touchFlag(0)
	InitCore()
	if saved.Reached != 0 || world.Reached != 0 {
		t.Fatal("InitCore deve apagar o checkpoint")
	}
}

func TestCheckpointNoAlloc(t *testing.T) {
	InitCore()
	var buf [MaxEntities]Snapshot
	allocs := testing.AllocsPerRun(200, func() {
		world.Reached = 0
		world.X[PlayerIdx], world.Y[PlayerIdx] = 1000, 532
		StepInternal(0, 1./60, buf[:])
		world.HP[PlayerIdx] = 0
		StepInternal(0, 1./60, buf[:])
		StepInternal(InputRestart, 1./60, buf[:])
	})
	if allocs != 0 {
		t.Fatalf("alocou %.2f por execução", allocs)
	}
}
