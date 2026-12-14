# Omega CLI · Hoja de ruta de mantenimiento multiplataforma

Revisión del 14 de diciembre de 2026 sobre `9edce6c`. Alcance desde la instalación hasta la recuperación tras un fallo, tanto en terminal como en tareas programadas y MCP. Quedan fuera las interfaces gráficas.

**Objetivo** — En una máquina desconocida, poder averiguar qué necesita atención sin configurar un modelo, elegir cambios concretos, comprobar el resultado y saber qué se puede deshacer. Una ejecución sin supervisión debe respetar las mismas decisiones.

Ya existen el catálogo de pasos, `--no-ai`, políticas de riesgo, planes de archivos con huella, cuarentena con diario, `restore`, programación nativa y CI en tres sistemas. Las tareas siguientes amplían esas garantías.

**Progreso (14 dic 2026)** — Subagentes Claude cerrados. Hechas: SEG-01/03/04/05/07, CLI-04/05/06/07/09, MAC-02/03/04, MAN-02/04/06/07, LIN-01..07/09, MOT-06/08 (`--no-ai`), WIN-06/07 (código), DIS-02..05. PARTIAL: SEG-02/06/08, MOT-01..05/07, CLI-01..03/08, MAC-01/05/06, MAN-01/03/05, LIN-08, WIN-01..05, DIS-01/06, QA-*. Site regenerada.

## 1. Orden de entrega

| Hito | Resultado que desbloquea | Criterio para avanzar |
|---|---|---|
| P0 · Confianza | Consultar sin aceptar condiciones, distinguir fallos y evitar pérdidas | Cada caso de §2 tiene una prueba de regresión y pasa en su plataforma |
| P1 · Ejecución | Una decisión verificable por acción, con o sin IA | §3 y §4 pasan con interrupciones, falta de permisos y cambios de inventario |
| P1 · Cobertura | Mantenimiento nativo en los sistemas prioritarios | §5–§8 y matriz de §10 por plataforma, con límites publicados |
| P2 · Distribución y profundidad | Instalación mantenible, diagnóstico avanzado y más entornos | §9 y pruebas de actualización desde la versión anterior |

Empezar por SEG-01 a SEG-06 en paralelo con las pruebas de §10. Incorporar cada gestor al motor de §3 por separado. Mantener el modo de diagnóstico cuando falte una capacidad de escritura. Cada casilla se cierra con evidencia de §10.

## 2. P0 · Corregir resultados engañosos y acciones irreversibles

Puntos de partida en [catálogo](internal/steps/steps.go), [ejecución determinista](internal/cli/deterministic.go), [quick](internal/cli/quick.go) y [manual Linux](docs/manual/linux.md).

- [x] **SEG-01 · Papelera fuera de la limpieza rápida por defecto.** `omega trash` con confirmación tipada; `policy.TrashStep`; rutinas/agente/MCP no vacían por defecto (`routine_matrix_test`, `boundaries_test`).
- [ ] **SEG-02 · Consentimiento en Windows.** Consultas sin `--accept-*`/`AcceptEula` (PARTIAL: falta consentimiento explícito en instalación con origen/licencias).
- [x] **SEG-03 · Códigos de salida reales.** `dnfQuery`/`pacmanQuery` + `TestLinuxExitCodes`, Scoop/snap fail-fast.
- [x] **SEG-04 · Windows Update parcial.** Por UpdateID/HRESULT/reboot; `TestWindowsPartialDownload` (CI Windows).
- [x] **SEG-05 · Raíz inmutable.** `hostManager`/`linuxPolicy`; `TestLinuxRootPolicy` (MicroOS, Atomic, SteamOS).
- [ ] **SEG-06 · Firmware y reinicios.** El paso `firmware` usa `-y --no-reboot-check` y el manual lo da por externo. Separar consulta, descarga y aplicación. Exigir selección de dispositivo, energía suficiente y confirmación propia. Si se desconoce un requisito, dejar pendiente. Verificar que ningún flujo general instala firmware o reinicia sin permiso.
- [x] **SEG-07 · Revisar retiradas y scripts de terceros.** Preview estricto (`removal_review.go`); kernel/provider/formato desconocido detienen; comando manual con nombres explícitos.
- [ ] **SEG-08 · Purgas acotadas.** Sustituir los glob de macOS y recorridos indiscriminados de Trash en Linux por operaciones por elemento. Respetar XDG, archivos ocultos, metadatos asociados y límites de volumen. En Windows incluir temporales bloqueados en el balance. Probar enlaces, puntos de montaje y una papelera modificada entre vista previa y ejecución.

