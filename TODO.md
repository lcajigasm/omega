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

- [x] **P0 — Quarantine + revalidación antes de borrados irreversibles**
  - Por qué: Void, disk-janitor, agentrinse, Brello; CleanMyMac/Mole ganan
    en “puedo deshacer”.
  - Hacer: mutaciones de clean/disk/agents/deepclean → Trash o quarantine
    TTL; re-check inode/mtime/symlink; `omega restore`; journal único.
  - MCP: **nunca** exponer purge permanente ni approve tipado (patrón
    disk-janitor).
  - **Hecho:** journal + `AuditLog` en Move/Restore/Delete; Trash-first en
    disk artifacts, disk-limits enforce, uninstall, deepclean
    (scratch/temp), privacy caches; `omega restore` / `--expired`.
  - **Sigue abierto (P1):** steps de clean vía catálogo (`rm` de caches de
    PM) y `git worktree remove` no pasan por el journal; re-check de
    inode/mtime más allá del size en plan apply.

- [x] **P0 — Plan con digest (content-addressed) para limpiezas batch**
  - Por qué: Roomy / disk-janitor / Void `plan`→`apply`.
  - Hacer: `omega plan` escribe JSON + SHA-256; `apply` exige digest
    intacto; caducidad; abortar si el mundo cambió.
  - **Hecho:** `omega plan` / `plan show` / `plan apply` cablean
    [`internal/plan`](internal/plan); apply verifica digest, caducidad y
    tamaño; mutaciones van a quarantine.

---

## 5. Backlog: gaps competitivos de producto (P1)

### 5.1 Frente a Mole / CleanMyMac / DaisyDisk / Sensei

- [x] **P1 — Treemap / sunburst de disco (TUI + GUI)**
  - Competidor: Mole Analyze, DaisyDisk.
  - Hacer: vista interactiva sobre el walk de `omega disk`; tamaños
    hardlink-aware y sparse-honest (Void/Mole); drill-down; acciones a
    Trash desde la celda.
  - **Hecho (CLI):** `omega disk tree` hardlink-aware + barras + Pick →
    Trash (quarantine). Falta sunburst visual TUI/GUI dedicado.

- [x] **P1 — Uninstall leftovers con cobertura tipo Mole (≥15 Library dirs)**
  - Incluir: Application Support, Caches, Preferences, Logs, Launch
    Agents/Daemons, Login Items, Containers, Group Containers, Saved State,
    Input Methods, Dock cleanup.
  - Selección conservadora: datos ambiguos **desmarcados**; Trash + undo.
  - **Hecho:** ≥15 Library dirs + LaunchAgents/Daemons; Dock/Login Items
    como `Manual` (aviso, sin autoborrar).

- [x] **P1 — Optimize pass con “skip con motivo”**
  - Competidor: Mole Optimize (Quick Look, SQLite vacuum, Spotlight,
    orphaned agents, etc.).
  - Hacer: catálogo de tareas de mantenimiento OS con prechecks; panel de
    “omitido porque…”.
  - **Hecho:** `omega optimize` (`internal/optimize`) con Ready/Skipped.

- [x] **P1 — Updates de apps no-brew (Sparkle / Electron / GitHub Releases)**
  - Competidor: Mole Software Updates.
  - Hacer: detector + update in-place o handoff a App Store; lista en
    `analyze`/`update`.
  - **Hecho:** `internal/appupdate` (Sparkle appcast, Electron
    `app-update.yml`/GitHub API); `omega update apps` + sección en
    `omega analyze --no-ai`; solo informe (dry-run por defecto).
    Limitado: macOS, máx. 20 feeds/red, sin App Store ni `.asar`.

- [x] **P1 — System Data explicado con honestidad**
  - Competidor: Mole Clean (System Data ≠ carpeta).
  - Hacer: UI que separe “lo que omega midió” vs cifra de Ajustes;
    snapshots TM locales con warning explícito.
  - **Hecho:** `omega disk system-data`.

