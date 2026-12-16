package main

// O estado é agrupado por razão de mudança. Os grupos são embutidos em
// WorldState apenas para agregação: cada sistema recebe somente os que usa.

// Entities é o armazenamento em colunas (SoA) das entidades.
type Entities struct {
	Count    int32
	X, Y, Z  [MaxEntities]float32
	VX, VY   [MaxEntities]float32
	State    [MaxEntities]uint32
	Flags    [MaxEntities]uint32
	HP       [MaxEntities]int32
	Timer    [MaxEntities]float32
	Cooldown [MaxEntities]float32
}

// PlayerState guarda o que só existe para o jogador.
type PlayerState struct {
	OnGround     bool
	AscendTarget float32
	Combo        int32
	Chain        float32
	Hurt         float32
	Buffer       float32
}

// Progress é a progressão da sessão: experiência, itens e presentes.
type Progress struct {
	XP, Potions int32
	Gifts       uint32
}

// Session é o modo de tela: diálogo, menu, cinema e vitória.
type Session struct {
	Talk, Near int32
	Cine       float32
	Menu, Won  bool
}

// Clock é o tempo da simulação.
type Clock struct {
	HitstopRem float32
	AnimClock  float32
}

// WorldState apenas compõe os grupos; não contém regra de jogo.
type WorldState struct {
	Entities
	PlayerState
	Progress
	Session
	Clock
	Checkpoints
	PrevInput uint32
	fight     combat
}
