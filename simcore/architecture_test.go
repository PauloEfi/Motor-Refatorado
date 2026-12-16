package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// Guarda arquitetural: o estado global só pode ser usado pela fachada.
// Impede que o Objeto Deus volte a crescer em manutenções futuras.
func TestGlobalWorldOnlyInFacade(t *testing.T) {
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if f == "sim_core.go" || strings.HasSuffix(f, "_test.go") {
			continue
		}
		tree, err := parser.ParseFile(token.NewFileSet(), f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(tree, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && id.Name == "world" {
				t.Errorf("%s referencia o estado global", f)
				return false
			}
			return true
		})
	}
}

// Idempotência: segurar o botão de interagir ou repetir a conversa
// não pode conceder o presente outra vez.
func TestGiftIsIdempotent(t *testing.T) {
	var ses Session
	prog := Progress{Potions: 3}
	ses.Near = 1
	for i := 0; i < 6; i++ {
		interact(&ses, &prog)
	}
	if prog.Potions != 4 {
		t.Fatalf("potions = %d, esperado 4", prog.Potions)
	}
}