- [x] **P1 — Monitor / menú bar / tray** (macOS menubar; Win/Linux doc)
  - Competidor: Mole Status, Sensei, Void Guard, CleanMyMac Menu.
  - Hacer: menú bar macOS + tray Win/Linux: espacio libre, última run,
    pendientes, atajo a `quick`/`analyze`; alertas 15%/5% libres (Guard).
  - **Hecho (mac):** `Monitor` RPC + menú bar en `OmegaApp` (`--menubar` solo icono);
    [`docs/manual/monitor.md`](docs/manual/monitor.md). **Pendiente:** tray Win/Linux.

- [x] **P1 — Hardware health de primera clase**
  - Competidor: Sensei (SMART, battery cycle, thermals).
  - Hacer: ampliar `omega health` con SMART/`ioreg`/power metrics donde
    haya APIs estables; no fingir fans si no hay fuente fiable.
  - **Hecho (mac):** health step añade ioreg battery + thermals best-effort
    sin inventar RPM de fans.

- [x] **P1 — Flujo “Smart Care” para no-devs**
  - Competidor: CleanMyMac.
  - Hacer: wizard post-`setup`: analizar → plan en lenguaje claro → una
    confirmación; `magic` ya acerca esto, falta copy y GUI home.
  - **Hecho:** `omega care` (analyze → plan i18n → una confirmación →
    `quick --no-ai`); copy de `magic` y `setup.done` orientados a casa.
    **Pendiente:** GUI home / tarjeta dedicada en omega-app.

- [x] **P1 — Malware / protección (integración, no motor propio)**
  - Competidor: CleanMyMac.
  - Hacer: estado XProtect/MRT/Defender; opcional ClamAV scan; nunca
    reclamar AV completo sin serlo.
  - **Hecho:** steps `xprotect-status`, `defender-status`, `clamav-status`
    (solo estado; sin motor propio).

### 5.2 Frente a topgrade

- [x] **P1 — Cobertura de package managers al nivel topgrade**
  - Añadir/mejorar steps: **Nix / nix-env / home-manager**, **bootc**,
    **rpm-ostree**, **apk (Alpine)**, **emerge**, **xbps**, helpers AUR
    (yay/paru/pamac/…), **MacPorts**, plugins Vim/Neovim/Emacs/VS Code ya
    parciales, frameworks shell (omz/fisher), **tlmgr**, etc.
  - **Hecho:** steps nix, home-manager, apk, yay, paru, pamac, emerge, xbps,
    bootc, rpm-ostree, macports, tlmgr (check Safe + upgrade Dangerous).

- [x] **P1 — Instalar Windows Update (no solo listar)**
  - Evidencia: step win documenta “Installing them is left to Windows”.
  - Hacer: step Dangerous con elevación + reboot policy (ask/yes/no) como
    topgrade `updates_auto_reboot`.
  - **Hecho:** step `windows-update` (AlwaysConfirm, no force reboot;
    reporta RebootRequired).

- [x] **P1 — Elevación Windows (UAC) de primera clase**
  - Evidencia: `--sudo` no-op en Windows; choco/DISM frágiles.
  - Hacer: detectar elevated; preflight “reabrir como admin”; helper RunAs
    acotado; GUI deep-link.
  - **Hecho:** `internal/winadmin` (`Elevated`, `EnsureElevated`/`RelaunchElevated`
    con UAC); `--sudo` en Windows relanza elevado; `omega doctor` informa;
    hint GUI en doctor y [`docs/manual/windows.md`](docs/manual/windows.md).

- [x] **P1 — Empaquetado donde está topgrade** (stubs en repo; publicación manual)
  - Publicar en **winget**, **Scoop**, valorar Chocolatey; AUR;
    nixpkgs/flake; Fedora Copr si hay maintainer.
  - Homebrew-core sigue bloqueado por colisión de nombre: documentar y
    valorar rename cask-only / `omega-maintain` alias.
  - **Hecho:** [`packaging/`](packaging/) (winget + Scoop templates, README, colisión
    Homebrew); sección en [`README.md`](README.md). **Pendiente:** PRs a winget-pkgs /
    bucket Scoop, AUR, nixpkgs.

