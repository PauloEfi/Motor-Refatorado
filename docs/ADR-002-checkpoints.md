# ADR-002: Checkpoints com cópia do mundo

## Decisão
Na primeira ativação, o mundo inteiro (`WorldState`, um valor sem ponteiros) é
copiado. Ao renascer, a cópia é restaurada e o estado transitório é limpo.

## Alternativas descartadas
- Salvar só posição e XP: inimigos derrotados depois da bandeira continuariam
  mortos sem o XP correspondente, ou dariam XP duas vezes.
- Persistir em disco: não foi pedido; exigiria formato versionado.

## Consequências
- Idempotente por construção: restaurar N vezes produz o mesmo estado.
- Zero alocação (cópia entre variáveis globais).
- Três entidades novas ao final do snapshot (estado 13). Layout ABI inalterado.
- Benchmark do tick: 446 ns para 498 ns.
