# Omega CLI · Backlog cerrado

Revisión e implementación del 14 de diciembre de 2026 a partir de `e46bccf`.

**Estado: cerrado.** Las 36 tareas (R01–R13, C01–C10, U01–U06, T01–T07) están implementadas y comprobadas. Este archivo ya no es una hoja de ruta activa.

## Evidencia final

| Comprobación | Resultado |
| --- | --- |
| `make lint` y compilación de `./cmd/omega` | Correctas |
| `TERM=dumb` / `TERM=xterm-256color` `go test ./...` | Correctas (CI en ubuntu, macOS y Windows) |
| `go test -race` en safety/agent/sudo/quarantine/cli/plan | Correcto |
| Cross-compilación linux/windows amd64 | Correcta |
| Smoke empaquetado y terminal (`scripts/package_smoke.py`, `scripts/terminal_smoke.py`) | Correctos; también en CI |
| Contrato: `restore --json` → `[]`, conflictos → 64, MCP no acepta `0000`, `--max-cost NaN` → 64 | Correctos |
| `dirSize` marca estimaciones incompletas (`size_incomplete`) | Correcto |

## Cerrado

- **P0** R01–R06 — restauración sin sobrescritura, purga separada, caducidad única, planes con snapshot/identidad, `--allow-purge`
- **P1** R07–R13 — generaciones, diario atómico, recuperación, diario obligatorio, fallos agregados, auditoría visible, planes atómicos
- **P1** C01–C10 — uso 64, JSON estable, CI sin IA, presupuestos finitos, fix acotado, cancelación, MCP, perfiles de terminal
- **P2** U01–U06 — ayuda, restore localizable, bytes seleccionados vs papelera, schedule real, `plan check`, recorridos de disco
- **P2** T01–T07 — matrices, privacidad, PTY, smoke multiplataforma, `-race` ampliado