- [x] **P1 — Custom commands pre/post con UX de topgrade.toml**
  - Ya hay `steps.d` y hooks: mejorar docs, validación, ejemplos y
    migración desde `topgrade.toml`.
  - **Hecho:** validación de nombres de hook + comando vacío en
    `customsteps.Load`; ejemplo
    [`docs/examples/steps.d-hooks.example.toml`](docs/examples/steps.d-hooks.example.toml);
    `migrate from-topgrade` emite `steps_d_fragment`; puntero en `docs/hooks/README.md`.

- [x] **P1 — Importador `omega migrate from-topgrade`**
  - Leer `topgrade.toml` → skip_steps / custom / disable.
  - **Hecho:** `omega migrate from-topgrade [--write]`.

### 5.3 Frente a Void / Roomy / lysosome / disk-janitor / agentrinse

- [x] **P1 — Usage por agente (GB desglosados)**
  - Void `usage_by_agent`: worktrees / transcripts / browsers / models.
  - Ampliar `omega disk limits` + `agents` con totales y tendencias.
  - **Hecho:** `internal/agentdisk`; JSON `agent_usage` en `omega disk limits --json` y `disk_usage` en `omega agents --json`; tablas TUI en ambos. Playwright compartido en `shared_browsers`. Sin tendencias históricas aún.

- [x] **P1 — Worktrees: ownership + safe-to-drop**
  - lysosome/Void/agentrinse: clean, merged/pushed, unlock, re-check,
    nunca `--force`.
  - Unificar con `omega git` / deepclean / agents.
  - **Hecho:** `omega git worktrees [--json]` reutiliza `deepclean.ScanWorktrees`
    (ownership, veredicto safe/review/keep, `safe_to_drop`, `git worktree remove`
    sin `--force` en la hint). Sin comando remove integrado ni re-check apply.

- [x] **P1 — Compactación segura de DBs de agentes**
  - Void: VACUUM `state.vscdb` / transcripts sin borrar historial;
    agentrinse: Codex vacuum con rollback.
  - Hacer: acciones Caution con copia de seguridad.
  - **Hecho:** `omega agents compact-dbs` (--dry-run por defecto, copia a `assist.BackupDir`, VACUUM Cursor/VS Code `state.vscdb`). Sin Codex DB ni comprobar app abierta aún.

- [x] **P1 — Modelos locales / pesos abiertos: shared layers + dedup COW/hardlink**
  - Void: Ollama layers una vez; HF detached; clone APFS de duplicados.
  - Integrar en `disk limits` / clean.
  - **Hecho:** `omega disk models` (Ollama/HF/LM Studio roots; SHA-256; dry-run
    por defecto; `--yes` aplica hardlink o `clonefile` en macOS). Hint en check
    `ollama.models`; test en `internal/agentdisk/dedup_test.go`.

- [x] **P1 — Hooks SessionStart / WorktreeRemove**
  - Void: avisar disco bajo; trim artifacts al cerrar worktree.
  - Empaquetar snippets Claude Code / Cursor / Codex.
  - **Hecho:** `docs/hooks/` (`session-start.sh`, `worktree-remove.sh`, README con
    ejemplo Claude Code). Solo aviso / `git worktree prune` textual; sin trim automático.

- [x] **P1 — Contrato JSON estable para agentes**
  - Schema versionado (`scan`, `plan`, `apply`, `restore`) documentado en
    AGENTS.md / MCP; tests de contrato.
  - **Hecho:** [`docs/AGENTS.md`](docs/AGENTS.md) + `internal/agentcontract`
    (envelope v1, `Wrap`/`Parse`, tests round-trip con `plan.Plan`). CLI
    `--json` sin cambio; envoltorio opcional para integraciones.

- [x] **P1 — Project graveyard**
  - Void: repos sin commit/edit en N días + remote/dirty/unpushed.
  - Extender `omega git`.
  - **Hecho:** `omega git graveyard --days 90 [--json]`; solo listado. Actividad = último commit + toques en `.git/index` (sin walk completo del árbol).