## 3. P1 · Un motor para todas las entradas

Extender [steps](internal/steps), [plan](internal/plan), [policy](internal/policy), [runner](internal/runner) y [quarantine](internal/quarantine). Conservar la lectura de planes anteriores o rechazarlos con instrucciones claras antes de escribir.

- [ ] **MOT-01 · Inventario explicable.** Registrar sistema, versión, arquitectura, sesión, privilegios, gestor propietario, versión y origen del ejecutable. Ampliar `steps --json` con motivos estables como ausente, incompatible, administrado o bloqueado. `doctor` debe explicar cómo resolver cada caso sin instalar nada.
- [ ] **MOT-02 · Acciones tipadas.** Separar detección, propuesta, aplicación y verificación. Declarar recursos afectados, red, elevación, riesgo, reversibilidad, dependencias y tiempo máximo. Preferir ejecutable y argumentos separados. Reservar shell para pasos que lo necesiten. Probar rutas con espacios, Unicode y metacaracteres.
- [ ] **MOT-03 · Plan integral.** Extender `plan show/check/apply` a paquetes, servicios y configuración. Fijar destino, versión, origen, política efectiva y caducidad. Revalidar justo antes de aplicar. Un paquete nuevo, un repositorio distinto o una política más restrictiva invalidan la autorización afectada.
- [ ] **MOT-04 · Una sola decisión de riesgo.** Cruzar `quick`, `full`, `ultra`, `steps run`, `fix`, pasos personalizados, agente, MCP y programación con denegación, preaprobación, confirmación obligatoria y ausencia de TTY. Una denegación prevalece y el modelo nunca concede permisos. Mostrar qué regla decidió.
- [ ] **MOT-05 · Exclusión y orden.** Bloquear por recurso entre procesos de Omega, respetar bloqueos nativos y detectar gestores solapados, incluido topgrade. Paralelizar solo consultas independientes con límite de carga. Dos sesiones simultáneas deben producir una única actualización y un motivo visible para la otra.
- [x] **MOT-06 · Interrupción recuperable.** Journal en `StateDir/actions`, halt tras cancel/timeout, reconcile dpkg/pacman/brew/Windows; tests con dpkg e instalador PowerShell. Falta: cablear `omega custom` standalone.
- [ ] **MOT-07 · Recuperación honesta.** Identificar antes de confirmar si se puede restaurar, revertir con el gestor, recuperar desde copia o solo mitigar. Vincular historial, diario y `restore` por ejecución. Probar destino ocupado, volumen ausente, disco lleno y permisos perdidos. Conservar evidencia de cualquier elemento sin recuperar.
- [x] **MOT-08 · Resultado verificable.** Status/verified/settled/outcomes en el informe; reconsulta `-outdated` y espacio libre; no repetir en 12h. Falta: verificación para gestores sin lista `-outdated` (npm/flatpak/…).

## 4. P1 · Terminal, automatización y privacidad

