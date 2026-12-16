package main

const (
	MaxEntities = 256
	Gravity     = 1850.0 // px/s²
	ParryWindow = 0.183  // 11 frames @ 60 Hz
	HitstopDur  = 0.050  // 3 frames @ 60 Hz
	AttackDur   = 0.300  // 18 frames @ 60 Hz

	// Bitmask de entrada
	InputLeft   uint32 = 1 << 0
	InputRight  uint32 = 1 << 1
	InputJump   uint32 = 1 << 2
	InputParry  uint32 = 1 << 3
	InputAscend uint32 = 1 << 4
	InputAttack uint32 = 1 << 5

	InputInteract uint32 = 1 << 6
	InputMenu     uint32 = 1 << 7
	InputPotion   uint32 = 1 << 8
	InputCinema   uint32 = 1 << 9
	InputRestart  uint32 = 1 << 10

	// Estados (<10 dinâmicos, >=10 geometria estática 2.5D)
	StateIdle           uint32 = 0
	StateAttack         uint32 = 1
	StateParry          uint32 = 2
	StateAscend         uint32 = 3
	StateStunned        uint32 = 4
	StateEnemyTelegraph uint32 = 5
	StateEnemyStrike    uint32 = 6
	StateRun            uint32 = 7
	StateJump           uint32 = 8
	StateFall           uint32 = 9
	StatePlatform       uint32 = 10
	StatePillar         uint32 = 11
	StateTower          uint32 = 12
	StateCheckpoint     uint32 = 13

	// Flags (bits 8..9 armazenam o índice de animação 0..3)
	FlagFacingRight uint32 = 1 << 0
	FlagHitFlash    uint32 = 1 << 1
	FlagActive      uint32 = 1 << 2
	FlagIsEnemy     uint32 = 1 << 3
	AnimFrameShift  uint32 = 8
	AnimFrameMask   uint32 = 0x3 << AnimFrameShift

	// Particionamento estático back-to-front (1 draw call instanciado sem sort)
	PlatStart  int32 = 10
	PlatEnd    int32 = 14
	EnemyStart int32 = 14
	EnemyEnd   int32 = 23
	PlayerIdx  int32 = 16
	TotalEnts  int32 = 39
)
