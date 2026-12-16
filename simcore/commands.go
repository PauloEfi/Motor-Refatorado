package main

// Comandos de interface: cinema, menu, diálogo e elixir.
// Devolve os botões recém-pressionados que ainda valem para a jogabilidade.
func applyCommands(e *Entities, ses *Session, prog *Progress, justPressed uint32, dt float32) uint32 {
	if justPressed&InputCinema != 0 && !ses.Menu && ses.Talk == 0 && e.HP[PlayerIdx] > 0 && !ses.Won {
		if ses.Cine == 0 {
			ses.Cine = .001
		} else {
			ses.Cine = 0
		}
	}
	if ses.Cine > 0 {
		ses.Cine += dt
		if ses.Cine >= 18 {
			ses.Cine = 0
		}
		justPressed = 0
	}
	if justPressed&InputMenu != 0 && ses.Talk == 0 {
		ses.Menu = !ses.Menu
	}
	if justPressed&InputInteract != 0 && !ses.Menu {
		interact(ses, prog)
	}
	if justPressed&InputPotion != 0 {
		drinkPotion(e, prog)
	}
	return justPressed
}

// interact fecha o diálogo ou o abre; o presente é concedido uma única vez.
func interact(ses *Session, prog *Progress) {
	if ses.Talk != 0 {
		ses.Talk = 0
		return
	}
	if ses.Near == 0 {
		return
	}
	ses.Talk = ses.Near
	bit := uint32(1) << ses.Near
	if prog.Gifts&bit == 0 {
		prog.Gifts |= bit
		prog.Potions++
	}
}

func drinkPotion(e *Entities, prog *Progress) {
	hp, limit := e.HP[PlayerIdx], maxLife(prog.XP)
	if prog.Potions > 0 && hp > 0 && hp < limit {
		e.HP[PlayerIdx] = min(limit, hp+45)
		prog.Potions--
	}
}