- [ ] **CLI-01 · Primera sesión.** Ofrecer en la raíz una ruta corta a diagnóstico local, mantenimiento rápido y revisión completa. Explicar las diferencias entre `analyze`, `quick`, `full` y `ultra` con ejemplos. Probar desde HOME vacío, sin clave ni modelo, con una salida útil desde la primera orden.
- [ ] **CLI-02 · Separar IA y red.** Indicar qué consultas contactan con terceros, refrescan índices o escriben cachés. Crear un perfil estrictamente local con lista positiva de sondas. Con red bloqueada debe terminar sin intentos de conexión, marcar datos antiguos y distinguir «sin información» de «al día».
- [ ] **CLI-03 · Selección accesible.** Filtrar por riesgo, origen, espacio y reinicio. Mostrar cambios al editar la selección, tiempo estimado y acción siguiente. Comprobar navegación solo con teclado, lector de pantalla, terminal de 40 columnas, SSH, salida redirigida, sin color y los cinco idiomas.
- [x] **CLI-04 · Contrato para scripts.** `schema.go` + `docs/schemas/{report,plan,history}.v1.json`; `restore --json`/`exit 64` intactos; sección en reference.md. Falta: schema de events y ejecución real jq/PowerShell (solo documentados).
- [x] **CLI-05 · Recuentos fiables.** Parsers por gestor en `outdated.go`; `outdated_unknown`; `--fail-on-outdated` también ante desconocido.
- [x] **CLI-06 · Configuración diagnosticable.** `config explain/profiles/migrate`; `TestExplainAndMigrate`, rechazo de claves desconocidas.
- [x] **CLI-07 · Programación fiable.** Admission + DST/batería/aplazamiento de elevación; `TestClaimSimultaneousAndReplay`, `TestScheduleDefersElevation`.
- [ ] **CLI-08 · Privacidad comprobable.** Mostrar antes del envío qué datos salen hacia modelos, telemetría o soporte. Aplicar la misma redacción a prompts, MCP, informes, logs y errores. Inyectar secretos ficticios, rutas personales y URLs autenticadas y comprobar que no aparecen en ninguna exportación. Añadir retención y borrado verificables.
- [x] **CLI-09 · IA opcional y acotada.** `llm.ToolData` + `untrusted_test.go` (inyección, outage, sin ampliar permisos). Falta: comparar agente vs `--no-ai` sobre el mismo plan.

## 5. P1 · macOS

- [ ] **MAC-01 · Actualizaciones del sistema.** Desglosar `softwareupdate --install --all` en parches, saltos de versión y herramientas de desarrollo. Comprobar espacio APFS, alimentación, restricciones MDM y autorización del propietario. Probar un parche permitido junto a una versión mayor aplazada sin iniciar un reinicio.
- [x] **MAC-02 · Propietario de cada aplicación.** Ownership multi-origen, Caskroom por prefijo (Intel/ARM), Rosetta, `choose manually` + candidatos. Limitación: MacPorts solo por ruta `/Applications/MacPorts/`.
- [x] **MAC-03 · Aplicaciones externas.** Canal, firma, identidad, OS mínimo y `blockReason`; `TestChannelsAndBlocks`.
- [x] **MAC-04 · Espacio APFS.** Contenedor APFS, purgable, TCC e iCloud; `TestAPFSAndRestrictedBuckets`.
- [ ] **MAC-05 · Xcode y restos de apps.** Asociar DerivedData, runtimes, simuladores, contenedores y grupos compartidos a proyectos o apps. Proteger archivos de distribución, símbolos, llaveros y datos de simuladores activos. Probar dos apps del mismo proveedor que comparten un grupo.
- [ ] **MAC-06 · Salud y ajustes.** Vincular ítems de inicio, procesos persistentes, batería, copias recientes y presión de memoria con evidencia y acciones reversibles. Guardar el valor anterior de cada preferencia, respetar perfiles administrados y comprobar que deshacer conserva cambios posteriores del usuario.

## 6. P1 · Linux por familia

Usar `ID`, `ID_LIKE`, variante, raíz, entorno y gestor efectivo. La presencia de un binario por sí sola resulta insuficiente. Probar cada fila con actualización disponible, equipo al día y un error real del gestor.

