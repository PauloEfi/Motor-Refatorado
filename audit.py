#!/usr/bin/env python3
"""Auditoria técnica do POLIGLOTA-25D: quality gates e cadeia de custódia.

Uso:  python3 audit.py            # auditoria completa
      python3 audit.py --rapido   # pula Rust/FFI
Saída: audit.log (texto) e audit_report.json.
Código de saída: 0 aprovado, 1 reprovado, 2 incompleto (gate não executado).
Só usa a biblioteca padrão.
"""
import argparse
import datetime
import hashlib
import json
import os
import re
import shutil
import statistics
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
SIM = ROOT / "simcore"
HOST = ROOT / "host_renderer"
COBERTURA_MINIMA = 90.0

IDEMPOTENCIA = ["TestGiftIsIdempotent", "TestElixirOnce", "TestCheckpointRewardsOnce",
                "TestRespawnIsIdempotent", "TestRespawnRestoresSavedProgress"]


class Falha(Exception):
    pass


class Pulado(Exception):
    pass


def rodar(cmd, cwd=ROOT, env=None):
    if not shutil.which(cmd[0]):
        raise Pulado(f"ferramenta ausente: {cmd[0]}")
    try:
        p = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True, timeout=900,
                           env={**os.environ, **(env or {})})
    except subprocess.TimeoutExpired:
        raise Falha(f"tempo esgotado: {' '.join(cmd)}")
    if p.returncode != 0:
        raise Falha(f"{' '.join(cmd)}\n{(p.stdout + p.stderr)[-1500:]}")
    return p.stdout


def testes_exigidos(nomes):
    """Roda os testes nomeados e exige que cada um exista e passe."""
    saida = rodar(["go", "test", "-count=1", "-v", "-run", f"^({'|'.join(nomes)})$", "."], SIM)
    passaram = set(re.findall(r"--- PASS: (\w+)", saida))
    faltam = [n for n in nomes if n not in passaram]
    if faltam:
        raise Falha(f"teste ausente ou ignorado: {', '.join(faltam)}")
    return f"{len(nomes)} teste(s) aprovados"


def gate_versionamento():
    sujo = rodar(["git", "status", "--porcelain"]).strip()
    if sujo:
        raise Falha(f"há alterações sem commit:\n{sujo}")
    n = rodar(["git", "rev-list", "--count", "HEAD"]).strip()
    head = rodar(["git", "rev-parse", "--short", "HEAD"]).strip()
    return f"{n} commits, HEAD {head}"


def gate_formatacao():
    fora = rodar(["gofmt", "-l", "."], SIM).strip()
    if fora:
        raise Falha(f"arquivos fora do gofmt: {fora}")
    rodar(["go", "vet", "./..."], SIM)
    return "gofmt e go vet sem apontamentos"


def gate_testes():
    saida = rodar(["go", "test", "-race", "-count=1", "-cover", "."], SIM)
    m = re.search(r"coverage: ([\d.]+)%", saida)
    if not m or float(m[1]) < COBERTURA_MINIMA:
        raise Falha(f"cobertura abaixo de {COBERTURA_MINIMA}%: {saida.strip()}")
    return f"suíte aprovada com -race, cobertura {m[1]}%"


def gate_desempenho():
    saida = rodar(["go", "test", "-run", "^$", "-bench", "SimStep", "-benchmem", "-count=5", "."], SIM)
    medidas = re.findall(r"([\d.]+) ns/op\s+\d+ B/op\s+(\d+) allocs/op", saida)
    if not medidas:
        raise Falha("benchmark não produziu medidas")
    if any(int(a) for _, a in medidas):
        raise Falha("o tick alocou memória; o contrato exige 0 alocações")
    mediana = statistics.median(float(ns) for ns, _ in medidas)
    return f"mediana {mediana:.0f} ns/tick (orçamento 16.670.000 ns), 0 alocações"


def gate_ffi():
    (ROOT / "build").mkdir(exist_ok=True)
    ext = "dylib" if sys.platform == "darwin" else "so"
    rodar(["go", "build", "-buildmode=c-shared", "-trimpath",
           "-o", str(ROOT / "build" / f"libsimcore.{ext}"), "."], SIM, {"CGO_ENABLED": "1"})
    saida = rodar(["cargo", "test", "--release", "--test", "ffi_contract", "--", "--nocapture"], HOST)
    if "PONS_NATIVE_FFI_PASS" not in saida:
        raise Falha("contrato FFI não confirmou aprovação")
    return "layout de 32 bytes e limites de buffer conferidos entre Go e Rust"


def gate_documentacao():
    exigidos = ["README.md", "docs/ADR-001-separacao-do-worldstate.md",
                "docs/ADR-002-checkpoints.md", "docs/evidencias/testes_depois.txt"]
    faltam = [a for a in exigidos if not (ROOT / a).is_file()]
    if faltam:
        raise Falha(f"ausentes: {', '.join(faltam)}")
    return f"{len(exigidos)} artefatos presentes"


def custodia():
    """SHA-256 dos fontes versionados."""
    try:
        arquivos = rodar(["git", "ls-files", "simcore", "host_renderer", "audit.py"]).split()
    except (Falha, Pulado):
        return {}
    return {a: hashlib.sha256((ROOT / a).read_bytes()).hexdigest()
            for a in arquivos if (ROOT / a).is_file()}


GATES = [
    ("Versionamento", gate_versionamento),
    ("Formatação e análise estática", gate_formatacao),
    ("Testes e cobertura", gate_testes),
    ("Regressão (comportamento original)", lambda: testes_exigidos(["TestCharacterization"])),
    ("Idempotência", lambda: testes_exigidos(IDEMPOTENCIA)),
    ("Arquitetura (sem Objeto Deus)", lambda: testes_exigidos(["TestGlobalWorldOnlyInFacade"])),
    ("Desempenho", gate_desempenho),
    ("Contrato ABI/FFI", gate_ffi),
    ("Documentação", gate_documentacao),
]


def main():
    ap = argparse.ArgumentParser(description="Auditoria do POLIGLOTA-25D")
    ap.add_argument("--rapido", action="store_true", help="pula o gate Rust/FFI")
    args = ap.parse_args()

    agora = datetime.datetime.now().astimezone().isoformat(timespec="seconds")
    linhas, resultados = [f"AUDITORIA POLIGLOTA-25D  {agora}"], []

    def registrar(texto):
        print(texto, flush=True)
        linhas.append(texto)

    for nome, gate in GATES:
        try:
            if args.rapido and gate is gate_ffi:
                raise Pulado("modo --rapido")
            status, detalhe = "APROVADO", gate()
        except Pulado as e:
            status, detalhe = "PULADO", str(e)
        except (Falha, OSError) as e:
            status, detalhe = "REPROVADO", str(e)
        resultados.append({"gate": nome, "status": status, "detalhe": detalhe})
        registrar(f"[{status:^9}] {nome}: {detalhe}")

    estados = {r["status"] for r in resultados}
    if "REPROVADO" in estados:
        veredito, codigo = "REPROVADO", 1
    elif "PULADO" in estados:
        veredito, codigo = "INCOMPLETO", 2
    else:
        veredito, codigo = "APROVADO", 0
    registrar(f"VEREDITO: {veredito}")

    (ROOT / "audit.log").write_text("\n".join(linhas) + "\n", encoding="utf-8")
    (ROOT / "audit_report.json").write_text(json.dumps(
        {"data": agora, "veredito": veredito, "gates": resultados, "sha256": custodia()},
        ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    return codigo


if __name__ == "__main__":
    sys.exit(main())
