# TODO: hoja de ruta para situar omega como nº 1

Auditoría competitiva + interna del **10 de diciembre de 2026** sobre `main`
(~`cf8921c`, entonces **v0.45.1**). Revisión de avance el **11 de diciembre
de 2026** contra **v0.46.0** (`967f5f0`): qué quedó hecho, a medias o sin
tocar tras el trabajo de Oleada A (#69). Este fichero sustituye el contenido
anterior (revisiones cerradas de noviembre); el historial sigue en git.

**Categoría:** mantenimiento de máquina con IA — actualizar, limpiar,
diagnosticar y reparar en macOS, Linux y Windows, con política de riesgo y
aprobaciones humanas.

**Criterios de prioridad**

| Prioridad | Significado |
|---|---|
| **P0** | Seguridad rota, promesa falsa al usuario, o bloqueo de adopción en una plataforma “soportada” |
| **P1** | Gap frente a un líder de categoría, o deuda que impide escalar features con confianza |
| **P2** | Diferenciador claro vs competencia; calidad, DX o cobertura |
| **P3** | Pulido, marketing, ecosistema y comodidades |

Cada ítem indica **por qué** (competidor o evidencia de código) y **qué hacer**.
Los checkboxes están abiertos a propósito: es backlog, no un informe de lo ya
hecho.

---

## 1. Posición actual (veredicto)

omega ya no es “otro cleaner”: combina **update multi-PM** (como topgrade),
**limpieza profunda + Mac hygiene** (como Mole / CleanMyMac / Sensei),
**diagnóstico y reparación con modelo**, **política de riesgo**, **modo
sin IA**, **MCP**, **límites de disco para agentes** y **apps de escritorio**.

Para ser nº 1 no basta con más features: hay que **ganar en confianza
percibida, profundidad por plataforma, empaquetado, seguridad estructural de
limpieza y experiencia de producto** frente a líderes especializados.

| Fortaleza propia | Debilidad frente a líderes |
|---|---|
| Diagnóstico + fix al fallar un step | Mole/CleanMyMac ganan en UX “un clic” y treemap de disco |
| Clasificador de riesgo + cards | topgrade gana en cobertura de PMs (Nix, AUR helpers, bootc, WU install…) |
| Suite AI-agent (agents, skills, assist, disk limits, MCP) | Void / Roomy / lysosome / disk-janitor / agentrinse son más “agent-native” en quarantine + revalidación |
| Offline / `--no-ai` + JSON para CI | Sensei gana en sensores, S.M.A.R.T., termales, menú bar en vivo |
| Cross-platform real (CLI) | GUI Win/Linux Wails; Win sin elevación UAC; firma SmartScreen |
| MIT + un binario Go | topgrade/Mole tienen más distribución (winget, AUR, nixpkgs, etc.) |

---

## 2. Mapa de competidores (revisión en profundidad)

### 2.1 Competidores directos (misma tesis de producto)

#### topgrade ([topgrade-rs/topgrade](https://github.com/topgrade-rs/topgrade))

- **Qué es:** actualizador universal en Rust: detecta gestores y los ejecuta en
  secuencia. GPL-3.0, ~3.5k+ stars, maduro.
- **Fortalezas:** cobertura enorme de steps (apt/dnf/pacman/AUR helpers/yay/
  paru, Nix, home-manager, bootc, rpm-ostree, apk, emerge, fwupd, winget,
  Scoop, Chocolatey, **instalación de Windows Update**, WSL, plugins de
  editores, frameworks de shell, custom pre/post); configuración TOML
  familiar; empaquetado en **winget, Scoop, Chocolatey, AUR, nixpkgs,
  Alpine, Fedora Copr, MacPorts**; `--dry-run`, `--cleanup`, `--fail-fast`;
  reintentos y resumen claros; comunidad grande.
- **Debilidades:** si un step falla, **tú** diagnosticas; cuelga en prompts
  sudo; sin cards de aprobación semántica; sin limpieza profunda de caches/
  leftovers; sin Mac login/menubar/Dock; sin IA, MCP ni memoria entre runs;
  sin GUI.
- **Amenaza a omega:** es el default mental de “actualizar todo”. Quien solo
  quiere updates no necesita omega.
- **Oportunidad:** absorber su cobertura de PMs **y** diferenciar en
  recovery + safety + AI. Documentar “por qué no solo topgrade” con demos de
  fix en vivo.

#### Mole ([tw93/Mole](https://github.com/tw93/Mole), [mole.fit](https://mole.fit/docs))

- **Qué es:** CLI libre (`mo`, GPL-3.0) + app nativa de pago (~$19, una vez)
  para Mac (y app Windows). Limpieza, uninstall con leftovers, updates
  (Sparkle/Electron/brew/MAS/GitHub Releases), startup items, optimize,
  treemap de disco, monitor en vivo (CPU/GPU/mem/red).
- **Fortalezas (2026):** Clean con categorías (caches de apps/AI/devtools,
  leftovers, System Data, snapshots locales TM, hardlink-aware sizing);
  Software (updates + startup + uninstall profundo en 15+ dirs de Library);
  Optimize con gates de seguridad y motivos de skip; Analyze (treemap);
  Status (monitor); whitelist; Trash opcional; UX nativa pulida; precio
  one-time vs suscripción CleanMyMac.
- **Debilidades:** foco Mac (CLI); sin agente que lea un error y lo arregle;
  sin política de riesgo tipo omega sobre comandos arbitrarios; sin suite
  multiplataforma de updates al nivel topgrade; sin MCP / agent leftovers
  como producto central; la app de pago fragmenta OSS vs comercial.
- **Amenaza:** en Mac, Mole es el “all-in-one” que la gente recomienda en
  foros. Treemap + monitor + uninstall son tabla stakes visuales.
- **Oportunidad:** emparejar treemap/monitor/uninstall leftovers **sin**
  perder el diferencial AI+safety; posicionar omega como “Mole + topgrade +
  cerebro cuando algo se rompe”.

### 2.2 Suites comerciales de limpieza / mantenimiento (Mac)

#### CleanMyMac (MacPaw)

- Smart Care guiado, malware, updates de apps, uninstall, menú bar, marca
  fuerte, Setapp. Precio alto (suscripción o ~$120 one-time).
- **Tabla stakes:** onboarding no técnico, malware, confianza de marca,
  “un botón”.
- **omega debe:** flujo guiado equivalente a `magic`/`quick` con lenguaje
  no-dev; opcional escáner de malware vía integración (ClamAV / XProtect
  status), no reinventar AV; narrativa de “sin suscripción, open source,
  tú apruebas cada borrado”.

#### Sensei (Cindori)

- Cleanup + uninstall + large/dup files + **monitor termal/S.M.A.R.T./TRIM/
  battery/disk benchmark**. $29/año o $59 lifetime.
- **Gap omega:** health es de configuración/OS, no de sensores hardware en
  vivo ni menú bar persistente.
- **Acción:** menú bar / tray con espacio libre, presión de memoria, estado
  de la última run; SMART vía `smartctl`/`diskutil` donde exista; no
  copiar fans/GPU a menos que sea diferencial claro.

#### DaisyDisk

- Treemap/sunburst de disco, compra única ~$10. No es cleaner automático.
- **Gap:** `omega disk` encuentra grandes/duplicados pero **no visualiza**.
- **Acción:** treemap TUI + vista GUI (y export HTML/SVG).

#### AppCleaner / Pearcleaner / OnyX / Brello / Tidy Mac

- Uninstall leftovers (AppCleaner, Pearcleaner — este último en pausa),
  maintenance tasks (OnyX), cleaners con undo a Trash (Brello).
- **Acción:** uninstall con cobertura ≥15 Library dirs (como Mole), siempre
  a Trash + undo; nunca borrar “System Data” sin explicación honesta.

### 2.3 Competidores “AI / agent disk” (categoría emergente 2025–2026)

Estos no reemplazan topgrade, pero **disputan el posicionamiento “hecho para
agentes”** que omega ya reclama (`agents`, `disk limits`, `assist`, MCP).

| Proyecto | Tesis | Lo que omega debe copiar o superar |
|---|---|---|
| **Void** ([eladbash.com/void](https://eladbash.com/void/)) | Limpieza agent-era: worktrees, transcripts, modelos locales, 15 ecosistemas, MCP, hooks SessionStart, menu bar, Guard mode (avisos 15%/5%), plan→apply, risk Safe/Caution/Danger, APFS clones para modelos duplicados, VACUUM de state.vscdb sin borrar chats | Plan digestido con caducidad; re-check antes de mutar; usage por agente; hooks en Claude/Cursor; Guard mode; clone/hardlink de pesos duplicados; menú bar nativo en 3 OS |
| **Roomy** | scan→plan JSON→clean con tiers safe/caution/warning; restore; contrato JSON para agentes | Contrato estable `omega plan` / apply con schema versionado |
| **lysosome** | Worktrees dormidos “safe to drop”; scan machine-wide; Trash; REVIEW nunca auto | Heurística ownership + merge/push/lock antes de borrar worktrees |
| **disk-janitor** | Agentes **no** pueden `rm -rf`: plan con digest SHA-256, approve tipado, quarantine→purge TTL, MCP sin approve/purge, allowlists estrictas, audit log hash-chained | Aislar mutaciones peligrosas detrás de plan+digest; quarantine por defecto; MCP danger-free |
| **agentrinse** | Ownership/reachability de agentes; quarantine worktrees; vacuum Codex con rollback; fail-closed | Modelo de ownership explícito; undo journal unificado más allá de `mac undo` |

### 2.4 Herramientas adyacentes / sustitutos parciales

- **Homebrew / apt / winget solos:** fragmentan el flujo; omega gana como
  orquestador, pierde si el orquestador es más frágil que el PM nativo.
- **nix / home-manager / Ansible / chezmoi:** “mantenimiento declarativo”.
  omega export/bootstrap es el germen; falta round-trip idempotente y
  soporte Nix/bootc de primera clase.
- **BleachBit / CCleaner / Glary / Wise Care:** limpieza Windows/Linux
  mainstream; omega debe ser claramente más seguro y auditable.
- **iStat Menus / Activity Monitor:** monitor; Sensei/Mole ya lo empujan
  como expectativa de suite.
- **Agentes genéricos (Claude Code / Cursor)** haciendo `rm` ad-hoc: la
  amenaza reputacional; omega+MCP debe ser **el** camino seguro que esos
  agentes llamen.

### 2.5 Matriz competitiva resumida

| Capacidad | omega | topgrade | Mole | CleanMyMac | Sensei | Void |
|---|---|---|---|---|---|---|
| Updates multi-PM | ●●●○ | ●●●● | ●●○○ | ●●○○ | ●○○○ | ○○○○ |
| Deep clean / leftovers | ●●●○ | ○○○○ | ●●●● | ●●●● | ●●●○ | ●●●● (agent) |
| Diagnóstico + fix IA | ●●●● | ○○○○ | ○○○○ | ○○○○ | ○○○○ | ○○○○ |
| Risk policy / approvals | ●●●● | ●○○○ | ●●○○ | ●●○○ | ●●○○ | ●●●● |
| Disk treemap | ●○○○ | ○○○○ | ●●●● | ●●○○ | ●●○○ | ●●○○ |
| Live monitor / sensors | ●○○○ | ○○○○ | ●●●● | ●●○○ | ●●●● | ●●○○ (space) |
| Agent worktrees / MCP | ●●●○ | ○○○○ | ○○○○ | ○○○○ | ○○○○ | ●●●● |
| macOS hygiene (login/Dock) | ●●●● | ○○○○ | ●●●○ | ●●○○ | ●○○○ | ○○○○ |
| Linux depth | ●●●○ | ●●●● | ○○○○ | ○○○○ | ○○○○ | ●●○○ |
| Windows depth | ●●○○ | ●●●● | ●●○○ (app) | ○○○○ | ○○○○ | ●●○○ |
| GUI nativa 3 OS | ●●○○ | ○○○○ | ●●●○ | ●●●● | ●●●● | ●●●● |
| Offline / CI JSON | ●●●● | ●●○○ | ●○○○ | ○○○○ | ○○○○ | ●●○○ |
| Distribución stores | ●●○○ | ●●●● | ●●●○ | ●●●● | ●●●○ | ●○○○ |

Leyenda: ●●●● líder · ●●●○ fuerte · ●●○○ usable · ●○○○ mínimo · ○○○○ ausente.

---

## 3. Pilares para ser nº 1

1. **Confianza estructural** — quarantine, digest de planes, Trash-first,
   undo universal, MCP sin danger tools, peer-auth sudo.
2. **Paridad (y luego superioridad) vs Mole en Mac UI** — treemap, monitor,
   uninstall leftovers, optimize skips con motivo.
3. **Paridad vs topgrade en cobertura de updates** — Nix, AUR helpers,
   bootc, WU install, más distros; recovery que topgrade no tiene.
4. **Liderazgo agent-era** — superar Void/Roomy/janitor en ownership,
   limits, assist, skills y “el agente llama a omega, no a `rm`”.
5. **Tres plataformas first-class** — Windows elevation + firma; Linux
   inmutable/Nix; GUI nativa o paridad real Wails.
6. **Distribución y descubrimiento** — winget/Scoop/AUR/nix; onboarding
   no-dev; demos, benchmarks públicos, website.
7. **Ingeniería interna** — desacoplar `cli` god-package, CI race/lint,
   tests GUI, observabilidad.

---

## 4. Backlog: seguridad y promesas (P0)

- [x] **P0 — `Validate` / `Passwordless` usan `/usr/bin/sudo` a ciegas**
  - Evidencia: [`internal/sudo/sudo.go`](internal/sudo/sudo.go) (`Validate`,
    `Passwordless`) vs `realSudo()` ya usado en el wrapper.
  - Impacto: en NixOS / wrappers de PATH, “contraseña incorrecta” falsa o
    NOPASSWD no detectado.
  - Hacer: usar `realSudo()`; test con seam de `lookPath`.

- [x] **P0 — Askpass bridge en Windows sin peer auth**
  - Evidencia: [`internal/sudo/peer_other.go`](internal/sudo/peer_other.go)
    (`startedBySudo` → true); comentario “no publicados” pero Windows sí lo
    está; AF_UNIX existe.
  - Impacto: si hay password en el `Bridge`, otro proceso local puede
    pedirla por el socket.
  - Hacer: no arrancar bridge en Windows sin peer creds; o deny-by-default
    si `peerPID` falla; tests de regresión.

- [x] **P0 — `--offline` es alias oculto de `--no-ai` (sigue usando red)**
  - Evidencia: [`internal/cli/root.go`](internal/cli/root.go) (~502–504).
  - Impacto: usuarios/scripts creen “sin red”.
  - Hacer: o bien `--offline` bloquea red en runner/llm/docs fetch, o
    eliminar el alias y documentar solo `--no-ai`.

- [~] **P0 — Quarantine + revalidación antes de borrados irreversibles**
  - Por qué: Void, disk-janitor, agentrinse, Brello; CleanMyMac/Mole ganan
    en “puedo deshacer”.
  - Hacer: mutaciones de clean/disk/agents/deepclean → Trash o quarantine
    TTL; re-check inode/mtime/symlink; `omega restore`; journal único.
  - MCP: **nunca** exponer purge permanente ni approve tipado (patrón
    disk-janitor).
  - **v0.46.0 (parcial):** paquete [`internal/quarantine`](internal/quarantine)
    + `omega restore` + Trash-first en `disk limits enforce` vía
    `PruneArtifactQuarantine`. **Falta:** journal único en clean/agents/
    deepclean/uninstall; re-check inode/mtime/symlink antes de mutar;
    cablear `AuditLog` (hoy solo tests); TTL purge de cuarentena en el
    flujo real.

- [~] **P0 — Plan con digest (content-addressed) para limpiezas batch**
  - Por qué: Roomy / disk-janitor / Void `plan`→`apply`.
  - Hacer: `omega plan` escribe JSON + SHA-256; `apply` exige digest
    intacto; caducidad; abortar si el mundo cambió.
  - **v0.46.0 (a medias):** librería [`internal/plan`](internal/plan) con
    digest SHA-256 + tests. **No hay** comando `omega plan` / `apply`, ni
    ningún caller fuera del paquete: código huérfano hasta cablearlo.

---

## 5. Backlog: gaps competitivos de producto (P1)

### 5.1 Frente a Mole / CleanMyMac / DaisyDisk / Sensei

- [ ] **P1 — Treemap / sunburst de disco (TUI + GUI)**
  - Competidor: Mole Analyze, DaisyDisk.
  - Hacer: vista interactiva sobre el walk de `omega disk`; tamaños
    hardlink-aware y sparse-honest (Void/Mole); drill-down; acciones a
    Trash desde la celda.

- [ ] **P1 — Uninstall leftovers con cobertura tipo Mole (≥15 Library dirs)**
  - Incluir: Application Support, Caches, Preferences, Logs, Launch
    Agents/Daemons, Login Items, Containers, Group Containers, Saved State,
    Input Methods, Dock cleanup.
  - Selección conservadora: datos ambiguos **desmarcados**; Trash + undo.

- [ ] **P1 — Optimize pass con “skip con motivo”**
  - Competidor: Mole Optimize (Quick Look, SQLite vacuum, Spotlight,
    orphaned agents, etc.).
  - Hacer: catálogo de tareas de mantenimiento OS con prechecks; panel de
    “omitido porque…”.

- [ ] **P1 — Updates de apps no-brew (Sparkle / Electron / GitHub Releases)**
  - Competidor: Mole Software Updates.
  - Hacer: detector + update in-place o handoff a App Store; lista en
    `analyze`/`update`.

- [ ] **P1 — System Data explicado con honestidad**
  - Competidor: Mole Clean (System Data ≠ carpeta).
  - Hacer: UI que separe “lo que omega midió” vs cifra de Ajustes;
    snapshots TM locales con warning explícito.

- [ ] **P1 — Monitor / menú bar / tray**
  - Competidor: Mole Status, Sensei, Void Guard, CleanMyMac Menu.
  - Hacer: menú bar macOS + tray Win/Linux: espacio libre, última run,
    pendientes, atajo a `quick`/`analyze`; alertas 15%/5% libres (Guard).

- [ ] **P1 — Hardware health de primera clase**
  - Competidor: Sensei (SMART, battery cycle, thermals).
  - Hacer: ampliar `omega health` con SMART/`ioreg`/power metrics donde
    haya APIs estables; no fingir fans si no hay fuente fiable.

- [ ] **P1 — Flujo “Smart Care” para no-devs**
  - Competidor: CleanMyMac.
  - Hacer: wizard post-`setup`: analizar → plan en lenguaje claro → una
    confirmación; `magic` ya acerca esto, falta copy y GUI home.

- [ ] **P1 — Malware / protección (integración, no motor propio)**
  - Competidor: CleanMyMac.
  - Hacer: estado XProtect/MRT/Defender; opcional ClamAV scan; nunca
    reclamar AV completo sin serlo.

### 5.2 Frente a topgrade

- [ ] **P1 — Cobertura de package managers al nivel topgrade**
  - Añadir/mejorar steps: **Nix / nix-env / home-manager**, **bootc**,
    **rpm-ostree**, **apk (Alpine)**, **emerge**, **xbps**, helpers AUR
    (yay/paru/pamac/…), **MacPorts**, plugins Vim/Neovim/Emacs/VS Code ya
    parciales, frameworks shell (omz/fisher), **tlmgr**, etc.
  - Evidencia gap: topgrade config + platforms docs vs
    [`internal/steps/steps.go`](internal/steps/steps.go).

- [ ] **P1 — Instalar Windows Update (no solo listar)**
  - Evidencia: step win documenta “Installing them is left to Windows”.
  - Hacer: step Dangerous con elevación + reboot policy (ask/yes/no) como
    topgrade `updates_auto_reboot`.

- [ ] **P1 — Elevación Windows (UAC) de primera clase**
  - Evidencia: `--sudo` no-op en Windows; choco/DISM frágiles.
  - Hacer: detectar elevated; preflight “reabrir como admin”; helper RunAs
    acotado; GUI deep-link.

- [ ] **P1 — Empaquetado donde está topgrade**
  - Publicar en **winget**, **Scoop**, valorar Chocolatey; AUR;
    nixpkgs/flake; Fedora Copr si hay maintainer.
  - Homebrew-core sigue bloqueado por colisión de nombre: documentar y
    valorar rename cask-only / `omega-maintain` alias.

- [ ] **P1 — Custom commands pre/post con UX de topgrade.toml**
  - Ya hay `steps.d` y hooks: mejorar docs, validación, ejemplos y
    migración desde `topgrade.toml`.

- [ ] **P1 — Importador `omega migrate from-topgrade`**
  - Leer `topgrade.toml` → skip_steps / custom / disable.

### 5.3 Frente a Void / Roomy / lysosome / disk-janitor / agentrinse

- [ ] **P1 — Usage por agente (GB desglosados)**
  - Void `usage_by_agent`: worktrees / transcripts / browsers / models.
  - Ampliar `omega disk limits` + `agents` con totales y tendencias.

- [ ] **P1 — Worktrees: ownership + safe-to-drop**
  - lysosome/Void/agentrinse: clean, merged/pushed, unlock, re-check,
    nunca `--force`.
  - Unificar con `omega git` / deepclean / agents.

- [ ] **P1 — Compactación segura de DBs de agentes**
  - Void: VACUUM `state.vscdb` / transcripts sin borrar historial;
    agentrinse: Codex vacuum con rollback.
  - Hacer: acciones Caution con copia de seguridad.

- [ ] **P1 — Modelos locales / pesos abiertos: shared layers + dedup COW/hardlink**
  - Void: Ollama layers una vez; HF detached; clone APFS de duplicados.
  - Integrar en `disk limits` / clean.
  - **Estado 11-dic-2026:** no implementado. Providers locales (Ollama /
    LM Studio / custom) ya existen para *usar* modelos; esto es dedup de
    pesos en disco, no soporte de provider.

- [ ] **P1 — Hooks SessionStart / WorktreeRemove**
  - Void: avisar disco bajo; trim artifacts al cerrar worktree.
  - Empaquetar snippets Claude Code / Cursor / Codex.

- [ ] **P1 — Contrato JSON estable para agentes**
  - Schema versionado (`scan`, `plan`, `apply`, `restore`) documentado en
    AGENTS.md / MCP; tests de contrato.

- [ ] **P1 — Project graveyard**
  - Void: repos sin commit/edit en N días + remote/dirty/unpushed.
  - Extender `omega git`.

- [ ] **P1 — Allowlist estricta de raíces de borrado**
  - disk-janitor: roots explícitos; denylist de home/system/credentials
    siempre gana.

### 5.4 Cross-cutting de producto

- [ ] **P1 — Paridad GUI macOS SwiftUI ↔ Win/Linux**
  - Deletes en ventana; Tools/Skills/Configure/Agents; firma Authenticode
    Windows; packaging `.msix` / `.appimage`/`.deb`.
  - Valorar GUI nativa Win (WinUI) a medio plazo vs Wails pulido.

- [ ] **P1 — Linux distros inmutables y “diff”**
  - Documentar + steps para Fedora Atomic / Universal Blue / NixOS /
    SteamOS: qué puede omega y qué no; bootc/rpm-ostree.

- [ ] **P1 — `dev activate` en PowerShell / fish / nushell**
  - Hoy parcial (zsh/bash; imprime líneas en otros).

- [ ] **P1 — i18n completo de man page y denegaciones del agente**
  - Man siempre EN; strings de deny en
    [`internal/agent`](internal/agent) hardcode EN → claves i18n.

- [ ] **P1 — Actualizar [`docs/ROADMAP.md`](docs/ROADMAP.md)**
  - Está anclado en 0.13 y contradice Windows shipped; alinea o archiva.

---

## 6. Backlog: auditoría interna de código (P1–P3)

### 6.1 Arquitectura y deuda

- [ ] **P1 — Extraer `internal/appapi` fuera del god-package `cli`**
  - Evidencia: `internal/cli` ~16k LOC; `guiapp` importa `cli`.
  - Hacer: API de Settings/Steps/Tools/Session sin Cobra; CLI y GUI como
    clientes.

- [ ] **P1 — Factor común `full` / `magic` / `ultra`**
  - Evidencia: orquestadores grandes y solapados
    (`full.go` / `magic.go` / `ultra.go`).
  - Hacer: “run planner” + stages config; una sola política
    sudo/unattended/preflight.

- [ ] **P1 — Tests de contrato `guiapp` / `guirpc`**
  - `guiapp` ~481 LOC sin tests; RPC con `_ = Encode` y parse errors
    silenciados ([`internal/guirpc/server.go`](internal/guirpc)).
  - Hacer: Start/Confirm/Password/Stop; errores de encode/parse visibles.

- [ ] **P1 — XCTest / tests UI mínimos para SwiftUI**
  - `macos/Sources/OmegaApp/*` ~1.5k LOC, 0 tests.

- [ ] **P1 — CI: `go test -race`, golangci-lint, cover en safety/agent/sudo**
  - Hoy: `gofmt` + `go vet` + `go test ./...`
    ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)).

- [ ] **P1 — Ampliar corpus + fuzz safety PowerShell**
  - Unix clasificador >> Windows; bypass dialect-specific = riesgo en 1/3
    plataformas.

- [ ] **P1 — Tests del provider OpenCode**
  - [`internal/llm/opencode.go`](internal/llm/opencode.go) sin `*_test.go`.

- [x] **P1 — Observabilidad real: `--debug` / slog**
  - Flag reservado sin efecto ([`root.go`](internal/cli/root.go) ~492).
  - Hacer: niveles, correlación turn/tool/risk/approval en transcript.
  - Hecho: `internal/cli/log.go` implementa `initLogger()`, `Debugf()`,
    `Debugln()` con `slog`. El flag `--debug` activa logging debug → stderr
    vía `PersistentPreRunE` en root. Correlación turn/tool/risk es P1 fase 2.

- [ ] **P2 — Subir ratio de tests en `assist`, `deepclean`, `aiagents`, `ui`, `macos`**
  - Ratios ~0.20–0.32 vs safety más alto.

- [ ] **P2 — Snapshots TUI de pilot / pulse / preflight**
  - Tras rediseño pilot (#67).

- [ ] **P2 — Test de paridad WASM site vs `safety.Classify`**
  - Corpus fijo compartido.

- [ ] **P2 — Partir `review*_test.go` por dominio**
  - Onboarding de reviews más navegable.

- [ ] **P2 — `mustCombo` panic en init de hotkeys**
  - [`internal/macos/hotkeys.go`](internal/macos/hotkeys.go): error
    logueado + test de todos los combos.

- [ ] **P2 — Checklist de paridad Swift vs `app.js` Wails**
  - Misma nav/features; tokens de diseño.

- [ ] **P3 — Documentar “no `pkg/` / no API Go pública” o publicar SDK mínimo**
- [ ] **P3 — Auditoría periódica de deps / tamaño del binario** (Charm stack)
- [ ] **P3 — Archivar análisis históricos** (`docs/analysis-*.md`) fuera del
  camino crítico

### 6.2 Seguridad de producto (código)

- [ ] **P1 — Reforzar que `Preapproved` no silencie `AlwaysConfirm` en UI**
  - Steps always-ask siguen visibles como high-risk tras tick del plan.

- [ ] **P1 — Secret scrubbing + tests en paths GUI y JSON `--format`**
- [ ] **P2 — Hash-chained audit log de mutaciones** (inspiración disk-janitor)
- [ ] **P2 — Escapar nombres hostiles (ANSI/OSC/bidi/newlines) en TUI/JSON/MCP**

---

## 7. Backlog: experiencia, distribución y go-to-market (P2–P3)

- [ ] **P2 — Website: comparativa pública omega vs topgrade vs Mole vs Void**
  - Tabla honesta + GIFs de “step fails → fix”.
- [ ] **P2 — Benchmark reproducible**
  - Escenario CI: máquina sucia sintética; bytes liberados, tiempo,
    intervenciones humanas, fallos recuperados.
- [ ] **P2 — Onboarding de 60 segundos en GUI**
  - Provider → analyze → quick; sin jerga de steps.
- [ ] **P2 — Telemetría opt-in anónima de crashes/features**
  - Solo con consentimiento; nunca prompts ni paths.
- [ ] **P2 — Firma Authenticode + notarización Win; SmartScreen history**
- [ ] **P2 — AppImage / deb / rpm además del tarball**
- [ ] **P2 — Docs: “omega para equipos”** (fleet: schedule + blueprint +
  JSON exit codes)
- [ ] **P2 — Plugin / skill oficial** “use omega MCP, never rm caches”
  para Claude/Cursor/Codex
- [ ] **P3 — Demo interactiva web (WASM) más allá del clasificador**
- [ ] **P3 — Traducir website y man a los 5 idiomas de la UI**
- [ ] **P3 — Programa de design partners** (power users Mole + topgrade)
- [ ] **P3 — Changelog orientado a beneficios** en cada release
- [ ] **P3 — Página de seguridad** (threat model, qué MCP no puede hacer)
- [ ] **P3 — Compatibilidad Apple Intelligence / on-device** cuando el
  context window lo permita (hoy documentado como insuficiente)

---

## 8. Ideas de producto net-new (P2–P3) para distanciarse

- [ ] **P2 — “Rescue mode”**: tras un update roto, snapshot + bisect del
  step culpable + rollback APFS/Btrfs/Restore Point automático opcional.
- [ ] **P2 — Cost & carbon budget** por run (tokens + estimación energética
  local models).
- [ ] **P2 — Policies de organización** (`omega policy`): deny rules
  compartidas, allowlist de steps, firma de blueprints.
- [ ] **P2 — Multi-machine**: export/bootstrap sync; “diff” entre dos
  blueprints.
- [ ] **P2 — Watchdog de agentes zombie** en background (hoy `agents` es
  on-demand).
- [ ] **P2 — Explicabilidad**: cada tick del plan cita evidencia (comando
  dry-run, tamaño, edad, ownership).
- [ ] **P3 — Marketplace de steps comunitarios** firmados (TOML + tests).
- [ ] **P3 — Modo “teaching”**: explica qué haría topgrade/Mole y por qué
  omega elige otra acción.
- [ ] **P3 — Integración Time Machine / restic / borg** status en health.
- [ ] **P3 — Perfiles**: laptop batería vs desk desk; CI runner vs dev
  workstation.

---

## 9. Orden de ataque recomendado (secuencias)

### Oleada A — Confianza (bloquea el claim “nº 1 seguro”)

1. P0 sudo `realSudo` / `sudoPath` + peer auth Windows — **hecho** (v0.46)
2. P0 quarantine / Trash-first / restore + plan digest — **parcial**
   (restore + quarantine en disk-limits; plan digest y audit log sin cablear;
   no cubre aún clean/agents/deepclean)
3. P0 honestidad `--offline` eliminado / `--debug`→slog — **hecho** (v0.46;
   correlación turn/tool sigue P1 fase 2)
4. P1 MCP danger-free + contrato JSON versionado — **parcial** (boundary
   documentada, sin purge/approve en MCP; falta schema versionado
   scan/plan/apply/restore)

⚠️ No marcar Oleada A como cerrada hasta cablear `internal/plan`, el
`AuditLog`, y Trash-first en el resto de mutaciones de limpieza.  

### Oleada B — Paridad visual Mac + updates

5. P1 treemap disco  
6. P1 uninstall leftovers Mole-level  
7. P1 cobertura PM tipo topgrade (Nix/AUR/bootc/WU)  
8. P1 elevación Windows + empaquetado winget/Scoop  

### Oleada C — Liderazgo agent-era

9. P1 usage por agente + worktree safe-to-drop + model dedup  
10. P1 hooks SessionStart + Guard mode menú bar  
11. P1 compactación DBs agentes con rollback  

### Oleada D — Ingeniería y escala

12. P1 appapi + tests guiapp/Swift + race/lint CI  
13. P1 factor full/magic/ultra + observabilidad  
14. P2 website comparativa + benchmarks + skills oficiales  

### Oleada E — Distancia

15. Rescue mode, policies de org, multi-machine, marketplace steps  

---

## 10. Definición de “nº 1” (criterios de aceptación del goal de producto)

omega puede reclamar liderazgo de categoría cuando **todo** esto sea cierto
y demostrable:

1. **Seguridad:** ninguna limpieza irreversible sin quarantine/Trash + undo
   documentado; MCP sin tools de destrucción; sudo peer-auth en todas las
   plataformas donde haya bridge; `--offline` significa sin red.
2. **Mac:** treemap + uninstall leftovers + optimize-with-reasons + menú
   bar al menos a la par de Mole en demos lado a lado.
3. **Updates:** cobertura de PMs ≥ topgrade en las tres OSes principales, o
   gaps listados con issue y fecha; WU instalable; Nix/bootc/AUR cubiertos.
4. **Agent-era:** usage por agente, plan digest, hooks, dedup de modelos y
   worktree ownership ≥ Void en un benchmark público.
5. **Windows/Linux:** elevación Win resuelta; distros inmutables
   documentadas y con steps útiles; GUI usable y firmada.
6. **Distribución:** instalable vía winget o Scoop además de GitHub/Homebrew.
7. **Ingeniería:** CI con race + lint; appapi desacoplado; tests de GUI;
   ROADMAP alineado con la versión real.
8. **Narrativa:** website con comparativa honesta y demo de “fallo → fix”
   que topgrade/Mole no pueden replicar.

---

## 11. Evidencia de esta auditoría

| Fuente | Uso |
|---|---|
| README, manual, `omega_help`, v0.45.1 → v0.46.0 | Superficie de producto actual |
| Exploración de `internal/*`, `cmd/*`, `macos/*`, CI | Arquitectura, P0 sudo/offline, gaps tests |
| Docs Mole (mole.fit, nov 2026), GitHub Mole/topgrade | Competidores directos |
| Comparativas CleanMyMac / Sensei / DaisyDisk / Pearcleaner 2026 | Suites Mac |
| Void, Roomy, lysosome, disk-janitor, agentrinse | Competidores agent-disk |
| `docs/ROADMAP.md` | Documentación desfasada (acción P1) |
| Revisión 11-dic-2026 de #69 / v0.46.0 | Qué se shippeó vs librerías huérfanas |

**Leyenda de checkboxes:** `[x]` hecho y cableado · `[~]` parcial / librería
sin producto · `[ ]` pendiente.

**Fuera de alcance de este TODO:** reimplementar las features aquí listadas;
solo el inventario priorizado. Las revisiones `[x]` antiguas viven en el
historial de git de este fichero.