- [x] **P1 — Allowlist estricta de raíces de borrado**
  - disk-janitor: roots explícitos; denylist de home/system/credentials
    siempre gana.
  - **Hecho:** `cleaner.AllowedTrashRoot` usado por `omega disk tree`.

### 5.4 Cross-cutting de producto

- [x] **P1 — Paridad GUI macOS SwiftUI ↔ Win/Linux**
  - Deletes en ventana; Tools/Skills/Configure/Agents; firma Authenticode
  Windows; packaging `.msix` / `.appimage`/`.deb`.
  - Valorar GUI nativa Win (WinUI) a medio plazo vs Wails pulido.
  - **Hecho (parcial):** Wails ya expone Tools/Skills/Configure/Agents vía
    `guiapp`/`guirpc`. **Win/Linux:** treemap + mover a Papelera en ventana
    (Status → Disk treemap, RPC `DiskTree` / `DiskTreeTrash`, misma allowlist
    que `omega disk tree`). **Pendiente:** treemap en SwiftUI; menú bar/tray
    Win/Linux; Authenticode; empaquetado `.msix`/AppImage/`.deb` — ver
    [`packaging/README.md`](packaging/README.md).

- [x] **P1 — Linux distros inmutables y “diff”**
  - Documentar + steps para Fedora Atomic / Universal Blue / NixOS /
    SteamOS: qué puede omega y qué no; bootc/rpm-ostree.
  - **Hecho:** tabla en [`docs/manual/linux.md`](docs/manual/linux.md) (bootc,
    rpm-ostree, nix, MicroOS límites). Sin step `transactional-update` aún.

- [x] **P1 — `dev activate` en PowerShell / fish / nushell**
  - Hoy parcial (zsh/bash; imprime líneas en otros).
  - **Hecho:** `devtools.shellInit` + `RCFile`/`CanActivate` para fish, PowerShell
    y nushell (`env.nu`); Windows deja de vaciar Init. pyenv/rbenv en PS son comentario;
    fzf PS enlaza docs upstream.

- [x] **P1 — i18n completo de man page y denegaciones del agente**
  - Man siempre EN; strings de deny en
    [`internal/agent`](internal/agent) hardcode EN → claves i18n.
  - **Hecho (parcial):** man documentado EN en `cmd.man_long`; rutas
    authorize/unattended/upkeep/mac en `agent.deny.*` + `agent.upkeep.*` (5 idiomas).
    Quedan denegaciones puntuales (read_only notes, propose_actions, control chars).

- [x] **P1 — Actualizar [`docs/ROADMAP.md`](docs/ROADMAP.md)**
  - Está anclado en 0.13 y contradice Windows shipped; alinea o archiva.
  - **Hecho:** ROADMAP apunta a TODO.md y reconoce Win/Linux shipped.

---

## 6. Backlog: auditoría interna de código (P1–P3)

### 6.1 Arquitectura y deuda

- [x] **P1 — Extraer `internal/appapi` fuera del god-package `cli`**
  - Evidencia: `internal/cli` ~16k LOC; `guiapp` importa `cli`.
  - Hacer: API de Settings/Steps/Tools/Session sin Cobra; CLI y GUI como
    clientes.
  - **Hecho (parcial):** `internal/appapi` con Settings read/write; `guiapp`
    usa appapi para Settings; `cli` reexporta. Steps/Tools/Session siguen en cli.

- [x] **P1 — Factor común `full` / `magic` / `ultra`**
  - Evidencia: orquestadores grandes y solapados
    (`full.go` / `magic.go` / `ultra.go`).
  - Hacer: “run planner” + stages config; una sola política
    sudo/unattended/preflight.
  - **Hecho:** `pickStagesFrom` + `runSuite` (ultra/magic) +
    `prepareSuiteElevation` (sudo/UAC compartido). Unattended full sigue
    con su propio mensaje sin TTY.

