package main

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math/rand"
	"testing"
)

// Teste de caracterização: registra o comportamento observável (todos os bytes
// devolvidos pela ABI) para detectar qualquer mudança causada pela refatoração.
// Hashes gravados a partir do código ORIGINAL, em linux/amd64.
func traceHash(seed int64, ticks int, mode string) string {
	// Sem checkpoints o jogo deve ser idêntico ao original.
	defer func(xs []float32) { checkpointXs = xs }(checkpointXs)
	checkpointXs = nil
	InitCore()
	r := rand.New(rand.NewSource(seed))
	h := sha256.New()
	var buf [MaxEntities]Snapshot
	var mask uint32
	for t := 0; t < ticks; t++ {
		switch mode {
		case "journey":
			mask = InputRight | InputAttack
			if world.HP[16] < 62 && t%2 == 0 {
				mask |= 256
			}
			if t%97 == 0 {
				mask |= InputJump
			}
		default:
			if t%7 == 0 {
				mask = 0
				for bit := 0; bit <= 10; bit++ {
					p := 6
					if bit == 1 {
						p = 2
					}
					if bit >= 7 {
						p = 40
					}
					if r.Intn(p) == 0 {
						mask |= 1 << bit
					}
				}
			}
			// teleportes para exercitar NPCs, plataformas e inimigos
			if mode == "tour" && t%240 == 0 {
				world.X[PlayerIdx] = float32(r.Intn(6300))
				world.Y[PlayerIdx] = float32(150 + r.Intn(380))
				if r.Intn(3) == 0 {
					world.X[PlayerIdx], world.Y[PlayerIdx] = world.X[23], 532
				}
			}
		}
		n := StepInternal(mask, 1./60, buf[:])
		binary.Write(h, binary.LittleEndian, n)
		binary.Write(h, binary.LittleEndian, buf[:n])
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

var golden = []struct {
	name  string
	seed  int64
	ticks int
	want  string
}{
	{"journey", 0, 4000, "b7b804c11bb02875"},
	{"random", 1, 6000, "676cce59feb0b92a"},
	{"random", 2, 6000, "16adbe0d18cce28f"},
	{"random", 3, 6000, "edeee4ae77ea3229"},
	{"tour", 4, 12000, "3837f784bdf3992c"},
	{"tour", 5, 12000, "5cb6d112ddc11675"},
	{"tour", 6, 12000, "f5d8f8716d549528"},
}

func TestCharacterization(t *testing.T) {
	for _, g := range golden {
		got := traceHash(g.seed, g.ticks, g.name)
		if got != g.want {
			t.Errorf("%s seed=%d: hash %s, esperado %s", g.name, g.seed, got, g.want)
		}
	}
}