| Tarea | Familia prioritaria | Estado |
|---|---|---|
| LIN-01 | Debian, Ubuntu LTS, Mint, Pop!_OS | DONE — apt preflight, holds, índices, phased; comando `apt` corregido |
| LIN-02 | Fedora, RHEL, Rocky, AlmaLinux | DONE — DNF 4/5, exclusiones, kernel instalado vs arrancado |
| LIN-03 | Arch, EndeavourOS, Manjaro | DONE — un flujo pacman; AUR solo preview; news/pacnew |
| LIN-04 | openSUSE Leap, Tumbleweed, Slowroll | DONE — update vs dup; dry-run sin vendor change; MicroOS → transactional |
| LIN-05 | Fedora Atomic, Universal Blue, MicroOS, SteamOS | DONE — host convencional bloqueado; deployment + rollback documentado |
| LIN-06 | Alpine, Void, Gentoo, NixOS | DONE — pasos separados; “Partial support” hasta §10 |

- [x] **LIN-07 · Aplicaciones aisladas.** Flatpak user/system sin mezclar ámbitos; snap con revisión recuperable y espacio.
- [ ] **LIN-08 · Servidores y sesiones mínimas.** PARTIAL: health/SSH/`sudo -n` OK; el scheduler aún no degrada por OpenRC/runit.
- [x] **LIN-09 · Salud del sistema.** Preflight inodos/boot/ro (sin falso positivo btrfs); orden de intervención; journal-vacuum conserva errores.

## 7. P1 · Windows

- [ ] **WIN-01 · Compatibilidad.** PARTIAL: `qa_windows.ps1` + matriz PS 5.1/7 en CI (Unicode/long-path/UNC). Falta evidencia nativa y Terminal vs consola.
- [ ] **WIN-02 · Elevación mínima.** PARTIAL: solo `component-store` pide UAC; `windows-repair` exige terminal elevado.
- [ ] **WIN-03 · Windows Update administrado.** PARTIAL: WSUS/pausas/horas activas en el check; verificación post-reinicio sigue manual.
- [ ] **WIN-04 · WinGet, Scoop, Chocolatey y Store.** PARTIAL: paso `windows-packages` (duplicados/pins/fuentes); no elige propietario.
- [ ] **WIN-05 · Almacenamiento.** PARTIAL: test de límites (no WinSxS/Installer); junctions/OneDrive sin evidencia nativa.
- [x] **WIN-06 · Salud y reparación.** `windows-integrity` (check) vs `windows-repair` (DISM+SFC, logs en LocalAppData); evidencia nativa pendiente en CI.
- [x] **WIN-07 · WSL.** `wsl-status` con UTF-8 y `--version`; sin compactar/detener/entrar.

## 8. P1 · Mantenimiento cotidiano común

- [ ] **MAN-01 · Disco y limpieza.** PARTIAL: `cleaner.Meter` por volumen (lógico/asignado/recuperable/liberado, sin doble conteo ni clones). Falta cablear a planes y rutas de borrado del CLI.
- [x] **MAN-02 · Rescate con poco espacio.** Modos `report`/`diagnostic`/`applied`; degradación si el diario no escribe; prueba Darwin con volumen casi lleno.
- [ ] **MAN-03 · Desarrollo.** PARTIAL: lectores de versión por ecosistema (Node/Go/Rust/Python/Java/.NET). Falta enlazar cachés globales y rebuild más allá de Go.
- [x] **MAN-04 · Contenedores.** Campo `engine`, volúmenes nunca “safe”, capas, rechazo remoto; test de volumen de BD en contenedor detenido.
- [ ] **MAN-05 · Git y agentes.** PARTIAL: reflink/sellado en dedup Linux, `RestoreDB` con integridad. Falta CLI de restore y ejecución real en Linux.
- [x] **MAN-06 · Diagnóstico accionable.** `Validate`/`Correlate`/`Active`; proxy aún solo por variables de entorno.
- [x] **MAN-07 · Optimización medible.** `Report.Validate` exige baseline/beneficio/coste/undo; `omega optimize` lo aplica.