- [x] **P1 — Tests de contrato `guiapp` / `guirpc`**
  - `guiapp` ~481 LOC sin tests; RPC con `_ = Encode` y parse errors
    silenciados ([`internal/guirpc/server.go`](internal/guirpc)).
  - Hacer: Start/Confirm/Password/Stop; errores de encode/parse visibles.
  - **Hecho:** `guirpc/server_test.go` (Start params, Confirm/Password/Stop,
    parse/encode errors); `encode()` devuelve error en respuestas; eventos fallidos
    en stderr.

- [x] **P1 — XCTest / tests UI mínimos para SwiftUI**
  - `macos/Sources/OmegaApp/*` ~1.5k LOC, 0 tests.
  - **Hecho (parcial):** `macos/Tests/OmegaKitTests/MonitorTests.swift`
    (umbrales de alerta de disco + título de menú); CI `swift test` en macOS
    ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)). Sin tests de
    vistas SwiftUI aún.

- [x] **P1 — CI: `go test -race`, golangci-lint, cover en safety/agent/sudo**
  - Hoy: `gofmt` + `go vet` + `go test ./...`
    ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)).
  - **Hecho (parcial):** job `go test -race` en safety/agent/sudo (Linux).
    Falta golangci-lint y cover upload.

- [x] **P1 — Ampliar corpus + fuzz safety PowerShell**
  - Unix clasificador >> Windows; bypass dialect-specific = riesgo en 1/3
    plataformas.
  - **Hecho:** `internal/safety/corpus.go` (Unix + PowerShell),
    `FuzzClassify` / `FuzzClassifyPowerShell` en `fuzz_test.go`.

- [x] **P1 — Tests del provider OpenCode**
  - [`internal/llm/opencode.go`](internal/llm/opencode.go) sin `*_test.go`.
  - **Hecho:** `opencode_test.go` (routing + SwitchModel).

- [x] **P1 — Observabilidad real: `--debug` / slog**
  - Flag reservado sin efecto ([`root.go`](internal/cli/root.go) ~492).
  - Hacer: niveles, correlación turn/tool/risk/approval en transcript.
  - Hecho: `internal/cli/log.go` implementa `initLogger()`, `Debugf()`,
    `Debugln()` con `slog`. El flag `--debug` activa logging debug → stderr
    vía `PersistentPreRunE` en root. Correlación turn/tool/risk es P1 fase 2.

- [x] **P2 — Subir ratio de tests en `assist`, `deepclean`, `aiagents`, `ui`, `macos`**
  - Ratios ~0.20–0.32 vs safety más alto.
  - **Hecho:** tests focalizados (`Human`, `Report.Totals`/`Find`, `shared`
    daemons, `stripANSI`, `slug` + combos builtin).

