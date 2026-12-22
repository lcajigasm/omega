# Omega CLI en macOS

Implementación sobre `c6dd6dc`. Complementa [TODO.md](TODO.md). Las descripciones conservan el diagnóstico inicial. Hay cambios en las 31 tareas. Las 31 tareas están cerradas. Se verificaron 26 con el alcance original. En cuatro se descartó la validación con MDM real y en M13 se descartó exigir etiquetas traducidas. La [matriz de validación](#matriz-de-validación) distingue las pruebas ejecutadas de las exclusiones. La aplicación gráfica queda fuera.

**Decisiones de alcance** — La poda de permisos deriva a Ajustes las entradas por ruta, de sistema, administradas o ambiguas. DerivedData se mide y se excluye de la limpieza automática, incluso con Xcode cerrado. Las referencias de `--share` solo se correlacionan en una exportación. Ante un conflicto de gestores, el lote afectado se aplaza. Las fórmulas de Homebrew pueden continuar por separado.

## P0 · Permisos, cambios y recuperación

### Privacidad de macOS

Revisar [ResetPermission y PrunePermissions](internal/macos/permissions.go) y [los comandos que los invocan](internal/cli/mac.go).

- [x] **M01 · Evitar falsos positivos en TCC.** El restablecimiento ignora el error de `tccutil` y puede devolver éxito si la base es ilegible. El lote descarta el error de la lectura final y cuenta las filas ausentes como eliminadas. Separar confirmado, fallido y sin verificar. Simular denegación antes y después, base vacía y pérdida de acceso a mitad del lote. Ningún fallo de lectura debe incrementar el contador de eliminaciones.
- [x] **M02 · Limitar el alcance del restablecimiento.** Hay rutas que ejecutan SQL por servicio y cliente y reinician `tccd`. Usar por defecto el mecanismo del sistema y derivar a Ajustes si no permite actuar sobre el objetivo exacto. Probar con SQLite sintético dos destinos de Automatización del mismo cliente y las reglas de exclusión de entradas administradas. No afectar decisiones ajenas, modificar la base del sistema ni aconsejar desactivar SIP.
- [x] **M03 · Hacer que la vista previa corresponda al cambio.** La simulación rellena `Removed` y el comando interno `mac op` solo pasa `dryRun` a la poda. Separar candidatos de resultados, rechazar combinaciones incompatibles y revalidar la selección al aplicar. Probar con un binario reinstalado y con una unidad externa desmontada. Ninguna simulación debe escribir, reiniciar servicios ni pedir acceso nuevo.

### Diario y preferencias

Puntos de entrada en [mac.go](internal/cli/mac.go), [preference.go](internal/macos/preference.go) y [dock.go](internal/macos/dock.go).

- [x] **M04 · Recuperar cambios sin diario completo.** Hoy se imprime éxito antes de `Record` y se ignora el error de `MarkUndone`. Registrar la intención antes de modificar, verificar el estado final y conservar una operación pendiente si falla el diario. Probar disco lleno, interrupción y fallo al marcar una reversión. Un segundo intento debe reconocer lo ya aplicado.
- [x] **M05 · Ampliar la protección de deshacer.** Ya existe una comprobación de perfiles y huella para preferencias con dominio. Cubrir también elementos del Dock, atajos compuestos y servicios de inicio. Guardar valor, tipo y ausencia original. Cambiar otro elemento entre aplicar y deshacer debe conservarlo. Si cambia el propio objetivo o aparece un perfil, explicar el conflicto y omitirlo. Se excluye la instalación de un perfil MDM real.

### Programación

En [scheduler.go](internal/scheduler/scheduler.go) el reemplazo escribe el plist antes de descargar el trabajo anterior. Si falla la carga, elimina el fichero. La baja ignora el resultado de `bootout`.

- [x] **M06 · Reemplazar el LaunchAgent con recuperación.** Validar el nuevo plist en un temporal, conservar la definición y estado anteriores y restaurarlos si falla la activación. Extender [scheduler_test.go](internal/scheduler/scheduler_test.go) con una tarea previa activa, doble rechazo de `bootstrap` y fallo de verificación. Comprobar contenido, horario y estado cargado tras el intento.
- [x] **M07 · Verificar la baja.** Distinguir trabajo inexistente, dominio de sesión inaccesible y rechazo de descarga. Confirmar con `launchctl print` antes de declarar éxito. Probar la baja repetida y [uninstall](internal/cli/uninstall.go) con un trabajo aún activo. Conservar una vía de recuperación si sigue cargado.

## P1 · Diagnóstico que permita decidir

### Contrato común de los informes

[mac review](internal/cli/macreview.go) ofrece cuatro informes JSON. En [review.go](internal/macos/review.go), las consultas externas reducen los errores a `unknown`, y el inventario de activos descarta errores de lectura de directorios.

- [x] **M08 · Mostrar cobertura y errores por fuente.** Distinguir ausencia, permiso denegado, herramienta no instalada, salida inesperada y tiempo agotado. Mantener los datos válidos. Probar que una consulta fallida de actualizaciones y una consulta correcta sin novedades sean distinguibles en JSON y por código de salida documentado.
- [x] **M09 · Respetar cancelación y presupuesto.** El límite global de dos minutos convive con consultas de hasta 45 segundos y llamadas sin contexto explícito como `loadInventory`. Propagar el contexto hasta los procesos y recorridos. Interrumpir durante `codesign` y durante la carga de inicio. No lanzar más consultas y marcar la cobertura incompleta.
- [x] **M10 · Estabilizar JSON.** Hoy se mezclan campos Go exportados, mapas y listas. Definir esquema versionado, unidades, orden estable e identificadores independientes de la traducción. Mantener compatibilidad con consumidores actuales. Comparar dos ejecuciones con los mismos datos, listas vacías y distinto idioma.
- [x] **M11 · Dar una vista local unificada.** Ampliar `mac status` con un resumen sin IA de bloqueos, fuentes omitidas y siguiente comando. Reutilizar [mac access](internal/cli/macaccess.go) para identificar qué proceso necesita cada permiso. Probar Terminal, otra terminal y ejecución sin sesión interactiva. La consulta no debe abrir Ajustes ni solicitar permisos.

### Sistema, aplicaciones y gestores

Ya existen clasificación, aplazamientos y revisiones de solo lectura. Mantener esa separación en [el catálogo](internal/steps/mac_review.go). Estas tareas amplían MAC-01 a MAC-03.

- [x] **M12 · Explicar todos los aplazamientos.** El clasificador conserva un único motivo y usa un umbral fijo de 10 GiB. Mostrar por separado espacio medido, estimación disponible, corriente, gestión, autorización y reinicio. Probar batería baja, espacio desconocido y MDM simultáneos. No presentar el umbral como garantía de instalación.
- [x] **M13 · Robustecer el análisis de Software Update.** Actualmente se separa por `Label: ` y se presupone parche. Conservar etiquetas desconocidas sin recomendarlas. Probar capturas reales con configuración regional inglesa y española, versión ausente, herramientas de desarrollo y salto mayor. Verificar que la revisión nunca instala ni reinicia.
- [x] **M14 · Unificar el propietario de cada copia.** Cruzar [appupdate](internal/appupdate/) con el inventario de `mac apps` y los pasos de Homebrew y App Store. Incluir recibos de MacPorts cuando estén disponibles. Probar dos prefijos de Homebrew y dos copias con igual identificador. Mostrar ruta, arquitectura, gestor y conflicto sin ofrecer dos actualizaciones de la misma copia.
- [x] **M15 · Explicar bloqueos de aplicaciones externas.** Mostrar versión actual, candidata, canal, datos de firma disponibles y motivo del bloqueo en texto y JSON. Probar fuente inaccesible, incompatibilidad de sistema y beta más nueva. El canal estable debe seguir excluyendo betas y la revisión debe limitarse a informar.
- [x] **M16 · Evitar revisiones repetidas.** Tres pasos de desarrollo llaman a `omega mac review assets`. Compartir una captura por ejecución, filtrar por categoría y resolver el propio ejecutable de forma fiable. Probar los tres pasos con PATH mínimo y dos versiones instaladas. Contar una sola exploración y repetirla si cambia el inventario antes de actuar.

### Disco, Xcode y recuperación

Relacionar MAC-04 y MAC-05 con [los límites](internal/assist/tools.go), [las reglas de limpieza](internal/safety/ask.go), [los planes](internal/plan/) y [la cuarentena](internal/quarantine/).

- [x] **M17 · Unificar las protecciones de Xcode.** El informe marca todos los activos como protegidos, mientras otras rutas tratan DerivedData como regenerable. Definir por ruta qué se puede revisar, presupuestar y limpiar. Probar compilación por línea de comandos con Xcode cerrado, proyecto activo y ruta desconocida. Excluir archivos de distribución, símbolos, llaveros y datos activos en todos los flujos.
- [x] **M18 · Completar la atribución.** Incluir extensiones y grupos compartidos, distinguir firma ilegible de propietario ausente y asociar dispositivos con runtimes por identificador. Probar dos apps y una extensión del mismo grupo, simulador arrancado y Xcode ausente. No recomendar eliminación por falta de evidencia.
- [x] **M19 · Medir el ahorro físico.** Presentar tamaño lógico, bloques ocupados, espacio del contenedor y variación observada por separado. Probar clones APFS, enlaces duros, instantáneas y traslado a cuarentena dentro del volumen. No sumar dos veces el espacio compartido ni contabilizar un traslado como liberación comprobada.
- [x] **M20 · Proteger archivos remotos y volúmenes.** Probar iCloud sin descarga local, proveedor de archivos de terceros, volumen desmontado y enlace sustituido entre plan y ejecución. El análisis no debe descargar contenido. Invalidar la operación si cambia la identidad del volumen o el destino.
- [x] **M21 · Validar restauración nativa.** Probar nombres Unicode equivalentes, diferencias de mayúsculas, ACL, atributos extendidos y colisiones en APFS sensible e insensible a mayúsculas. Restaurar sin sobrescribir cambios posteriores. Si se pierde metadato, conservar la copia y comunicar qué falta.

### Salud y automatización

- [x] **M22 · Convertir la salud en acciones justificadas.** [Health](internal/macos/review.go) devuelve texto de batería, memoria y última copia con consejo fijo. Mostrar antigüedad y fuente, distinguir copia inaccesible, ausencia de destino y fallo. Con corriente y copia reciente, omitir consejos redundantes. Cubrir batería inexistente en un Mac de escritorio.
- [x] **M23 · Correlacionar persistencia e inicio.** Relacionar ítems de inicio, procesos y servicios por aplicación, etiqueta y dominio. Distinguir activo, habilitado y relanzamiento automático. Probar inventario parcial de Background Task Management, dos usuarios y gestión simulada. No sugerir desactivar un elemento de otro usuario.
- [x] **M24 · Comprobar paridad entre modos.** Ejecutar el mismo escenario con selección manual, `--no-ai`, agente, MCP y programación donde exista la operación. Comparar exclusiones, confirmaciones, permisos y resultados. Sin terminal, omitir acciones que requieran interacción y registrar el motivo sin esperar indefinidamente.
- [x] **M25 · Minimizar datos en informes compartidos.** Añadir exportación depurada que sustituya rutas de proyectos, nombres de copias, destinos y argumentos privados por identificadores locales consistentes. Probar con valores centinela en informes, historial, logs y contexto enviado al modelo. Mantener el detalle local bajo elección explícita.

## P2 · Uso diario y distribución

- [x] **M26 · Facilitar el acceso al historial.** `mac undo` limita el selector a 40 entradas. Permitir paginar, filtrar y previsualizar por identificador estable. Probar 45 entradas, dos títulos iguales y una operación ya revertida.
- [x] **M27 · Localizar la experiencia completa.** Llevar ayuda de `mac review`, motivos y consejos al [catálogo de idiomas](internal/i18n/). Probar español e inglés, terminal de 80 columnas, salida sin color y tuberías. Mantener estables las claves y códigos de máquina.
- [x] **M28 · Verificar actualización por Homebrew.** Instalar la versión previa en un entorno desechable, actualizar, retirar la versión antigua y comprobar ruta del CLI, completado de zsh y próxima tarea programada. Repetir en ambos prefijos. La desinstalación debe explicar qué ocurre con diarios y cuarentena.
- [x] **M29 · Documentar recorridos completos.** Ampliar [el manual](docs/manual/mac.md) con ejemplos de diagnóstico sin permisos, revisión sin IA, simulación, fallo parcial y recuperación. Contrastar comandos y opciones con la ayuda generada y validar los ejemplos JSON en CI.

## Cómo verificar y cerrar

- [x] **M30 · Automatizar regresiones.** Ampliar [CI](.github/workflows/ci.yml) con casos reproducibles de M01–M10. Usar HOME temporal, bases sintéticas y ejecutables simulados. Fallar si una prueba intenta modificar TCC, preferencias, servicios o datos reales.
- [x] **M31 · Mantener una matriz nativa.** Registrar versión y compilación de macOS, arquitectura, método de instalación, permisos, resultado y evidencia depurada. Cubrir Apple Silicon nativo, Rosetta e Intel en versiones compatibles, usuario estándar y administrador en entornos sin gestión. Registrar la exclusión de equipos gestionados. Separar pruebas de lectura de cambios en cuentas o máquinas desechables.

## Matriz de validación

Entornos de ejecución del 21 y 22 de diciembre de 2026. Se usaron directorios temporales para configuración, datos de prueba y restauraciones. Los ejemplos y la recuperación se describen en el [manual](docs/manual/mac.md). Los comandos de revisión de uso local pueden incluir datos privados. Para adjuntar resultados, usar `--report --share`.

| Entorno | Instalación, permisos y alcance | Evidencia |
|---|---|---|
| macOS 27.3 (26C62), Apple Silicon, arm64 | Compilación local, cuenta administradora sin MDM ni DEP. Sin conceder permisos ni cambiar TCC | Suite Go, vet, pruebas de carrera seleccionadas, CLI en español e inglés. La consulta real sin novedades produjo JSON válido, código 0, lista vacía y cobertura completa. |
| Mismo Mac, Rosetta x86_64 | Binarios de prueba amd64 ejecutados mediante `arch -x86_64` | Pasaron pruebas seleccionadas de macos, cli, scheduler, appupdate, macrun, macpath y quarantine. |
| Mismo Mac, Homebrew temporal | Binario de la etiqueta v0.50.0 y compilación local con versión de prueba. Dos versiones de fórmula locales | Instalación, actualización, retirada de la versión anterior, ejecución por enlace y sintaxis del completado de zsh correctas. |
| Mismo Mac, launchd y JXA | Trabajo de prueba con etiqueta única y `/usr/bin/true`. Escritura y reversión en un plist temporal | Alta, sustitución, recuperación real tras dos rechazos inyectados, doble baja y comprobación de preferencia no administrada correctas. |
| APFS y APFS sensible a mayúsculas | Dos imágenes temporales de 128 MiB | Restauración, ACL, atributos, equivalencia Unicode, colisiones y alteración de metadatos comprobadas. Imágenes desmontadas y retiradas. |
| macOS 15.8.3 (24H241), x86_64 | [Actions Intel](https://github.com/lcajigasm/omega/actions/runs/50981556533/job/157390635002), administrador sin MDM, /usr/local | Homebrew, horario, recuperación y desinstalación correctos. JXA falló con la ruta inicial y pasó [con un dominio único](https://github.com/lcajigasm/omega/actions/runs/50982153477/job/157392552969). |
| macOS 26.7.3 (25G342), arm64 | [Actions Apple Silicon](https://github.com/lcajigasm/omega/actions/runs/50981556533/job/157390634657), administrador sin MDM, /opt/homebrew | Homebrew, horario, recuperación y desinstalación correctos. JXA pasó [con un dominio único](https://github.com/lcajigasm/omega/actions/runs/50982153477/job/157392552918) tras el mismo fallo inicial. |
| OrbStack local, Linux aarch64 | Contenedor desechable de Go 1.27.4 en VM Linux, código de 7bcb4d9 | Pasaron 13 pruebas portables con SQLite de revisión, permisos, BTM y conflictos de gestores. Los resultados de launchd se verificaron en macOS. |
| macOS 26.7.3 (25G342), arm64, dos cuentas | [Actions](https://github.com/lcajigasm/omega/actions/runs/50984429490/job/157399962149), administrador y usuario estándar sin MDM, binario de pruebas Go | Pasó el paso de usuarios. Con BTM parcial, los UID 501 y 503 solo encontraron su propio LaunchAgent de prueba. La cuenta estándar se ejecutó con sudo -Hu sin abrir otra sesión gráfica. Pasó también la prueba simultánea de MacPorts y los dos Homebrew. |
| Gestión | Sin MDM de pruebas disponible | Validaciones con perfiles y políticas MDM reales descartadas. |

La [ejecución final de Actions](https://github.com/lcajigasm/omega/actions/runs/50984429490) de la rama `codex/macos-native-audit` (9258117) completó los tres trabajos con éxito. Las referencias a fallos iniciales documentan los reintentos. Homebrew advirtió de la falta de soporte oficial para Intel. La prueba utilizó binarios compilados en cada invitado y una fórmula local con el bloque de instalación del proyecto.

### Alcance de las pruebas MDM

Se descartaron las validaciones externas de M02, M05, M23 y M31. Los registros de [Intel](https://github.com/lcajigasm/omega/actions/runs/50984429490/job/157399961955) y [Apple Silicon](https://github.com/lcajigasm/omega/actions/runs/50984429490/job/157399962138) indican que ambos invitados carecían de inscripción DEP y MDM. El repositorio no tenía ejecutores propios ni se identificó un servicio de pruebas con los [certificados que exige Apple](https://support.apple.com/guide/deployment/configure-devices-to-work-with-apns-dep2de55389a/web). Se mantienen las protecciones y las pruebas sintéticas. Estos resultados no acreditan el comportamiento bajo gestión real.

### M13 · Idioma de Software Update

En [macOS 15.8.3](https://github.com/lcajigasm/omega/actions/runs/50984429490/job/157399961955) y [26.7.3](https://github.com/lcajigasm/omega/actions/runs/50984429490/job/157399962138), las tres ofertas de cada equipo fueron idénticas con las configuraciones en_US y es_ES. En macOS 27.3 con AppleLanguages en es-ES y LC_ALL en es_ES.UTF-8, `softwareupdate --list` ofreció macOS 27.3.1 con los campos `Label`, `Title`, `Version`, `Size`, `Recommended` y `Action` en inglés. Se descartó exigir una captura con campos traducidos. Se conserva la prueba sintética de compatibilidad con etiquetas en español.

### Evidencia por tarea

| Tareas | Pruebas que pasaron y límites |
|---|---|
| M01–M03 | [Permisos](internal/macos/permissions_test.go) con bases SQLite sintéticas, lectura denegada antes y después, cambios de decisión, ámbito ambiguo, ruta reinstalada y volumen ausente. [Opciones incompatibles](internal/cli/macundo_test.go). Se conservaron dos decisiones opuestas de AppleEvents para el mismo cliente sin llamar a tccutil. Se ejercitó el filtro SQL de policy_id y auth_reason con tres registros sintéticos. Las dos decisiones de Automatización se comprobaron en SQLite sintético. Se descartó la prueba en una cuenta gestionada. |
| M04–M05 | [Diario y conflictos](internal/macos/macos_test.go), [fallo ENOSPC inyectado y JXA](internal/macos/native_darwin_test.go) y [protección de preferencias](internal/macos/review_test.go). El diario bloquea la repetición ciega. La recuperación automática cubre Dock y launchd. Los demás pendientes requieren revisión manual. En un dominio temporal de preferencias se conservó otra clave y el tipo entero original, y se rechazó sobrescribir un cambio posterior del objetivo. En Actions se usó un identificador único de preferencias que se eliminó al terminar. Se descartó introducir un perfil MDM entre el cambio y su reversión. |
| M06–M07 | [Fallos de carga y descarga](internal/scheduler/launchagent_test.go), [ciclo nativo](internal/scheduler/native_darwin_test.go) y [autodesinstalación](internal/cli/distribution_test.go). El rechazo al dar de baja conserva la definición. |
| M08–M10 | [Fuentes y cancelación](internal/macos/review_sources_test.go), [salida parcial](internal/cli/macreview_test.go) y [esquema estable](internal/cli/mac_contract_test.go). Se interrumpieron procesos ficticios de inicio, firma y actualización. |
| M11–M13 | [Estado local](internal/cli/mac_contract_test.go) con titulares simulados y [clasificación](internal/macos/review_sources_test.go). M11 pasó en Terminal, Ghostty y sin TTY desde Codex. Las tres ejecuciones identificaron el proceso responsable, sugirieron `omega mac access --check` y terminaron con código 0 y stderr vacío. Para M13 se comprobó el aviso real por stderr. Tanto LC_ALL como el cambio de AppleLanguages y AppleLocale en los invitados desechables devolvieron inglés para ambas configuraciones. Se capturaron saltos reales de 15 a 26 y de 26 a 27 en Actions. La segunda oferta se reproduce en TestReviewTahoeListing. TestReviewSpanishLocaleListing reproduce la oferta local con un espacio no separable (U+00A0). El clasificador conserva la etiqueta original y reconoce el parche y su requisito de reinicio. |
| M14–M16 | [Canales, firma y origen](internal/appupdate/scan_test.go), [conflictos de gestores](internal/macrun/ownership_test.go) y [captura por ejecución](internal/macrun/review_test.go). Los tres pasos usan el proceso actual y descartan la captura tras otras órdenes. El inventario real distinguió 73 entradas Homebrew, 17 de App Store y dos copias arm64 del mismo identificador que exigían elección manual. La prueba conjunta usó dos Caskroom temporales y dos paquetes con ejecutables Mach-O. En [Actions](https://github.com/lcajigasm/omega/actions/runs/50984429490/job/157399962149), TestHostedManagers verificó dos instalaciones simultáneas de la misma aplicación en /opt/homebrew y /usr/local, el conflicto por copia y un recibo de MacPorts 2.12.7. Se corrigió la detección de nombres distintos entre el cask y la aplicación leyendo los enlaces del directorio de versión. |
| M17–M18 | [Presupuestos](internal/assist/assist_test.go), [rutas protegidas](internal/macpath/path_darwin_test.go) y [dos apps, extensión y simulador](internal/macos/review_sources_test.go). El inventario de firmas y simctl se ensayó con dobles. |
| M19–M21 | [Clones y enlaces](internal/cleaner/space_darwin_test.go), [planes](internal/plan/local_darwin_test.go) y [restauraciones nativas](internal/quarantine/restore_darwin_test.go). M19 contrastó `disk system-data --json` con diskutil. Se observó una instantánea de actualización en / y cero en Datos, sin atribuirles ahorro ni borrar instantáneas. M20 rechazó dos archivos reales de iCloud y Dropbox que mantuvieron identidad y SF_DATALESS. También rechazó un enlace sustituido, el desmontaje de una imagen APFS y la recreación de la misma ruta en otro volumen. La revisión de metadatos al restaurar cubre el objeto principal. |
| M22–M23 | [Salud y dominios](internal/macos/review_sources_test.go) y [usuarios](internal/macos/macos_test.go). Se probaron equipo sin batería, copia reciente, acceso denegado e inventario parcial. Se excluyó también un agente de otro UID en el inventario sintético. TestHostedUsers verificó además dos cuentas reales de Actions con BTM parcial. Se descartó el ensayo con un servicio impuesto por MDM. |
| M24–M25 | [Paridad y exportación](internal/cli/mac_contract_test.go), [agente](internal/agent/omega_test.go), [transcripción de prueba](internal/agent/review_darwin_test.go) y [registros del ejecutor](internal/macrun/review_test.go). Se usaron un modelo simulado y valores centinela. La depuración cubre los informes compartidos, no todos los archivos locales de Omega. |
| M26–M27 | [Paginación de 45 entradas](internal/cli/macundo_test.go), [idiomas, ancho y salida sin color](internal/cli/mac_contract_test.go) y [catálogos](internal/i18n/i18n_test.go). |
| M28 | [Prueba de Homebrew](scripts/mac_brew_upgrade.py) y [enlaces y horario](internal/scheduler/launchagent_test.go). Se instaló y actualizó con Homebrew en réplicas temporales de opt/homebrew (arm64) y usr/local (CLI amd64 con Rosetta). Pasaron limpieza del keg anterior, enlace y zsh. En [Actions](https://github.com/lcajigasm/omega/actions/runs/50981556533) se repitió con ambos prefijos estándar y launchd real. El CLI de v0.50.0 programó una tarea diaria seis horas más tarde. Tras actualizar y retirar la versión anterior se verificaron la ruta en el plist, el instante exacto en JSON y la baja. También pasó TestSelfUninstallPreservesRecovery. |
| M29–M31 | [Ejemplos del manual](internal/cli/mac_contract_test.go), [regresiones aisladas](scripts/mac_regressions.sh) y [CI](.github/workflows/ci.yml). Se ejecutó el script localmente. Se descartó la combinación con gestión real en M31. Los ejecutores alojados verifican la arquitectura del invitado. Se ejecutó el [flujo nativo](.github/workflows/mac-native.yml) en una rama de pruebas. |

### Reproducción

```sh
go vet ./...
go test -count=1 ./...
scripts/mac_regressions.sh
```

En una sesión gráfica de pruebas de macOS, la primera orden registra y retira un LaunchAgent temporal, prueba preferencias aisladas y monta y desmonta una imagen APFS. La segunda requiere archivos regulares sin descargar en iCloud Drive y Dropbox. Examina metadatos sin incluir nombres en los resultados. Las dos últimas usan copias locales de Homebrew y binarios de cada arquitectura.

```sh
OMEGA_NATIVE_FIXTURES=1 go test -count=1 ./internal/scheduler ./internal/macos ./internal/plan -run '^TestNative(Fixture|Unmount)'
OMEGA_NATIVE_CLOUD=1 go test -count=1 ./internal/plan -run '^TestNativeCloudPlaceholders$'
python3 scripts/mac_brew_upgrade.py /ruta/anterior-arm64 /ruta/actual-arm64 --layout opt/homebrew
python3 scripts/mac_brew_upgrade.py /ruta/anterior-amd64 /ruta/actual-amd64 --layout usr/local
```