## 9. P2 · Distribución y operación a largo plazo

- [ ] **DIS-01 · Instalación nativa.** PARTIAL: job release instala/ejecuta/desinstala deb+rpm amd64; arm64 solo metadatos.
- [x] **DIS-02 · Procedencia.** `omega_install.py` (attestation, SHA-256, arch); SBOM en release; README corregido.
- [x] **DIS-03 · Ciclo de vida.** Delegación a gestores + rollback; `test_delegate_update`, `TestSelfUninstallPreservesRecovery`.
- [x] **DIS-04 · Historial local.** `history_compare.go` (crecimiento, anónimo, rotación); tests asociados.
- [x] **DIS-05 · Extensibilidad.** Contrato firmado/revocable en `customsteps`; `TestContractTrust`.
- [ ] **DIS-06 · Documentación sincronizada.** Generar referencia, completado, páginas man y matriz de capacidades desde Cobra y el catálogo. Detectar en CI ejemplos obsoletos y discrepancias como apk y firmware en el manual Linux. Mantener guías específicas para migración, rescate y uso sin IA.

## 10. Cómo demostrar que está listo

Una fila de cobertura se marca como verificada solo con versión, arquitectura, fecha, entorno, resultado y evidencia reproducible. Publicar por separado diagnóstico, aplicación y recuperación. Para comprobar hardware, elevación y reinicios hacen falta entornos que reproduzcan esas condiciones.

- [ ] **QA-01 · Pruebas por cambio.** PARTIAL: doble WinGet en `qa_windows.ps1` (códigos 0/3010/17, sin `--accept`); CI-only.
- [ ] **QA-02 · Matriz periódica.** Probar macOS actual y dos versiones previas donde haya soporte, Apple Silicon e Intel cuando proceda, filas LIN-01 a LIN-06 y WIN-01. Usar contenedores para parsers y paquetes, máquinas virtuales desechables para servicios y reinicios y equipos físicos para energía, firmware y permisos específicos. Registrar huecos por arquitectura.
- [ ] **QA-03 · Ensayo de extremo a extremo.** Instalar desde cero, diagnosticar sin clave, simular, rechazar un cambio, aplicar otro, interrumpir, reanudar, verificar, restaurar y repetir. Comparar archivos testigo, permisos y versiones antes y después. Exigir cero cambios fuera del alcance aprobado y cero éxitos falsos.
- [ ] **QA-04 · Fallos inducidos.** PARTIAL: `qa_fixture.py` incluye proceso hijo en segundo plano; resto de fallos reales aún limitado.
- [ ] **QA-05 · Rendimiento.** Ampliar [benchmark](docs/manual/benchmark.md) con árboles de 10 mil y un millón de entradas, cachés frías y calientes y un fallo recuperable. Medir p50/p95, memoria máxima, bytes recorridos, intervenciones reales y recuperación. Fijar referencia por máquina y revisar regresiones superiores al 15 % en tres tandas comparables.
- [ ] **QA-06 · Comparativa reproducible.** Comparar limpieza y recuperación con Mole en Mac, cobertura de gestores con topgrade y mantenimiento de agentes con Void donde sean compatibles. Usar imágenes iniciales idénticas, versiones fijadas y los mismos permisos. Publicar ahorro neto tras reconstrucción, tiempo, preguntas, errores y datos preservados. Señalar funciones no comparables y publicar también los resultados desfavorables.

**Cierre de cada tarea** — Adjuntar prueba automatizada o protocolo reproducible, salida esperada y observada, plataformas afectadas, cambios de ayuda y compatibilidad. Si la acción modifica datos, incluir un caso de rechazo, uno de fallo parcial y evidencia de recuperación o aviso previo de irreversibilidad.