- [x] **P2 — Snapshots TUI de pilot / pulse / preflight**
  - Tras rediseño pilot (#67).
  - **Hecho:** `TestPilotSnapshots` / `TestPulseSnapshots` / `TestPreflightSnapshots`
    en [`internal/ui/snapshot_test.go`](internal/ui/snapshot_test.go); goldens en
    `testdata/pilot_*.snap`, `pulse_*.snap`, `preflight_*.snap` (anchos 60/80/120;
    reloj y frame fijados).

- [x] **P2 — Test de paridad WASM site vs `safety.Classify`**
  - Corpus fijo compartido.
  - **Hecho:** `internal/site/wasm_classify_test.go` ejecuta `classify.wasm`
    con Node sobre `safety.UnixCorpus` + `PowerShellCorpus`.

- [x] **P2 — Partir `review*_test.go` por dominio**
  - Onboarding de reviews más navegable.
  - **Hecho:** `safety` → `classify_{secrets,readonly,dangerous,windows}_test.go`;
    `cli/review2` → bootstrap/deterministic/quick_steps_hooks/cli_surface + helpers;
    renombres de dominio en agent/customsteps/gitops/macos/runner/cli scheduled.
    Fix: cleanup de `config.SetScheduled` tras `--scheduled` en tests CLI.

- [x] **P2 — `mustCombo` panic en init de hotkeys**
  - [`internal/macos/hotkeys.go`](internal/macos/hotkeys.go): error
    logueado + test de todos los combos.
  - **Hecho:** `mustCombo` ya loguea a stderr y devuelve `Combo{}`;
    `TestBuiltinHotkeyCombosParse` cubre `systemHotkeys` + `knownAppHotkeys`.

- [x] **P2 — Checklist de paridad Swift vs `app.js` Wails**
  - Misma nav/features; tokens de diseño.
  - **Hecho:** [`docs/manual/gui-parity.md`](docs/manual/gui-parity.md) (nav,
    gaps, tabla `guirpc`).

- [x] **P3 — Documentar “no `pkg/` / no API Go pública” o publicar SDK mínimo**
  - **Hecho:** nota en [`CONTRIBUTING.md`](CONTRIBUTING.md) + sección en
    [`docs/manual/development.md`](docs/manual/development.md); boundary =
    CLI/MCP/envelope, no library.
- [x] **P3 — Auditoría periódica de deps / tamaño del binario** (Charm stack)
  - **Hecho:** `make audit-binary` / [`scripts/binary_audit.sh`](scripts/binary_audit.sh);
    baseline ~37–39 MB y nota Charm en [`docs/manual/development.md`](docs/manual/development.md).
- [x] **P3 — Archivar análisis históricos** (`docs/analysis-*.md`) fuera del
  camino crítico
  - **Hecho:** movidos a [`docs/archive/`](docs/archive/) con README índice.

### 6.2 Seguridad de producto (código)

- [x] **P1 — Tick del plan ultra = aprobación también de AlwaysConfirm**
  - El pilot no puede preguntar; denegar AlwaysConfirm tras el tick dejaba
    0 acciones hechas (worktree remove, `omega git gc`, …).
  - **Hecho:** `Preapproved` cubre `always`; la revisión del plan (resumen
    high-risk) es la respuesta en vivo. Sin Preapproved, AlwaysConfirm sigue
    preguntando.

- [x] **P1 — Secret scrubbing + tests en paths GUI y JSON `--format`**
  - **Hecho:** `secrets.Scrub` en `writeJSON` y `guirpc.mustJSON`.
- [x] **P2 — Hash-chained audit log de mutaciones** (inspiración disk-janitor)
  - **Hecho:** `quarantine.AuditLog` (cadena SHA-256); `Move`/`Restore`/`Delete`; `ApplyPlan` registra `plan_apply`.
- [x] **P2 — Escapar nombres hostiles (ANSI/OSC/bidi/newlines) en TUI/JSON/MCP**
  - **Hecho:** paquete `display` (`SafeText`/`SafePath`); `writeJSON`, `guirpc`, MCP, TUI (transcript, plan review, tool labels).

---

## 7. Backlog: experiencia, distribución y go-to-market (P2–P3)

- [x] **P2 — Website: comparativa pública omega vs topgrade vs Mole vs Void**
  - Tabla honesta + GIFs de “step fails → fix”.
  - **Hecho:** [`compare.html`](https://lcajigasm.github.io/omega/compare.html) (5 idiomas);
    demo apunta al session player + `scripts/capture.sh` hasta clip dedicado.
- [x] **P2 — Benchmark reproducible**
  - Escenario CI: máquina sucia sintética; bytes liberados, tiempo,
    intervenciones humanas, fallos recuperados.
  - **Hecho:** `make benchmark` / [`scripts/benchmark_dirty.sh`](scripts/benchmark_dirty.sh)
    + [`docs/manual/benchmark.md`](docs/manual/benchmark.md). Fallos recuperados =
    reserva (0 en el harness sintético).
- [x] **P2 — Onboarding de 60 segundos en GUI**
  - Provider → analyze → quick; sin jerga de steps.
  - **Hecho:** tarjeta «primer minuto» en Wails (`#home-tour`) y SwiftUI `HomeView`:
    proveedor → mirar (`analyze`) → ordenar (`quick`). Se oculta al empezar o con «Ocultar».
- [x] **P2 — Telemetría opt-in anónima de crashes/features**
  - Solo con consentimiento; nunca prompts ni paths.
  - **Hecho:** `telemetry` en config (`off` por defecto). `omega telemetry on`
    escribe `telemetry.jsonl` local con nombre permitido, OS, arquitectura,
    versión y hora. Un panic registra solo `crash`, sin el texto.
- [x] **P2 — Firma Authenticode + notarización Win; SmartScreen history**
  - **Hecho:** el workflow de release firma `omega.exe` y `omega-gui.exe`
    con `osslsigncode` si existen `WINDOWS_CERT_PFX` y
    `WINDOWS_CERT_PASSWORD`. Sin secreto el zip sigue sin firmar.
    SmartScreen puede seguir avisando hasta que el binario firmado tenga
    reputación; la firma no borra ese historial. Documentado en
    `docs/manual/windows.md`.
- [x] **P2 — AppImage / deb / rpm además del tarball**
  - **Hecho (plantillas):** [`packaging/linux/`](packaging/linux/) (control `.deb` + spec RPM).
    AppImage sin receta (deps WebKit por distro). El tarball de release sigue siendo el install soportado.
- [x] **P2 — Docs: “omega para equipos”** (fleet: schedule + blueprint +
  JSON exit codes)
  - **Hecho:** outline [`docs/manual/teams.md`](docs/manual/teams.md).
- [x] **P2 — Plugin / skill oficial** “use omega MCP, never rm caches”
  para Claude/Cursor/Codex
  - **Hecho:** [`docs/skills/omega-mcp-caches/SKILL.md`](docs/skills/omega-mcp-caches/SKILL.md)
    (+ enlace en [`docs/AGENTS.md`](docs/AGENTS.md)).
- [x] **P3 — Demo interactiva web (WASM) más allá del clasificador**
  - **Hecho:** `omegaMatchStep` en `classify.wasm` nombra el paso del
    catálogo (`brew outdated` → `brew-outdated`) junto al riesgo. La página
    lo muestra bajo el veredicto.
- [x] **P3 — Traducir website y man a los 5 idiomas de la UI**
  - **Hecho:** el sitio (`site/i18n`, `make site`) ya está en en/es/fr/de/pt.
    El man sigue en inglés a propósito (`cmd.man_long`): una sola referencia.
- [x] **P3 — Programa de design partners** (power users Mole + topgrade)
  - **Hecho:** invitación en [`docs/manual/design-partners.md`](docs/manual/design-partners.md)
    (issues `partner:`; sin telemetría). El reclutamiento no es código.
- [x] **P3 — Changelog orientado a beneficios** en cada release
  - **Hecho:** plantilla [`docs/changelog-style.md`](docs/changelog-style.md).
- [x] **P3 — Página de seguridad** (threat model, qué MCP no puede hacer)
  - **Hecho:** [`security.html`](https://lcajigasm.github.io/omega/security.html) (5 idiomas).
- [x] **P3 — Compatibilidad Apple Intelligence / on-device** cuando el
  context window lo permita (hoy documentado como insuficiente)
  - **Hecho:** omega no llama a FoundationModels; ventana de 4 096 tokens.
    Nota en [`docs/manual/models.md`](docs/manual/models.md). On-device = Ollama / LM Studio / MLX.

---

## 8. Ideas de producto net-new (P2–P3) para distanciarse

- [x] **P2 — “Rescue mode”**: tras un update roto, snapshot + bisect del
  step culpable + rollback APFS/Btrfs/Restore Point automático opcional.
  - **Hecho:** `omega rescue` lee la transcripción y nombra el primer
    `run_step` con salida distinta de cero, y los que fallaron después.
    No vuelve a ejecutar el update. `--snapshot` crea el punto (APFS,
    Btrfs o Restore Point). Restaurar sigue siendo `omega rollback`:
    rescue no restaura solo.
- [x] **P2 — Cost & carbon budget** por run (tokens + estimación energética
  local models).
  - **Hecho:** `omega cost estimate --tokens N` y el informe de una run
    local muestran vatios-hora. Es una estimación (0,3 Wh por 1000 tokens
    de salida, 0,4 kg/kWh de red), no una medida del equipo.
- [x] **P2 — Policies de organización** (`omega policy`): deny rules
  compartidas, allowlist de steps, firma de blueprints.
  - **Hecho:** `~/.config/omega/policy.toml` con deny_substrings,
    allow_steps y firma HMAC o ed25519 del blueprint. `omega policy
    show|check`. Un comando denegado no llega al runner. La política no
    permite lo que safety ya bloquea. La clave no se versiona.
- [x] **P2 — Multi-machine**: export/bootstrap sync; “diff” entre dos
  blueprints.
  - **Hecho:** `omega export diff A B` (y `--json`). Compara paquetes,
    herramientas y ajustes (`skip_steps`, provider, idioma, aprobación).
    Ignora hostname, fecha y versión. El cuerpo de `custom.toml` no se
    copia: solo si está o no. `bootstrap` ya instalaba el otro lado.
- [x] **P2 — Watchdog de agentes zombie** en background (hoy `agents` es
  on-demand).
  - **Hecho:** `omega agents watch` lista sesiones idle y restos.
    `--every 5m` repite hasta que lo pares; sin `--every` mira una vez
    para un programador. No termina procesos: eso sigue en `agents idle`.
- [x] **P2 — Explicabilidad**: cada tick del plan cita evidencia (comando
  dry-run, tamaño, edad, ownership).
  - **Hecho:** cada mutación del plan lleva `evidence` (tamaño, edad,
    ownership; omitempty). `omega plan show` lo imprime.
- [x] **P3 — Marketplace de steps comunitarios** firmados (TOML + tests).
  - **Hecho:** HMAC-SHA256 de `id` y `command` (`omega steps sign` /
    `steps verify`). Si existe `~/.config/omega/steps.key`, un paso de
    `steps.d` sin firma válida no se carga. Sin esa clave, los pasos
    locales siguen igual. Omega no trae una clave.
- [x] **P3 — Modo “teaching”**: explica qué haría topgrade/Mole y por qué
  omega elige otra acción.
  - **Hecho:** `omega teaching` (y `teach`) imprime una tabla estática de
    brew, apt, trash, clean y docker frente a topgrade y Mole. Un id
    desconocido es un error. No hay red.
- [x] **P3 — Integración Time Machine / restic / borg** status en health.
  - **Hecho:** Time Machine ya estaba en el step `health` de macOS; restic y borg
    reportan versión o «not installed» (sin abrir el repositorio) en macOS y Linux.
- [x] **P3 — Perfiles**: laptop batería vs desk desk; CI runner vs dev
  workstation.
  - **Hecho:** `omega config set profile laptop|desk|ci|dev`. Laptop salta
    docker-images-all, docker y simulators y baja el timeout de 45m a 15m.
    CI salta trash y recycle-bin. Desk es el predeterminado. Dev no salta
    brew. El resto de skip_steps se conserva.

---

## 9. Orden de ataque recomendado (secuencias)

### Oleada A — Confianza (bloquea el claim “nº 1 seguro”)

1. P0 sudo `realSudo` / `sudoPath` + peer auth Windows — **hecho** (v0.46)
2. P0 quarantine / Trash-first / restore + plan digest — **hecho**
   (AuditLog cableado; `omega plan`/`apply`; Trash-first en disk/limits/
   uninstall/deepclean scratch+temp/privacy; gaps de steps PM y worktrees
   quedan como P1)
3. P0 honestidad `--offline` eliminado / `--debug`→slog — **hecho** (v0.46;
   correlación turn/tool sigue P1 fase 2)
4. P1 MCP danger-free + contrato JSON versionado — **parcial** (boundary
   documentada, sin purge/approve en MCP; falta schema versionado
   scan/plan/apply/restore en el contrato de agentes)

✅ Oleada A (1–3) cerrada en producto; el ítem 4 sigue en Oleada C / P1.  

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
