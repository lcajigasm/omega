package i18n

// Messages of omega dev, the privacy and apps sections of omega mac, the
// session panel and the home screen. Same order as messages: en, es, fr, de, pt.
var devMessages = map[string][]string{
	// ---- omega --help: command groups and the way to ask ----
	"help.g.run":      {"Maintenance:", "Mantenimiento:", "Maintenance :", "Wartung:", "Manutenção:"},
	"help.g.tools":    {"Your apps, tools and AI agents:", "Tus apps, herramientas y agentes de IA:", "Vos apps, outils et agents d'IA :", "Deine Apps, Werkzeuge und KI-Agenten:", "As tuas apps, ferramentas e agentes de IA:"},
	"help.g.system":   {"Disk, network and security:", "Disco, red y seguridad:", "Disque, réseau et sécurité :", "Festplatte, Netzwerk und Sicherheit:", "Disco, rede e segurança:"},
	"help.g.setup":    {"Setup and history:", "Configuración e historial:", "Configuration et historique :", "Einrichtung und Verlauf:", "Configuração e histórico:"},
	"help.g.help":     {"Help:", "Ayuda:", "Aide :", "Hilfe:", "Ajuda:"},
	"cmd.assist":      {"Configuration assistants for Claude, Docker, Cursor…", "Asistentes de configuración: Claude, Docker, Cursor…", "Assistants de configuration : Claude, Docker, Cursor…", "Konfigurationsassistenten: Claude, Docker, Cursor…", "Assistentes de configuração: Claude, Docker, Cursor…"},
	"cmd.disk_limits": {"Limit the disk AI apps and dev tools may take", "Limitar el disco que ocupan apps de IA y herramientas", "Limiter le disque des apps d'IA et outils de dev", "Plattenplatz von KI-Apps und Dev-Tools begrenzen", "Limitar o disco das apps de IA e ferramentas de dev"},
	"cmd.docs":        {"Read, search or ask omega's manual", "Leer, buscar o preguntar al manual de omega", "Lire, chercher ou interroger le manuel d'omega", "omegas Handbuch lesen, durchsuchen oder fragen", "Ler, pesquisar ou perguntar ao manual do omega"},
	"cmd.mcp":         {"Run omega as an MCP server for AI agents", "Ejecutar omega como servidor MCP para agentes de IA", "Lancer omega en serveur MCP pour les agents d'IA", "omega als MCP-Server für KI-Agenten starten", "Executar o omega como servidor MCP para agentes"},
	"help.ask": {
		"Not sure which command? Ask in your own words: omega docs ask \"how do I limit Docker's disk?\"\nThe manual, offline: omega docs search <words> · Every command and option: omega man",
		"¿No sabes qué comando usar? Pregunta con tus palabras: omega docs ask \"¿cómo limito el disco de Docker?\"\nEl manual, sin conexión: omega docs search <palabras> · Todos los comandos y opciones: omega man",
		"Vous ne savez pas quelle commande ? Demandez avec vos mots : omega docs ask \"comment limiter le disque de Docker ?\"\nLe manuel, hors ligne : omega docs search <mots> · Toutes les commandes et options : omega man",
		"Unsicher, welcher Befehl? Frag in deinen Worten: omega docs ask \"Wie begrenze ich Dockers Speicher?\"\nDas Handbuch, offline: omega docs search <Wörter> · Alle Befehle und Optionen: omega man",
		"Não sabes que comando usar? Pergunta com as tuas palavras: omega docs ask \"como limito o disco do Docker?\"\nO manual, sem ligação: omega docs search <palavras> · Todos os comandos e opções: omega man",
	},
	// ---- omega mac permissions / apps ----
	"cmd.mac_permissions": {"Remove permissions left by apps that are gone", "Quitar permisos de apps que ya no existen", "Retirer les autorisations d'apps disparues", "Berechtigungen verschwundener Apps entfernen", "Remover permissões de apps que já não existem"},
	"cmd.mac_apps":        {"Unused apps, Intel-only apps and leftovers", "Apps sin usar, apps solo Intel y restos", "Apps inutilisées, apps Intel et restes", "Ungenutzte Apps, reine Intel-Apps und Reste", "Apps sem uso, apps só Intel e restos"},
	"mac.no_tcc": {
		"Your privacy database could not be read: only system-wide permissions are listed. Give your terminal Full Disk Access (System Settings → Privacy & Security → Full Disk Access) to see the rest.",
		"No se ha podido leer tu base de datos de privacidad: solo se listan los permisos de todo el sistema. Da Acceso total al disco a tu terminal (Ajustes del Sistema → Privacidad y seguridad → Acceso total al disco) para ver el resto.",
		"Votre base de confidentialité n'a pas pu être lue : seules les autorisations système sont listées. Donnez l'accès complet au disque à votre terminal (Réglages Système → Confidentialité et sécurité → Accès complet au disque) pour voir le reste.",
		"Deine Datenschutz-Datenbank konnte nicht gelesen werden: Nur systemweite Berechtigungen werden angezeigt. Gib deinem Terminal Festplattenvollzugriff (Systemeinstellungen → Datenschutz & Sicherheit → Festplattenvollzugriff), um den Rest zu sehen.",
		"Não foi possível ler a tua base de dados de privacidade: só aparecem as permissões de todo o sistema. Dá Acesso total ao disco ao teu terminal (Definições do Sistema → Privacidade e segurança → Acesso total ao disco) para ver o resto.",
	},
	"mac.h.permissions": {"PRIVACY PERMISSIONS", "PERMISOS DE PRIVACIDAD", "AUTORISATIONS DE CONFIDENTIALITÉ", "DATENSCHUTZ-BERECHTIGUNGEN", "PERMISSÕES DE PRIVACIDADE"},
	"mac.h.apps":        {"APPS TO REVIEW", "APPS PARA REVISAR", "APPS À PASSER EN REVUE", "APPS ZUM PRÜFEN", "APPS PARA REVER"},
	"mac.h.leftovers":   {"LEFTOVERS OF REMOVED APPS", "RESTOS DE APPS ELIMINADAS", "RESTES D'APPS SUPPRIMÉES", "RESTE ENTFERNTER APPS", "RESTOS DE APPS REMOVIDAS"},
	"mac.perm_summary": {
		"%d entries, %d left over",
		"%d entradas, %d sobran",
		"%d entrées, %d en trop",
		"%d Einträge, %d davon übrig geblieben",
		"%d entradas, %d a mais",
	},
	"mac.perm_gone":       {"the binary no longer exists", "el binario ya no existe", "le binaire n'existe plus", "Programm existiert nicht mehr", "o binário já não existe"},
	"mac.perm_older":      {"a newer version has it too", "una versión más nueva también lo tiene", "une version plus récente l'a aussi", "eine neuere Version hat es auch", "uma versão mais recente também o tem"},
	"mac.perm_denied_dup": {"denied duplicate entry", "entrada duplicada denegada", "entrée dupliquée refusée", "abgelehnter Duplikateintrag", "entrada duplicada negada"},
	"mac.intel":           {"Intel only (Rosetta)", "solo Intel (Rosetta)", "Intel uniquement (Rosetta)", "nur Intel (Rosetta)", "só Intel (Rosetta)"},
	"mac.pick.permissions": {
		"Which privacy entries should be removed?",
		"¿Qué entradas de privacidad se quitan?",
		"Quelles entrées de confidentialité retirer ?",
		"Welche Datenschutz-Einträge sollen entfernt werden?",
		"Que entradas de privacidade se removem?",
	},
	"mac.pick.apps": {
		"What should go to the Trash?",
		"¿Qué va a la Papelera?",
		"Que faut-il mettre à la corbeille ?",
		"Was soll in den Papierkorb?",
		"O que vai para o Lixo?",
	},
	"mac.leftover_places.one": {"in %d place of ~/Library", "en %d sitio de ~/Library", "à %d endroit de ~/Library", "an %d Stelle in ~/Library", "em %d sítio de ~/Library"},
	"mac.leftover_places":     {"in %d places of ~/Library", "en %d sitios de ~/Library", "à %d endroits de ~/Library", "an %d Stellen in ~/Library", "em %d sítios de ~/Library"},
	"mac.leftover_vendor": {
		"another app of the same vendor is installed",
		"hay instalada otra app del mismo fabricante",
		"une autre app du même éditeur est installée",
		"eine andere App desselben Herstellers ist installiert",
		"há outra app do mesmo fabricante instalada",
	},
	"mac.act.perm_reset": {
		"Remove %s from %s",
		"Quitar %s de %s",
		"Retirer %s de %s",
		"%s aus %s entfernen",
		"Remover %s de %s",
	},
	"mac.act.perm_reset_all": {
		"Forget %s for every app (they will ask again)",
		"Olvidar %s para todas las apps (volverán a preguntar)",
		"Oublier %s pour toutes les apps (elles redemanderont)",
		"%s für alle Apps vergessen (sie fragen erneut)",
		"Esquecer %s para todas as apps (voltarão a perguntar)",
	},
	"mac.act.perm_prune": {
		"Remove all dead binary privacy entries from your database",
		"Quitar todas las entradas de binarios desaparecidos de tu base de privacidad",
		"Retirer toutes les entrées de binaires disparus de votre base de confidentialité",
		"Alle verwaisten Binär-Einträge aus deiner Datenschutz-Datenbank entfernen",
		"Remover todas as entradas de binários desaparecidos da tua base de privacidade",
	},
	"mac.perm_prune_none": {
		"No dead binary entries to remove from your privacy database.",
		"No hay entradas de binarios desaparecidos que quitar en tu base de privacidad.",
		"Aucune entrée de binaire disparu à retirer de votre base de confidentialité.",
		"Keine verwaisten Binär-Einträge in deiner Datenschutz-Datenbank zu entfernen.",
		"Não há entradas de binários desaparecidos para remover na tua base de privacidade.",
	},
	"mac.perm_prune_removed": {
		"Removed %d dead binary privacy entry/entries (backup: %s).",
		"Eliminadas %d entrada(s) de binarios desaparecidos (copia: %s).",
		"%d entrée(s) de binaires disparus supprimée(s) (sauvegarde : %s).",
		"%d verwaiste Binär-Einträge entfernt (Sicherung: %s).",
		"Removida(s) %d entrada(s) de binários desaparecidos (cópia: %s).",
	},
	"mac.perm_prune_manual": {
		"%d dead entry/entries in %s are protected by macOS SIP (System Settings → Privacy & Security → %s). Run `omega mac permissions` for guided removal.",
		"%d entrada(s) obsoleta(s) en %s están protegidas por SIP de macOS (Ajustes del Sistema → Privacidad y seguridad → %s). Ejecuta `omega mac permissions` para quitarlas de forma guiada.",
		"%d entrée(s) obsolète(s) dans %s sont protégées par SIP macOS (Réglages Système → Confidentialité et sécurité → %s). Lancez `omega mac permissions` pour les retirer.",
		"%d verwaiste Einträge in %s sind durch macOS SIP geschützt (Systemeinstellungen → Datenschutz & Sicherheit → %s). Führe `omega mac permissions` für geführtes Entfernen aus.",
		"%d entrada(s) obsoleta(s) em %s estão protegidas pelo SIP do macOS (Definições do Sistema → Privacidade e segurança → %s). Executa `omega mac permissions` para removê-las.",
	},
	"mac.perm_system_group": {
		"%s — %d dead system-wide entry/entries protected by macOS SIP: %s",
		"%s — %d entrada(s) obsoleta(s) de sistema protegidas por SIP de macOS: %s",
		"%s — %d entrée(s) système obsolète(s) protégées par SIP macOS : %s",
		"%s — %d verwaiste systemweite Einträge durch macOS SIP geschützt: %s",
		"%s — %d entrada(s) obsoleta(s) de sistema protegidas pelo SIP do macOS: %s",
	},
	"mac.perm_system_active": {
		"Active apps that currently have %s: %s",
		"Apps activas que actualmente tienen %s: %s",
		"Apps actives disposant actuellement de %s : %s",
		"Aktive Apps, die aktuell %s haben: %s",
		"Apps ativas que atualmente têm %s: %s",
	},
	"mac.perm_system_no_active": {
		"No other active apps have %s enabled.",
		"Ninguna otra app activa tiene %s activado.",
		"Aucune autre app active n'a %s activé.",
		"Keine anderen aktiven Apps haben %s aktiviert.",
		"Nenhuma outra app ativa tem %s ativado.",
	},
	"mac.perm_system_pick": {
		"How do you want to clean %s?",
		"¿Cómo quieres limpiar %s?",
		"Comment voulez-vous nettoyer %s ?",
		"Wie möchtest du %s bereinigen?",
		"Como queres limpar %s?",
	},
	"mac.perm_system_opt_settings": {
		"Open System Settings & guide me (keeps other apps)",
		"Abrir Ajustes del Sistema y guiarme (mantiene las demás apps)",
		"Ouvrir Réglages Système et me guider (garde les autres apps)",
		"Systemeinstellungen öffnen & anleiten (behält andere Apps)",
		"Abrir Definições do Sistema e guiar-me (mantém as outras apps)",
	},
	"mac.perm_system_opt_settings_detail": {
		"Opens the pane once; select each dead row and click – (omega re-checks afterwards)",
		"Abre el panel una vez; selecciona cada fila obsoleta y pulsa – (omega vuelve a comprobar después)",
		"Ouvre le panneau une fois ; sélectionnez chaque ligne obsolète et cliquez sur – (omega revérifie ensuite)",
		"Öffnet den Bereich einmal; wähle jede verwaiste Zeile und klicke – (omega prüft danach erneut)",
		"Abre o painel uma vez; seleciona cada linha obsoleta e clica em – (omega verifica depois)",
	},
	"mac.perm_system_opt_reset": {
		"Reset entire %s list (tccutil reset %s)",
		"Restablecer toda la lista de %s (tccutil reset %s)",
		"Réinitialiser toute la liste %s (tccutil reset %s)",
		"Gesamte Liste %s zurücksetzen (tccutil reset %s)",
		"Repor toda a lista de %s (tccutil reset %s)",
	},
	"mac.perm_system_opt_reset_detail": {
		"Clears all %d dead entries immediately; active apps will ask once next time",
		"Borra las %d entradas obsoletas al instante; las apps activas volverán a pedir permiso la próxima vez",
		"Efface immédiatement les %d entrées obsolètes ; les apps actives redemanderont une fois",
		"Entfernt alle %d verwaisten Einträge sofort; aktive Apps fragen beim nächsten Mal erneut",
		"Apaga as %d entradas obsoletas de imediato; as apps ativas voltarão a pedir permissão uma vez",
	},
	"mac.perm_system_opt_skip": {
		"Skip for now",
		"Omitir por ahora",
		"Ignorer pour l'instant",
		"Vorerst überspringen",
		"Ignorar por agora",
	},
	"mac.perm_system_guide": {
		"In %s, select each duplicate/dead entry (%s) and click – at the bottom. Tip: right-click → Show in Finder does nothing on dead copies.",
		"En %s, selecciona cada entrada duplicada/obsoleta (%s) y pulsa – abajo. Consejo: clic derecho → Mostrar en Finder no hace nada en las copias muertas.",
		"Dans %s, sélectionnez chaque entrée dupliquée/obsolète (%s) et cliquez sur – en bas. Astuce : clic droit → Afficher dans le Finder ne fait rien sur les copies mortes.",
		"Wähle in %s jeden doppelten/verwaisten Eintrag (%s) und klicke unten auf –. Tipp: Rechtsklick → Im Finder zeigen tut bei toten Kopien nichts.",
		"Em %s, seleciona cada entrada duplicada/obsoleta (%s) e clica em – em baixo. Dica: clique direito → Mostrar no Finder não faz nada nas cópias mortas.",
	},
	"mac.perm_system_wait": {
		"Press Enter when done to verify (or s to skip):",
		"Pulsa Enter al terminar para verificar (o s para omitir):",
		"Appuyez sur Entrée une fois terminé pour vérifier (ou s pour ignorer) :",
		"Enter drücken zum Prüfen (oder s zum Überspringen):",
		"Carrega em Enter quando terminares para verificar (ou s para ignorar):",
	},
	"mac.perm_system_verified_all": {
		"Verified: all %d dead entry/entries in %s are now gone.",
		"Verificado: las %d entrada(s) obsoleta(s) de %s han sido eliminadas.",
		"Vérifié : les %d entrée(s) obsolète(s) de %s ont disparu.",
		"Geprüft: Alle %d verwaisten Einträge in %s sind entfernt.",
		"Verificado: todas as %d entrada(s) obsoleta(s) em %s foram removidas.",
	},
	"mac.perm_system_verified_some": {
		"Verified: removed %d of %d dead entry/entries in %s (%d still listed).",
		"Verificado: eliminadas %d de %d entrada(s) obsoleta(s) en %s (quedan %d).",
		"Vérifié : %d sur %d entrée(s) obsolète(s) supprimée(s) dans %s (%d restante(s)).",
		"Geprüft: %d von %d verwaisten Einträgen in %s entfernt (%d noch vorhanden).",
		"Verificado: removida(s) %d de %d entrada(s) obsoleta(s) em %s (restam %d).",
	},
	"mac.perm_system_verified_none": {
		"Still listed: %d dead entry/entries remain in %s.",
		"Siguen presentes: quedan %d entrada(s) obsoleta(s) en %s.",
		"Toujours présent : %d entrée(s) obsolète(s) restent dans %s.",
		"Noch vorhanden: %d verwaiste Einträge bleiben in %s.",
		"Ainda presentes: restam %d entrada(s) obsoleta(s) em %s.",
	},
	"mac.act.app_remove": {"Uninstall %s", "Desinstalar %s", "Désinstaller %s", "%s deinstallieren", "Desinstalar %s"},
	"mac.act.leftover_trash": {
		"Move the leftovers of %s to the Trash (%s)",
		"Mover los restos de %s a la Papelera (%s)",
		"Mettre les restes de %s à la corbeille (%s)",
		"Reste von %s in den Papierkorb legen (%s)",
		"Mover os restos de %s para o Lixo (%s)",
	},
	"mac.perm_still": {
		"macOS did not let omega remove %s from %s (system-wide permissions can only be changed in System Settings). The pane is open: select the entry and press –.",
		"macOS no ha dejado a omega quitar %s de %s (los permisos de todo el sistema solo se cambian en Ajustes del Sistema). El panel está abierto: selecciona la entrada y pulsa –.",
		"macOS n'a pas laissé omega retirer %s de %s (les autorisations système ne se changent que dans Réglages Système). Le panneau est ouvert : sélectionnez l'entrée et appuyez sur –.",
		"macOS hat omega nicht erlaubt, %s aus %s zu entfernen (systemweite Berechtigungen lassen sich nur in den Systemeinstellungen ändern). Der Bereich ist geöffnet: Eintrag auswählen und – drücken.",
		"O macOS não deixou o omega remover %s de %s (as permissões de todo o sistema só se mudam nas Definições do Sistema). O painel está aberto: seleciona a entrada e carrega em –.",
	},
	"mac.perm_deleted": {
		"removed from your privacy database (copy of the database before the change: %s)",
		"quitado de tu base de datos de privacidad (copia de la base de datos antes del cambio: %s)",
		"retiré de votre base de confidentialité (copie de la base avant le changement : %s)",
		"aus deiner Datenschutz-Datenbank entfernt (Kopie der Datenbank vor der Änderung: %s)",
		"removido da tua base de dados de privacidade (cópia da base de dados antes da alteração: %s)",
	},
	"mac.perm_unverified": {
		"tccutil reported success, but the privacy database cannot be read from here to confirm it.",
		"tccutil ha informado de éxito, pero desde aquí no se puede leer la base de datos de privacidad para confirmarlo.",
		"tccutil indique un succès, mais la base de confidentialité ne peut pas être lue d'ici pour le confirmer.",
		"tccutil meldet Erfolg, aber die Datenschutz-Datenbank lässt sich von hier nicht lesen, um es zu bestätigen.",
		"O tccutil indicou sucesso, mas daqui não se consegue ler a base de dados de privacidade para o confirmar.",
	},

	// ---- omega dev ----
	"cmd.dev": {"Your languages and developer tools (AI-guided)", "Tus lenguajes y herramientas de desarrollo (con IA)", "Vos langages et outils de développement (avec IA)", "Deine Sprachen und Entwickler-Tools (mit KI)", "As tuas linguagens e ferramentas de dev (com IA)"},
	"cmd.dev_long": {
		`Without a subcommand, the AI reviews your development setup: version managers that overlap, commands
shadowed on PATH, runtimes past their end of life, old versions piling up, configuration worth tuning,
stale build folders and tools you are missing. It asks on cards and applies only what you pick.

  omega dev               guided review with AI (--auto applies the low-risk suggestions itself)
  omega dev status        what is installed, by which manager, and what stands out (no AI)
  omega dev install       pick tools to install from omega's catalogue (or name them: omega dev install fzf mise)
  omega dev activate      add the missing shell lines of installed tools to ~/.zshrc or ~/.bashrc`,
		`Sin subcomando, la IA revisa tu entorno de desarrollo: gestores de versiones que se solapan, comandos
tapados en el PATH, runtimes fuera de soporte, versiones antiguas acumuladas, configuración mejorable,
carpetas de compilación olvidadas y herramientas que te faltan. Pregunta con tarjetas y aplica solo lo que elijas.

  omega dev               revisión guiada con IA (--auto aplica por sí misma lo de bajo riesgo)
  omega dev status        qué hay instalado, con qué gestor, y qué llama la atención (sin IA)
  omega dev install       elige herramientas del catálogo de omega (o nómbralas: omega dev install fzf mise)
  omega dev activate      añade a ~/.zshrc o ~/.bashrc las líneas que les faltan a las herramientas instaladas`,
		`Sans sous-commande, l'IA passe en revue votre environnement de développement : gestionnaires de versions qui se
chevauchent, commandes masquées dans le PATH, runtimes en fin de vie, anciennes versions accumulées, configuration
à améliorer, dossiers de build oubliés et outils manquants. Elle demande sur des cartes et n'applique que vos choix.

  omega dev               revue guidée par IA (--auto applique elle-même ce qui est peu risqué)
  omega dev status        ce qui est installé, par quel gestionnaire, et ce qui ressort (sans IA)
  omega dev install       choisir des outils du catalogue d'omega (ou les nommer : omega dev install fzf mise)
  omega dev activate      ajouter à ~/.zshrc ou ~/.bashrc les lignes manquantes des outils installés`,
		`Ohne Unterbefehl prüft die KI deine Entwicklungsumgebung: sich überschneidende Versionsmanager, im PATH
verdeckte Befehle, Laufzeiten nach Support-Ende, angesammelte alte Versionen, verbesserbare Konfiguration,
vergessene Build-Ordner und fehlende Werkzeuge. Sie fragt auf Karten und wendet nur an, was du auswählst.

  omega dev               geführte Prüfung mit KI (--auto wendet Risikoarmes selbst an)
  omega dev status        was installiert ist, von welchem Manager, und was auffällt (ohne KI)
  omega dev install       Werkzeuge aus omegas Katalog auswählen (oder nennen: omega dev install fzf mise)
  omega dev activate      fehlende Shell-Zeilen installierter Werkzeuge in ~/.zshrc oder ~/.bashrc eintragen`,
		`Sem subcomando, a IA revê o teu ambiente de desenvolvimento: gestores de versões que se sobrepõem, comandos
tapados no PATH, runtimes fora de suporte, versões antigas acumuladas, configuração a melhorar,
pastas de compilação esquecidas e ferramentas em falta. Pergunta com cartões e aplica só o que escolheres.

  omega dev               revisão guiada com IA (--auto aplica por si o que é de baixo risco)
  omega dev status        o que está instalado, por que gestor, e o que chama a atenção (sem IA)
  omega dev install       escolhe ferramentas do catálogo do omega (ou indica-as: omega dev install fzf mise)
  omega dev activate      acrescenta a ~/.zshrc ou ~/.bashrc as linhas em falta das ferramentas instaladas`,
	},
	"cmd.dev_status": {"Installed languages and tools, and what stands out", "Lenguajes y herramientas instalados, y lo llamativo", "Langages et outils installés, et ce qui ressort", "Installierte Sprachen und Tools, und was auffällt", "Linguagens e ferramentas instaladas, e o que se destaca"},
	"cmd.dev_install": {
		"Install developer tools from omega's catalogue",
		"Instala herramientas de desarrollo del catálogo de omega",
		"Installer des outils de développement du catalogue d'omega",
		"Entwickler-Werkzeuge aus omegas Katalog installieren",
		"Instala ferramentas de desenvolvimento do catálogo do omega",
	},
	"cmd.dev_activate": {"Add the shell lines installed tools still need", "Añadir las líneas de shell que faltan a las herramientas", "Ajouter les lignes de shell qui manquent aux outils", "Fehlende Shell-Zeilen der Tools eintragen", "Acrescentar as linhas de shell que faltam às ferramentas"},
	"dev.reading": {
		"Looking at your development setup…",
		"Mirando tu entorno de desarrollo…",
		"Examen de votre environnement de développement…",
		"Deine Entwicklungsumgebung wird untersucht…",
		"A ver o teu ambiente de desenvolvimento…",
	},
	"dev.cat.lang":      {"LANGUAGES", "LENGUAJES", "LANGAGES", "SPRACHEN", "LINGUAGENS"},
	"dev.cat.versions":  {"VERSION MANAGERS", "GESTORES DE VERSIONES", "GESTIONNAIRES DE VERSIONS", "VERSIONSMANAGER", "GESTORES DE VERSÕES"},
	"dev.cat.packages":  {"PACKAGES AND BUILDS", "PAQUETES Y COMPILACIÓN", "PAQUETS ET BUILDS", "PAKETE UND BUILDS", "PACOTES E COMPILAÇÃO"},
	"dev.cat.shell":     {"SHELL AND TERMINAL", "SHELL Y TERMINAL", "SHELL ET TERMINAL", "SHELL UND TERMINAL", "SHELL E TERMINAL"},
	"dev.cat.git":       {"GIT", "GIT", "GIT", "GIT", "GIT"},
	"dev.cat.container": {"CONTAINERS AND CLOUD", "CONTENEDORES Y NUBE", "CONTENEURS ET CLOUD", "CONTAINER UND CLOUD", "CONTENTORES E NUVEM"},
	"dev.cat.ai":        {"AI ASSISTANTS", "ASISTENTES DE IA", "ASSISTANTS IA", "KI-ASSISTENTEN", "ASSISTENTES DE IA"},
	"dev.inactive":      {"not activated in %s", "sin activar en %s", "non activé dans %s", "nicht in %s aktiviert", "por ativar em %s"},
	"dev.h.findings":    {"FINDINGS", "HALLAZGOS", "CONSTATS", "BEFUNDE", "ACHADOS"},
	"dev.h.versions":    {"INSTALLED VERSIONS", "VERSIONES INSTALADAS", "VERSIONS INSTALLÉES", "INSTALLIERTE VERSIONEN", "VERSÕES INSTALADAS"},
	"dev.no_findings":   {"Nothing stands out.", "Nada llama la atención.", "Rien à signaler.", "Nichts Auffälliges.", "Nada chama a atenção."},
	"dev.conflict": {
		"%s versions come from several managers: %s",
		"las versiones de %s vienen de varios gestores: %s",
		"les versions de %s viennent de plusieurs gestionnaires : %s",
		"%s-Versionen stammen von mehreren Managern: %s",
		"as versões de %s vêm de vários gestores: %s",
	},
	"dev.shadow": {
		"%s is on PATH several times; the first one runs: %s",
		"%s está varias veces en el PATH; se ejecuta el primero: %s",
		"%s est plusieurs fois dans le PATH ; le premier s'exécute : %s",
		"%s liegt mehrfach im PATH; der erste wird ausgeführt: %s",
		"%s está várias vezes no PATH; corre o primeiro: %s",
	},
	"dev.path_dup":  {"PATH repeats: %s", "el PATH repite: %s", "le PATH répète : %s", "PATH wiederholt: %s", "o PATH repete: %s"},
	"dev.path_gone": {"PATH has folders that do not exist: %s", "el PATH tiene carpetas que no existen: %s", "le PATH contient des dossiers inexistants : %s", "PATH enthält Ordner, die es nicht gibt: %s", "o PATH tem pastas que não existem: %s"},
	"dev.not_active": {
		"%s is installed but not activated: add  %s  to %s (omega dev activate)",
		"%s está instalado pero sin activar: añade  %s  a %s (omega dev activate)",
		"%s est installé mais pas activé : ajoutez  %s  à %s (omega dev activate)",
		"%s ist installiert, aber nicht aktiviert: trage  %s  in %s ein (omega dev activate)",
		"%s está instalado mas por ativar: acrescenta  %s  a %s (omega dev activate)",
	},
	"dev.startup": {
		"an interactive %s starts in %d ms",
		"un %s interactivo arranca en %d ms",
		"un %s interactif démarre en %d ms",
		"eine interaktive %s startet in %d ms",
		"um %s interativo arranca em %d ms",
	},
	"dev.status_next": {
		"%d catalogue tools are not installed: omega dev install. Let the AI review all of this with omega dev.",
		"%d herramientas del catálogo no están instaladas: omega dev install. Deja que la IA revise todo esto con omega dev.",
		"%d outils du catalogue ne sont pas installés : omega dev install. Laissez l'IA revoir tout cela avec omega dev.",
		"%d Katalog-Werkzeuge sind nicht installiert: omega dev install. Lass die KI das alles mit omega dev prüfen.",
		"%d ferramentas do catálogo não estão instaladas: omega dev install. Deixa a IA rever tudo isto com omega dev.",
	},
	"dev.all_installed": {
		"Everything in omega's catalogue is already installed.",
		"Todo lo del catálogo de omega ya está instalado.",
		"Tout le catalogue d'omega est déjà installé.",
		"Alles aus omegas Katalog ist bereits installiert.",
		"Tudo o que está no catálogo do omega já está instalado.",
	},
	"dev.pick.install":  {"What should be installed?", "¿Qué se instala?", "Que faut-il installer ?", "Was soll installiert werden?", "O que se instala?"},
	"dev.pick.activate": {"Add these lines to %s?", "¿Añadir estas líneas a %s?", "Ajouter ces lignes à %s ?", "Diese Zeilen in %s eintragen?", "Acrescentar estas linhas a %s?"},
	"dev.unknown": {
		"omega's catalogue has no tool %q; see omega dev install",
		"el catálogo de omega no tiene la herramienta %q; mira omega dev install",
		"le catalogue d'omega n'a pas d'outil %q ; voir omega dev install",
		"omegas Katalog kennt kein Werkzeug %q; siehe omega dev install",
		"o catálogo do omega não tem a ferramenta %q; vê omega dev install",
	},
	"dev.no_install": {
		"omega detects %s but does not install it",
		"omega detecta %s pero no lo instala",
		"omega détecte %s mais ne l'installe pas",
		"omega erkennt %s, installiert es aber nicht",
		"o omega deteta %s mas não o instala",
	},
	"dev.already": {"%s is already installed.", "%s ya está instalado.", "%s est déjà installé.", "%s ist bereits installiert.", "%s já está instalado."},
	"dev.need_brew": {
		"These tools are installed with Homebrew, which is not on this Mac. Install it first: https://brew.sh",
		"Estas herramientas se instalan con Homebrew, que no está en este Mac. Instálalo primero: https://brew.sh",
		"Ces outils s'installent avec Homebrew, absent de ce Mac. Installez-le d'abord : https://brew.sh",
		"Diese Werkzeuge werden mit Homebrew installiert, das auf diesem Mac fehlt. Installiere es zuerst: https://brew.sh",
		"Estas ferramentas instalam-se com o Homebrew, que não está neste Mac. Instala-o primeiro: https://brew.sh",
	},
	"dev.activate_other": {
		"omega edits the startup file of zsh and bash only. Add these lines to your shell's startup file (adapting zsh to your shell):",
		"omega solo edita el archivo de inicio de zsh y bash. Añade estas líneas al de tu shell (cambiando zsh por tu shell):",
		"omega ne modifie que le fichier de démarrage de zsh et de bash. Ajoutez ces lignes à celui de votre shell (en adaptant zsh à votre shell) :",
		"omega bearbeitet nur die Startdatei von zsh und bash. Trage diese Zeilen in die deiner Shell ein (zsh an deine Shell anpassen):",
		"O omega só edita o ficheiro de arranque do zsh e do bash. Acrescenta estas linhas ao da tua shell (trocando zsh pela tua shell):",
	},
	"dev.activated": {
		"Added to %s (copy of the previous file: %s). Open a new terminal to use them.",
		"Añadido a %s (copia del archivo anterior: %s). Abre un terminal nuevo para usarlas.",
		"Ajouté à %s (copie de l'ancien fichier : %s). Ouvrez un nouveau terminal pour les utiliser.",
		"In %s eingetragen (Kopie der alten Datei: %s). Öffne ein neues Terminal, um sie zu nutzen.",
		"Acrescentado a %s (cópia do ficheiro anterior: %s). Abre um terminal novo para as usar.",
	},
	"dev.activated_new": {
		"Created %s. Open a new terminal to use them.",
		"Creado %s. Abre un terminal nuevo para usarlas.",
		"%s créé. Ouvrez un nouveau terminal pour les utiliser.",
		"%s angelegt. Öffne ein neues Terminal, um sie zu nutzen.",
		"Criado %s. Abre um terminal novo para as usar.",
	},

	// ---- interface: slash commands, session panel, home screen ----
	"slash.panel": {"Show or hide the session panel", "Muestra u oculta el panel de sesión", "Affiche ou masque le panneau de session", "Sitzungsleiste ein- oder ausblenden", "Mostra ou esconde o painel da sessão"},
	"slash.tasks": {"Start another task in this session", "Empieza otra tarea en esta sesión", "Lance une autre tâche dans cette session", "Startet eine weitere Aufgabe in dieser Sitzung", "Começa outra tarefa nesta sessão"},
	"slash.task_full": {
		"Full maintenance: check, update everything, clean up and summarise",
		"Mantenimiento completo: comprobar, actualizar todo, limpiar y resumir",
		"Maintenance complète : vérifier, tout mettre à jour, nettoyer et résumer",
		"Komplette Wartung: prüfen, alles aktualisieren, aufräumen und zusammenfassen",
		"Manutenção completa: verificar, atualizar tudo, limpar e resumir",
	},
	"slash.task_update":      {"Update all installed software", "Actualiza todo el software instalado", "Met à jour tous les logiciels installés", "Aktualisiert die gesamte installierte Software", "Atualiza todo o software instalado"},
	"slash.task_clean":       {"Free up disk space, biggest wins first", "Libera espacio en disco, primero lo que más ocupa", "Libère de l'espace disque, le plus gros d'abord", "Gibt Speicherplatz frei, das Größte zuerst", "Liberta espaço em disco, primeiro o que mais ocupa"},
	"slash.task_analyze":     {"Look at the state of this Mac without changing anything", "Analiza el estado de este Mac sin cambiar nada", "Analyse l'état de ce Mac sans rien changer", "Untersucht den Zustand dieses Macs, ohne etwas zu ändern", "Analisa o estado deste Mac sem mudar nada"},
	"slash.task_tune":        {"Review and improve the configuration of your tools", "Revisa y mejora la configuración de tus herramientas", "Revoit et améliore la configuration de vos outils", "Prüft und verbessert die Konfiguration deiner Werkzeuge", "Revê e melhora a configuração das tuas ferramentas"},
	"slash.task_fix":         {"Diagnose and repair topgrade and Mole when they fail", "Diagnostica y repara topgrade y Mole cuando fallan", "Diagnostique et répare topgrade et Mole quand ils échouent", "Diagnostiziert und repariert topgrade und Mole, wenn sie scheitern", "Diagnostica e repara o topgrade e o Mole quando falham"},
	"slash.task_mac":         {"Review login items, background jobs, menu bar, Dock, shortcuts, permissions and apps", "Revisa inicio de sesión, segundo plano, barra de menús, Dock, atajos, permisos y apps", "Revoit ouverture, arrière-plan, barre des menus, Dock, raccourcis, autorisations et apps", "Prüft Anmeldeobjekte, Hintergrund, Menüleiste, Dock, Kürzel, Berechtigungen und Apps", "Revê início de sessão, segundo plano, barra de menus, Dock, atalhos, permissões e apps"},
	"slash.task_permissions": {"Clean up privacy permissions of binaries and apps that are gone", "Limpia los permisos de privacidad de binarios y apps que ya no existen", "Nettoie les autorisations de binaires et d'apps disparus", "Räumt Berechtigungen verschwundener Programme und Apps auf", "Limpa as permissões de binários e apps que já não existem"},
	"slash.task_apps":        {"Review unused apps, Intel-only apps and leftovers", "Revisa apps sin usar, apps solo Intel y restos", "Revoit les apps inutilisées, les apps Intel et les restes", "Prüft ungenutzte Apps, reine Intel-Apps und Reste", "Revê apps sem uso, apps só Intel e restos"},
	"slash.task_dev":         {"Review languages, version managers and developer tools", "Revisa lenguajes, gestores de versiones y herramientas de desarrollo", "Revoit langages, gestionnaires de versions et outils de développement", "Prüft Sprachen, Versionsmanager und Entwickler-Werkzeuge", "Revê linguagens, gestores de versões e ferramentas de desenvolvimento"},

	"slash.task_install":    {"Pick developer tools to install, with the AI's advice", "Elige herramientas de desarrollo para instalar, con el consejo de la IA", "Choisir des outils de développement à installer, avec les conseils de l'IA", "Entwickler-Werkzeuge zum Installieren auswählen, mit Rat der KI", "Escolhe ferramentas de desenvolvimento para instalar, com o conselho da IA"},
	"slash.task_docker":     {"Free up the space Docker uses, only what you pick", "Libera el espacio que usa Docker, solo lo que elijas", "Libère l'espace utilisé par Docker, seulement ce que vous choisissez", "Gibt von Docker belegten Platz frei, nur was du auswählst", "Liberta o espaço que o Docker usa, só o que escolheres"},
	"slash.task_undo":       {"See what omega changed on this Mac and revert what you pick", "Mira qué cambió omega en este Mac y deshaz lo que elijas", "Voir ce qu'omega a changé sur ce Mac et annuler ce que vous choisissez", "Zeigt, was omega auf diesem Mac geändert hat, und macht Ausgewähltes rückgängig", "Vê o que o omega mudou neste Mac e desfaz o que escolheres"},
	"slash.task_history":    {"What failed or was left undone in earlier runs", "Qué falló o quedó sin hacer en ejecuciones anteriores", "Ce qui a échoué ou est resté à faire lors des exécutions précédentes", "Was in früheren Läufen scheiterte oder liegen blieb", "O que falhou ou ficou por fazer em execuções anteriores"},
	"slash.task_doctor":     {"Check that omega itself is set up correctly", "Comprueba que omega está bien configurado", "Vérifie qu'omega est correctement configuré", "Prüft, ob omega selbst richtig eingerichtet ist", "Verifica se o omega está bem configurado"},
	"slash.task_disk":       {"Where the disk space goes and what is safe to remove", "Dónde se va el espacio en disco y qué se puede quitar", "Où part l'espace disque et ce qu'on peut retirer", "Wohin der Speicherplatz geht und was weg kann", "Para onde vai o espaço em disco e o que se pode tirar"},
	"slash.task_logs":       {"Review the system logs for what keeps failing", "Revisa los registros del sistema: qué falla una y otra vez", "Examine les journaux système : ce qui échoue sans cesse", "Prüft die Systemprotokolle auf wiederkehrende Fehler", "Revê os registos do sistema: o que falha repetidamente"},
	"slash.task_shell":      {"Why your shell is slow to start, and how to fix it", "Por qué tu shell tarda en arrancar y cómo arreglarlo", "Pourquoi votre shell démarre lentement et comment y remédier", "Warum deine Shell langsam startet und wie man es behebt", "Porque é que a tua shell demora a arrancar e como resolver"},
	"slash.task_steps":      {"The maintenance steps detected on this machine", "Los pasos de mantenimiento detectados en esta máquina", "Les étapes de maintenance détectées sur cette machine", "Die auf diesem Rechner erkannten Wartungsschritte", "Os passos de manutenção detetados nesta máquina"},
	"slash.task_login":      {"Choose which apps open at login", "Elige qué apps se abren al iniciar sesión", "Choisir les apps qui s'ouvrent à la connexion", "Wählen, welche Apps bei der Anmeldung starten", "Escolhe que apps abrem ao iniciar sessão"},
	"slash.task_background": {"Choose what may run in the background", "Elige qué puede ejecutarse en segundo plano", "Choisir ce qui peut tourner en arrière-plan", "Wählen, was im Hintergrund laufen darf", "Escolhe o que pode correr em segundo plano"},
	"slash.task_menubar":    {"Review the apps in the menu bar", "Revisa las apps de la barra de menús", "Examiner les apps de la barre des menus", "Die Apps in der Menüleiste prüfen", "Revê as apps da barra de menus"},
	"slash.task_dock":       {"Clean up the Dock", "Ordena el Dock", "Ranger le Dock", "Das Dock aufräumen", "Arruma a Dock"},
	"slash.task_shortcuts":  {"Resolve global keyboard shortcut conflicts", "Resuelve conflictos de atajos de teclado globales", "Résoudre les conflits de raccourcis clavier globaux", "Konflikte globaler Tastenkürzel lösen", "Resolve conflitos de atalhos de teclado globais"},
	"slash.task_models":     {"The provider's models: score, price and the automatic picks", "Los modelos del proveedor: nota, precio y los que elige el modo automático", "Les modèles du fournisseur : score, prix et choix automatiques", "Die Modelle des Anbieters: Wert, Preis und die automatische Wahl", "Os modelos do fornecedor: nota, preço e as escolhas automáticas"},
	"slash.task_settings":   {"See and change omega's settings", "Ver y cambiar los ajustes de omega", "Voir et modifier les réglages d'omega", "Die Einstellungen von omega ansehen und ändern", "Ver e mudar as definições do omega"},
	"slash.task_notes":      {"What omega has learned about this machine", "Lo que omega ha aprendido de esta máquina", "Ce qu'omega a appris de cette machine", "Was omega über diesen Rechner gelernt hat", "O que o omega aprendeu sobre esta máquina"},
	"agent.dev_activate": {
		"Add these lines to %s so the tools work in new terminals. The file is copied first.",
		"Añadir estas líneas a %s para que las herramientas funcionen en terminales nuevos. Antes se copia el archivo.",
		"Ajouter ces lignes à %s pour que les outils fonctionnent dans les nouveaux terminaux. Le fichier est copié d'abord.",
		"Diese Zeilen in %s eintragen, damit die Werkzeuge in neuen Terminals funktionieren. Die Datei wird vorher kopiert.",
		"Acrescentar estas linhas a %s para que as ferramentas funcionem em terminais novos. O ficheiro é copiado antes.",
	},
	"agent.notes_forget": {
		"Delete these notes from omega's memory:",
		"Borrar estas notas de la memoria de omega:",
		"Supprimer ces notes de la mémoire d'omega :",
		"Diese Notizen aus omegas Gedächtnis löschen:",
		"Apagar estas notas da memória do omega:",
	},
	"agent.notes_forgot":     {"%d notes deleted", "%d notas borradas", "%d notes supprimées", "%d Notizen gelöscht", "%d notas apagadas"},
	"agent.notes_forgot.one": {"%d note deleted", "%d nota borrada", "%d note supprimée", "%d Notiz gelöscht", "%d nota apagada"},
	"agent.settings_set": {
		"Change omega's configuration (%s)",
		"Cambiar la configuración de omega (%s)",
		"Modifier la configuration d'omega (%s)",
		"omegas Konfiguration ändern (%s)",
		"Alterar a configuração do omega (%s)",
	},

	"panel.session":  {"SESSION", "SESIÓN", "SESSION", "SITZUNG", "SESSÃO"},
	"panel.mode":     {"mode", "modo", "mode", "Modus", "modo"},
	"panel.steps":    {"steps", "pasos", "étapes", "Schritte", "passos"},
	"panel.disk":     {"DISK", "DISCO", "DISQUE", "SPEICHER", "DISCO"},
	"panel.free":     {"%s free of %s", "%s libres de %s", "%s libres sur %s", "%s frei von %s", "%s livres de %s"},
	"panel.freed":    {"%s freed", "%s liberados", "%s libérés", "%s freigegeben", "%s libertados"},
	"panel.used":     {"%s more in use", "%s más en uso", "%s de plus utilisés", "%s mehr belegt", "%s a mais em uso"},
	"panel.usage":    {"TOKENS", "TOKENS", "TOKENS", "TOKENS", "TOKENS"},
	"panel.activity": {"ACTIVITY", "ACTIVIDAD", "ACTIVITÉ", "AKTIVITÄT", "ATIVIDADE"},
	"panel.none":     {"nothing yet", "nada todavía", "rien pour l'instant", "noch nichts", "nada ainda"},

	"cmd.menu":           {"Home screen: everything omega does, one Enter away", "Pantalla de inicio: todo lo que hace omega, a un Enter", "Écran d'accueil : tout omega, à une touche Entrée", "Startbildschirm: alles von omega, einen Enter entfernt", "Ecrã inicial: tudo o que o omega faz, a um Enter"},
	"menu.g.maintain":    {"MAINTENANCE", "MANTENIMIENTO", "MAINTENANCE", "WARTUNG", "MANUTENÇÃO"},
	"menu.g.mac":         {"YOUR MAC", "TU MAC", "VOTRE MAC", "DEIN MAC", "O TEU MAC"},
	"menu.g.dev":         {"DEVELOPMENT", "DESARROLLO", "DÉVELOPPEMENT", "ENTWICKLUNG", "DESENVOLVIMENTO"},
	"menu.last_run":      {"last run", "última", "dernière", "zuletzt", "última"},
	"menu.disk":          {"disk", "disco", "disque", "Speicher", "disco"},
	"menu.ago_now":       {"just now", "ahora mismo", "à l'instant", "gerade eben", "agora mesmo"},
	"menu.ago_min":       {"%d min ago", "hace %d min", "il y a %d min", "vor %d Min.", "há %d min"},
	"menu.ago_hours.one": {"%d hour ago", "hace %d hora", "il y a %d heure", "vor %d Stunde", "há %d hora"},
	"menu.ago_hours":     {"%d hours ago", "hace %d horas", "il y a %d heures", "vor %d Stunden", "há %d horas"},
	"menu.ago_days":      {"%d days ago", "hace %d días", "il y a %d jours", "vor %d Tagen", "há %d dias"},
	"menu.no_match":      {"Nothing matches %q", "Nada coincide con %q", "Rien ne correspond à %q", "Nichts passt zu %q", "Nada corresponde a %q"},
	"menu.g.models":      {"MODELS AND KEYS", "MODELOS Y CLAVES", "MODÈLES ET CLÉS", "MODELLE UND SCHLÜSSEL", "MODELOS E CHAVES"},
	"menu.g.state":       {"STATE AND HISTORY", "ESTADO E HISTORIAL", "ÉTAT ET HISTORIQUE", "ZUSTAND UND VERLAUF", "ESTADO E HISTÓRICO"},
	"menu.g.settings":    {"SETTINGS", "AJUSTES", "RÉGLAGES", "EINSTELLUNGEN", "DEFINIÇÕES"},
	"menu.ask_words": {
		"Ask for anything in your own words", "Pide cualquier cosa con tus palabras", "Demandez ce que vous voulez avec vos mots",
		"Bitte um irgendetwas in eigenen Worten", "Pede qualquer coisa pelas tuas palavras",
	},
	"menu.request":      {"what you want", "lo que quieres", "ce que vous voulez", "was du willst", "o que queres"},
	"menu.help":         {"Every command and flag of this version", "Todos los comandos y opciones de esta versión", "Toutes les commandes et options de cette version", "Alle Befehle und Optionen dieser Version", "Todos os comandos e opções desta versão"},
	"menu.version":      {"Which omega this is", "Qué versión de omega es esta", "Quelle version d'omega", "Welche omega-Version das ist", "Que versão do omega é esta"},
	"menu.type_model":   {"Fix a model by name", "Fijar un modelo por su nombre", "Fixer un modèle par son nom", "Ein Modell per Namen festlegen", "Fixar um modelo pelo nome"},
	"menu.type_tools":   {"Install tools by name, without the card", "Instalar herramientas por nombre, sin la tarjeta", "Installer des outils par leur nom, sans la carte", "Werkzeuge per Namen installieren, ohne die Karte", "Instalar ferramentas pelo nome, sem o cartão"},
	"menu.tools":        {"tools (fzf mise …)", "herramientas (fzf mise …)", "outils (fzf mise …)", "Werkzeuge (fzf mise …)", "ferramentas (fzf mise …)"},
	"menu.type_run":     {"Show an earlier run by its number in the list", "Ver una ejecución anterior por su número en la lista", "Afficher une exécution précédente par son numéro", "Einen früheren Lauf per Nummer anzeigen", "Ver uma execução anterior pelo número na lista"},
	"menu.set.language": {"Language of the interface and of the agent's replies", "Idioma de la interfaz y de las respuestas del agente", "Langue de l'interface et des réponses de l'agent", "Sprache der Oberfläche und der Antworten des Agenten", "Idioma da interface e das respostas do agente"},
	"menu.set.approval": {"What omega asks before running: dangerous, all, never", "Qué pregunta omega antes de ejecutar: dangerous, all, never", "Ce qu'omega demande avant d'exécuter : dangerous, all, never", "Wonach omega vor dem Ausführen fragt: dangerous, all, never", "O que o omega pergunta antes de executar: dangerous, all, never"},
	"menu.set.effort":   {"How hard Claude models think", "Cuánto razonan los modelos Claude", "L'effort de réflexion des modèles Claude", "Wie gründlich Claude-Modelle denken", "Quanto raciocinam os modelos Claude"},
	"menu.set.model_catalog": {
		"Whether omega downloads the public model catalogue", "Si omega descarga el catálogo público de modelos", "Si omega télécharge le catalogue public de modèles",
		"Ob omega den öffentlichen Modellkatalog lädt", "Se o omega descarrega o catálogo público de modelos",
	},
	"menu.set.provider": {"Which AI provider omega uses", "Qué proveedor de IA usa omega", "Quel fournisseur d'IA omega utilise", "Welchen KI-Anbieter omega benutzt", "Que fornecedor de IA o omega usa"},
	"menu.set.model":    {"A fixed model, or auto", "Un modelo fijo, o auto", "Un modèle fixe, ou auto", "Ein festes Modell, oder auto", "Um modelo fixo, ou auto"},
	"menu.set.command_timeout": {
		"Time limit per command, such as 30m", "Tiempo límite por comando, por ejemplo 30m", "Durée limite par commande, par exemple 30m",
		"Zeitlimit pro Befehl, zum Beispiel 30m", "Tempo limite por comando, por exemplo 30m",
	},
	"menu.set.skip_steps": {
		"Steps omega never runs, separated by commas", "Pasos que omega nunca ejecuta, separados por comas", "Étapes qu'omega n'exécute jamais, séparées par des virgules",
		"Schritte, die omega nie ausführt, durch Kommas getrennt", "Passos que o omega nunca executa, separados por vírgulas",
	},
	"menu.no_key": {
		"No API key for the configured provider yet: run omega setup",
		"Aún no hay clave de API para el proveedor configurado: ejecuta omega setup",
		"Pas encore de clé d'API pour le fournisseur configuré : lancez omega setup",
		"Noch kein API-Schlüssel für den eingestellten Anbieter: omega setup ausführen",
		"Ainda não há chave de API para o fornecedor configurado: corre omega setup",
	},
	"menu.need_tty": {
		"omega menu needs a terminal; in scripts, call the commands directly",
		"omega menu necesita un terminal; en scripts, llama a los comandos directamente",
		"omega menu a besoin d'un terminal ; dans un script, appelez les commandes directement",
		"omega menu braucht ein Terminal; in Skripten die Befehle direkt aufrufen",
		"o omega menu precisa de um terminal; em scripts, chama os comandos diretamente",
	},
	"cmd.models_long": {
		"Lists the provider's models with their benchmark score and list price, best first, and marks the two that automatic mode uses.",
		"Lista los modelos del proveedor con su nota en pruebas de rendimiento y su precio, de mejor a peor, y marca los dos que usa el modo automático.",
		"Liste les modèles du fournisseur avec leur score et leur prix, du meilleur au moins bon, et marque les deux qu'utilise le mode automatique.",
		"Listet die Modelle des Anbieters mit Benchmark-Wert und Listenpreis, die besten zuerst, und markiert die zwei des automatischen Modus.",
		"Lista os modelos do fornecedor com a nota em testes de desempenho e o preço, do melhor para o pior, e marca os dois que o modo automático usa.",
	},
	"menu.back": {
		"Enter returns to the menu · ctrl+c leaves ",
		"Enter vuelve al menú · ctrl+c sale ",
		"Entrée revient au menu · ctrl+c quitte ",
		"Enter zurück zum Menü · Strg+C beendet ",
		"Enter volta ao menu · ctrl+c sai ",
	},

	"err.unknown_command": {
		"this omega (%[2]s) has no command or task %[1]q. `omega --help` lists what it has, and `omega menu` shows it on one screen. If the documentation mentions it, your omega is older than the documentation: update with `brew upgrade omega` (run `brew update` first).",
		"este omega (%[2]s) no tiene ningún comando ni tarea %[1]q. `omega --help` lista los que tiene y `omega menu` los muestra en una pantalla. Si la documentación lo menciona, tu omega es anterior a la documentación: actualízalo con `brew upgrade omega` (antes, `brew update`).",
		"cet omega (%[2]s) n'a ni commande ni tâche %[1]q. `omega --help` liste ce qu'il a et `omega menu` l'affiche sur un écran. Si la documentation en parle, votre omega est plus ancien qu'elle : mettez le à jour avec `brew upgrade omega` (après `brew update`).",
		"dieses omega (%[2]s) hat weder Befehl noch Aufgabe %[1]q. `omega --help` listet, was es hat, und `omega menu` zeigt es auf einem Bildschirm. Wenn die Dokumentation es nennt, ist dein omega älter als sie: aktualisiere mit `brew upgrade omega` (vorher `brew update`).",
		"este omega (%[2]s) não tem nenhum comando nem tarefa %[1]q. `omega --help` lista os que tem e `omega menu` mostra-os num ecrã. Se a documentação o menciona, o teu omega é anterior à documentação: atualiza com `brew upgrade omega` (antes, `brew update`).",
	},
	"err.did_you_mean": {
		"Did you mean %s?", "¿Querías decir %s?", "Vouliez vous dire %s ?", "Meintest du %s?", "Querias dizer %s?",
	},
	"err.ask_words": {
		"To ask in your own words, write a sentence: omega -p \"…\".", "Para pedirlo con tus palabras, escribe una frase: omega -p \"…\".",
		"Pour le demander avec vos mots, écrivez une phrase : omega -p \"…\".", "Um es in eigenen Worten zu sagen, schreib einen Satz: omega -p \"…\".",
		"Para pedir pelas tuas palavras, escreve uma frase: omega -p \"…\".",
	},
	"doctor.version_ok": {
		"version: %s (latest)", "versión: %s (la más reciente)", "version : %s (la plus récente)", "Version: %s (aktuell)", "versão: %s (a mais recente)",
	},
	"doctor.version_old": {
		"version: %s, and %s is available: brew update && brew upgrade omega", "versión: %s, y está disponible la %s: brew update && brew upgrade omega",
		"version : %s, et la %s est disponible : brew update && brew upgrade omega", "Version: %s, und %s ist verfügbar: brew update && brew upgrade omega",
		"versão: %s, e está disponível a %s: brew update && brew upgrade omega",
	},
	"doctor.version_unknown": {
		"version: %s", "versión: %s", "version : %s", "Version: %s", "versão: %s",
	},

	// ---- model catalogue ----
	"models.col_model": {"model", "modelo", "modèle", "Modell", "modelo"},
	"models.col_score": {"score", "nota", "score", "Wert", "nota"},
	"models.col_in":    {"in $/M", "entrada $/M", "entrée $/M", "Eingabe $/M", "entrada $/M"},
	"models.col_out":   {"out $/M", "salida $/M", "sortie $/M", "Ausgabe $/M", "saída $/M"},
	"models.mark_fast": {"fast", "rápido", "rapide", "schnell", "rápido"},
	"models.mark_smart": {
		"smart", "potente", "puissant", "stark", "potente",
	},
	"models.mark_both": {"fast and smart", "rápido y potente", "rapide et puissant", "schnell und stark", "rápido e potente"},
	"models.estimated": {
		"~ score estimated from other benchmarks; not used for the automatic choice while measured ones exist",
		"~ nota estimada a partir de otras pruebas; no se usa en la elección automática mientras haya notas medidas",
		"~ score estimé à partir d'autres tests ; ignoré par le choix automatique tant qu'il existe des scores mesurés",
		"~ Wert aus anderen Benchmarks geschätzt; für die automatische Wahl nicht benutzt, solange gemessene vorliegen",
		"~ nota estimada a partir de outros testes; não é usada na escolha automática enquanto houver notas medidas",
	},
	"models.source": {
		"Prices and scores: OpenRouter's public catalogue (Artificial Analysis index), read %s.",
		"Precios y notas: catálogo público de OpenRouter (índice de Artificial Analysis), leído el %s.",
		"Prix et scores : catalogue public d'OpenRouter (indice Artificial Analysis), lu le %s.",
		"Preise und Werte: öffentlicher Katalog von OpenRouter (Artificial-Analysis-Index), gelesen am %s.",
		"Preços e notas: catálogo público da OpenRouter (índice Artificial Analysis), lido em %s.",
	},
	"models.none": {
		"No model catalogue yet: automatic mode uses the names built into omega.",
		"Aún no hay catálogo de modelos: el modo automático usa los nombres incluidos en omega.",
		"Pas encore de catalogue de modèles : le mode automatique utilise les noms intégrés à omega.",
		"Noch kein Modellkatalog: der automatische Modus benutzt die in omega eingebauten Namen.",
		"Ainda não há catálogo de modelos: o modo automático usa os nomes incluídos no omega.",
	},
	"models.off": {
		"The model catalogue is off (model_catalog = \"off\"): automatic mode uses the names built into omega.",
		"El catálogo de modelos está desactivado (model_catalog = \"off\"): el modo automático usa los nombres incluidos en omega.",
		"Le catalogue de modèles est désactivé (model_catalog = \"off\") : le mode automatique utilise les noms intégrés à omega.",
		"Der Modellkatalog ist aus (model_catalog = \"off\"): der automatische Modus benutzt die in omega eingebauten Namen.",
		"O catálogo de modelos está desativado (model_catalog = \"off\"): o modo automático usa os nomes incluídos no omega.",
	},
	"models.auto": {
		"Automatic mode: %s for routine work, %s when a step fails and for fix.",
		"Modo automático: %s para lo rutinario, %s cuando un paso falla y en fix.",
		"Mode automatique : %s pour la routine, %s quand une étape échoue et pour fix.",
		"Automatischer Modus: %s für Routine, %s wenn ein Schritt scheitert und für fix.",
		"Modo automático: %s para o rotineiro, %s quando um passo falha e em fix.",
	},
	"models.fixed": {
		"The model is fixed to %s. Automatic mode would use %s and %s (omega model auto).",
		"El modelo está fijado en %s. El modo automático usaría %s y %s (omega model auto).",
		"Le modèle est fixé sur %s. Le mode automatique utiliserait %s et %s (omega model auto).",
		"Das Modell ist auf %s festgelegt. Der automatische Modus würde %s und %s benutzen (omega model auto).",
		"O modelo está fixado em %s. O modo automático usaria %s e %s (omega model auto).",
	},
	"models.since": {
		"These two have been the choice since %s.", "Estos dos son la elección desde el %s.", "Ces deux là sont le choix depuis le %s.",
		"Diese beiden sind die Wahl seit dem %s.", "Estes dois são a escolha desde %s.",
	},
	"models.fetch_failed": {
		"could not refresh the model catalogue: %v", "no se pudo actualizar el catálogo de modelos: %v",
		"impossible d'actualiser le catalogue de modèles : %v", "Modellkatalog konnte nicht aktualisiert werden: %v",
		"não foi possível atualizar o catálogo de modelos: %v",
	},
	"flag.refresh": {
		"download the model catalogue again and choose again", "descargar de nuevo el catálogo de modelos y volver a elegir",
		"télécharger à nouveau le catalogue de modèles et choisir à nouveau", "Modellkatalog neu laden und neu wählen",
		"descarregar de novo o catálogo de modelos e voltar a escolher",
	},
	"config.bad_catalog": {
		"model_catalog must be live or off", "model_catalog debe ser live u off", "model_catalog doit être live ou off",
		"model_catalog muss live oder off sein", "model_catalog deve ser live ou off",
	},
	"doctor.models_auto": {
		"models: automatic, %s → %s (catalogue of %s)", "modelos: automático, %s → %s (catálogo del %s)",
		"modèles : automatique, %s → %s (catalogue du %s)", "Modelle: automatisch, %s → %s (Katalog vom %s)",
		"modelos: automático, %s → %s (catálogo de %s)",
	},
	"doctor.models_builtin": {
		"models: automatic, %s → %s (built-in names; no catalogue)", "modelos: automático, %s → %s (nombres incluidos; sin catálogo)",
		"modèles : automatique, %s → %s (noms intégrés ; pas de catalogue)", "Modelle: automatisch, %s → %s (eingebaute Namen; kein Katalog)",
		"modelos: automático, %s → %s (nomes incluídos; sem catálogo)",
	},
}

func init() {
	for k, v := range devMessages {
		messages[k] = v
	}
}
