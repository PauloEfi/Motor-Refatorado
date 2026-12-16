# ADR-001: Separação do Objeto Deus em simcore

## Contexto
`WorldState` (31 campos) e a global `world` eram lidos e escritos por física,
combate, IA, diálogo, inventário, menu, cinema e serialização.

## Decisão
Agrupar o estado por razão de mudança (Entities, PlayerState, Progress, Session,
Clock, combat) e fazer cada sistema receber por parâmetro apenas o que usa.
`sim_core.go` é a única fachada que acessa a global.

## Alternativas descartadas
- Só dividir em arquivos: o acoplamento pela global continuaria.
- Interfaces/ECS: indireção e reescrita sem necessidade atual; risco para o
  contrato de zero alocação.
- Pacotes Go separados: exigiria exportar campos e alterar os testes existentes.

## Consequências
- ABI (32 bytes), `SimInit` e `SimStep` não mudam.
- Os grupos são embutidos em `WorldState`, preservando os testes existentes.
- Custo medido: cerca de +5% no benchmark Go e +2% via FFI.
- Os sistemas ainda compartilham `Entities`; não há isolamento total.
