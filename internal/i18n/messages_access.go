package i18n

// Messages of omega mac access: the macOS permissions omega needs for
// itself. Same order as messages: en, es, fr, de, pt.
var accessMessages = map[string][]string{
	"cmd.mac_access": {
		"The macOS permissions omega needs, checked and set up",
		"Los permisos de macOS que omega necesita: revisar y dar",
		"Les autorisations macOS d'omega : vérifier et régler",
		"omegas macOS-Berechtigungen prüfen und einrichten",
		"As permissões do macOS do omega: verificar e configurar",
	},
	"cmd.mac_access_more": {
		`macOS gives a permission to the app that runs omega (your terminal, or omega's window), and to the
scheduled job by itself. This lists each permission omega uses, who needs it and whether it is on,
without changing anything. In a terminal it then helps with what is missing: it has macOS show its
own dialog for Automation, and for the rest opens the right pane of System Settings and shows the app
in Finder to drag into the list. omega never writes a permission into the privacy database.`,
		`macOS da cada permiso a la app que ejecuta omega (tu terminal o la ventana de omega), y a la tarea
programada por separado. Esto lista cada permiso que usa omega, quién lo necesita y si está activado,
sin cambiar nada. En una terminal ayuda después con lo que falta: hace que macOS muestre su propia
ventana para Automatización y, para el resto, abre el panel justo de Ajustes del Sistema y muestra la
app en Finder para arrastrarla a la lista. omega nunca escribe un permiso en la base de datos de privacidad.`,
		`macOS donne chaque autorisation à l'app qui exécute omega (votre terminal ou la fenêtre d'omega), et à
la tâche planifiée séparément. Ceci liste chaque autorisation qu'omega utilise, qui en a besoin et si elle
est activée, sans rien changer. Dans un terminal, il aide ensuite pour ce qui manque : macOS affiche sa
propre fenêtre pour l'Automatisation et, pour le reste, omega ouvre le bon volet de Réglages Système et
montre l'app dans le Finder pour la glisser dans la liste. omega n'écrit jamais d'autorisation dans la base de confidentialité.`,
		`macOS gibt jede Berechtigung der App, die omega ausführt (dein Terminal oder omegas Fenster), und dem
geplanten Job eigens. Dies listet jede Berechtigung, die omega nutzt, wer sie braucht und ob sie aktiv ist,
ohne etwas zu ändern. In einem Terminal hilft es danach mit dem, was fehlt: Für Automation zeigt macOS
seinen eigenen Dialog, für den Rest öffnet omega den richtigen Bereich der Systemeinstellungen und zeigt
die App im Finder, um sie in die Liste zu ziehen. omega schreibt nie eine Berechtigung in die Datenschutz-Datenbank.`,
		`O macOS dá cada permissão à app que executa o omega (o teu terminal ou a janela do omega), e à tarefa
agendada à parte. Isto lista cada permissão que o omega usa, quem precisa dela e se está ativa, sem mudar
nada. Num terminal ajuda depois com o que falta: faz o macOS mostrar a sua própria janela para Automação
e, para o resto, abre o painel certo das Definições do Sistema e mostra a app no Finder para a arrastar
para a lista. O omega nunca escreve uma permissão na base de dados de privacidade.`,
	},
	"flag.access_check": {
		"only report; exit status 1 when a permission omega needs is missing",
		"solo informar; estado de salida 1 si falta un permiso que omega necesita",
		"seulement signaler ; code de sortie 1 s'il manque une autorisation nécessaire",
		"nur berichten; Exit-Status 1, wenn eine nötige Berechtigung fehlt",
		"só informar; estado de saída 1 se faltar uma permissão de que o omega precisa",
	},
	"flag.access_json": {
		"print the checks as JSON", "mostrar las comprobaciones en JSON", "afficher les vérifications en JSON",
		"die Prüfungen als JSON ausgeben", "mostrar as verificações em JSON",
	},
	"access.all_ok": {
		"omega has every macOS permission it needs.", "omega tiene todos los permisos de macOS que necesita.",
		"omega a toutes les autorisations macOS dont il a besoin.", "omega hat alle macOS-Berechtigungen, die es braucht.",
		"O omega tem todas as permissões do macOS de que precisa.",
	},
	"access.why.fda": {
		"privacy database, Mail and Safari caches, ~/Library/Containers",
		"base de datos de privacidad, cachés de Mail y Safari, ~/Library/Containers",
		"base de confidentialité, caches de Mail et Safari, ~/Library/Containers",
		"Datenschutz-Datenbank, Caches von Mail und Safari, ~/Library/Containers",
		"base de dados de privacidade, caches do Mail e do Safari, ~/Library/Containers",
	},
	"access.why.fda_job": {
		"cleaning the protected caches when nobody is there",
		"limpiar las cachés protegidas cuando no hay nadie",
		"nettoyer les caches protégés quand personne n'est là",
		"geschützte Caches bereinigen, wenn niemand da ist",
		"limpar as caches protegidas quando não há ninguém",
	},
	"access.why.automation": {
		"listing and removing login items", "listar y quitar ítems de inicio de sesión", "lister et retirer les éléments d'ouverture",
		"Anmeldeobjekte auflisten und entfernen", "listar e remover itens de início de sessão",
	},
	"access.why.apps": {
		"updating and removing apps of other developers", "actualizar y quitar apps de otros desarrolladores",
		"mettre à jour et supprimer les apps d'autres développeurs", "Apps anderer Entwickler aktualisieren und entfernen",
		"atualizar e remover apps de outros programadores",
	},
	"access.why.devtools": {
		"optional: updates and builds skip macOS's malware scan", "opcional: actualizaciones y compilaciones sin el escaneo de malware de macOS",
		"facultatif : mises à jour et compilations sans l'analyse antimalware de macOS", "optional: Updates und Builds ohne den Malware-Scan von macOS",
		"opcional: atualizações e compilações sem a análise de malware do macOS",
	},
	"access.state.granted":  {"on", "activado", "activée", "aktiv", "ativa"},
	"access.state.missing":  {"missing", "falta", "manquante", "fehlt", "em falta"},
	"access.state.unknown":  {"cannot tell", "no se sabe", "inconnu", "unbekannt", "desconhecido"},
	"access.state.optional": {"off", "desactivado", "désactivée", "aus", "desativada"},
	"access.holder.terminal_current": {
		"%s — runs this omega", "%s — ejecuta este omega", "%s — exécute cet omega", "%s — führt dieses omega aus", "%s — executa este omega",
	},
	"access.holder.terminal": {
		"%s — terminal", "%s — terminal", "%s — terminal", "%s — Terminal", "%s — terminal",
	},
	"access.holder.app_current": {
		"%s — omega's window, runs this omega", "%s — la ventana de omega, ejecuta este omega", "%s — la fenêtre d'omega, exécute cet omega",
		"%s — omegas Fenster, führt dieses omega aus", "%s — a janela do omega, executa este omega",
	},
	"access.holder.app": {
		"%s — omega's window", "%s — la ventana de omega", "%s — la fenêtre d'omega", "%s — omegas Fenster", "%s — a janela do omega",
	},
	"access.holder.job_current": {
		"%s — scheduled maintenance, runs this omega", "%s — mantenimiento programado, ejecuta este omega",
		"%s — maintenance planifiée, exécute cet omega", "%s — geplante Wartung, führt dieses omega aus",
		"%s — manutenção agendada, executa este omega",
	},
	"access.holder.job": {
		"%s — scheduled maintenance", "%s — mantenimiento programado", "%s — maintenance planifiée", "%s — geplante Wartung", "%s — manutenção agendada",
	},
	"access.stale": {
		"System Settings shows it on for %s, yet this omega is still blocked: quit %[1]s and open it again. If it stays blocked, something sandboxes omega (an AI agent's sandbox, for example).",
		"Ajustes del Sistema lo muestra activado para %s, pero este omega sigue bloqueado: cierra %[1]s y vuelve a abrirlo. Si sigue bloqueado, algo ejecuta omega en un entorno aislado (el sandbox de un agente de IA, por ejemplo).",
		"Réglages Système l'affiche activée pour %s, mais cet omega reste bloqué : quittez %[1]s et rouvrez-le. S'il reste bloqué, quelque chose isole omega (le bac à sable d'un agent IA, par exemple).",
		"Die Systemeinstellungen zeigen sie für %s als aktiv, doch dieses omega ist weiter blockiert: Beende %[1]s und öffne es neu. Bleibt es blockiert, läuft omega in einer Sandbox (etwa der eines KI-Agenten).",
		"As Definições do Sistema mostram-na ativa para %s, mas este omega continua bloqueado: fecha %[1]s e volta a abri-lo. Se continuar bloqueado, algo executa o omega numa sandbox (a de um agente de IA, por exemplo).",
	},
	"access.unknown_fda": {
		"Readable only with Full Disk Access.", "Solo se puede leer con Acceso total al disco.", "Lisible seulement avec l'accès complet au disque.",
		"Nur mit Festplattenvollzugriff lesbar.", "Só se pode ler com Acesso total ao disco.",
	},
	"access.job_cellar": {
		"macOS records this binary by its path, which Homebrew changes with every upgrade: grant it again after `brew upgrade omega`.",
		"macOS guarda este binario por su ruta, que Homebrew cambia en cada actualización: vuelve a darlo tras `brew upgrade omega`.",
		"macOS enregistre ce binaire par son chemin, que Homebrew change à chaque mise à jour : redonnez-la après `brew upgrade omega`.",
		"macOS speichert dieses Programm über seinen Pfad, den Homebrew bei jedem Upgrade ändert: Nach `brew upgrade omega` erneut erteilen.",
		"O macOS guarda este binário pelo seu caminho, que o Homebrew muda em cada atualização: volta a dá-la depois de `brew upgrade omega`.",
	},
	"access.setup_automation": {
		"Have macOS ask whether %s may control System Events? omega only asks it its name",
		"¿Hacer que macOS pregunte si %s puede controlar System Events? omega solo le pregunta su nombre",
		"Faire demander par macOS si %s peut contrôler System Events ? omega lui demande seulement son nom",
		"macOS fragen lassen, ob %s System Events steuern darf? omega fragt nur nach dessen Namen",
		"Fazer o macOS perguntar se %s pode controlar o System Events? O omega só lhe pergunta o nome",
	},
	"access.setup_automation_reset": {
		"%s was refused Automation before. Forget its earlier Automation answers (tccutil reset) so macOS asks again?",
		"A %s se le negó Automatización antes. ¿Olvidar sus respuestas anteriores de Automatización (tccutil reset) para que macOS vuelva a preguntar?",
		"L'Automatisation a déjà été refusée à %s. Oublier ses réponses précédentes (tccutil reset) pour que macOS redemande ?",
		"%s wurde Automation schon verweigert. Seine früheren Antworten vergessen (tccutil reset), damit macOS erneut fragt?",
		"A Automação já foi negada a %s. Esquecer as respostas anteriores (tccutil reset) para que o macOS volte a perguntar?",
	},
	"access.automation_refused": {
		"Not allowed: %s cannot control System Events. Run omega mac access again to be asked once more.",
		"No permitido: %s no puede controlar System Events. Vuelve a lanzar omega mac access para que te lo pregunte otra vez.",
		"Refusé : %s ne peut pas contrôler System Events. Relancez omega mac access pour être de nouveau sollicité.",
		"Nicht erlaubt: %s darf System Events nicht steuern. Starte omega mac access erneut, um noch einmal gefragt zu werden.",
		"Não permitido: %s não pode controlar o System Events. Volta a correr omega mac access para te perguntar outra vez.",
	},
	"access.skipped": {
		"%s left as it is.", "%s se queda como está.", "%s reste telle quelle.", "%s bleibt, wie es ist.", "%s fica como está.",
	},
	"access.now_granted": {
		"%s is on for %s.", "%s está activado para %s.", "%s est activée pour %s.", "%s ist für %s aktiv.", "%s está ativa para %s.",
	},
	"access.setup_pane": {
		"Open System Settings on %s and show %s in Finder?", "¿Abrir Ajustes del Sistema en %s y mostrar %s en Finder?",
		"Ouvrir Réglages Système sur %s et montrer %s dans le Finder ?", "Die Systemeinstellungen bei %s öffnen und %s im Finder zeigen?",
		"Abrir as Definições do Sistema em %s e mostrar %s no Finder?",
	},
	"access.setup_drag": {
		"Turn on %s for %s. If it is not in the list, drag it from the Finder window into the list.",
		"Activa %s para %s. Si no está en la lista, arrástralo desde la ventana de Finder a la lista.",
		"Activez %s pour %s. S'il n'est pas dans la liste, glissez-le depuis la fenêtre du Finder dans la liste.",
		"Aktiviere %s für %s. Fehlt es in der Liste, zieh es aus dem Finder-Fenster in die Liste.",
		"Ativa %s para %s. Se não estiver na lista, arrasta-o da janela do Finder para a lista.",
	},
	"access.setup_plus": {
		"Turn on %s for %s. If it is not in the list, add it with +.",
		"Activa %s para %s. Si no está en la lista, añádelo con +.",
		"Activez %s pour %s. S'il n'est pas dans la liste, ajoutez-le avec +.",
		"Aktiviere %s für %s. Fehlt es in der Liste, füge es mit + hinzu.",
		"Ativa %s para %s. Se não estiver na lista, adiciona-o com +.",
	},
	"access.setup_wait": {
		"Press Enter when it is on (s to skip)", "Pulsa Intro cuando esté activado (s para saltar)", "Appuyez sur Entrée quand c'est fait (s pour passer)",
		"Drücke Enter, wenn es aktiv ist (s zum Überspringen)", "Carrega em Enter quando estiver ativa (s para saltar)",
	},
	"access.reopen": {
		"Full Disk Access reaches %s once it is quit and opened again: reopen it and run omega mac access to check.",
		"El Acceso total al disco llega a %s cuando se cierra y se vuelve a abrir: reábrelo y lanza omega mac access para comprobarlo.",
		"L'accès complet au disque s'applique à %s une fois quitté et rouvert : rouvrez-le et lancez omega mac access pour vérifier.",
		"Festplattenvollzugriff wirkt für %s erst nach Beenden und erneutem Öffnen: Öffne es neu und starte omega mac access zur Prüfung.",
		"O Acesso total ao disco chega a %s quando é fechado e aberto de novo: volta a abri-lo e corre omega mac access para verificar.",
	},
	"access.cannot_verify": {
		"omega cannot read whether %s is on now: it needs Full Disk Access first.",
		"omega no puede leer si %s está activado: antes necesita Acceso total al disco.",
		"omega ne peut pas lire si %s est activée : il lui faut d'abord l'accès complet au disque.",
		"omega kann nicht lesen, ob %s aktiv ist: Dafür braucht es zuerst Festplattenvollzugriff.",
		"O omega não consegue ler se %s está ativa: primeiro precisa de Acesso total ao disco.",
	},
	"access.still_missing": {
		"%s is still off for %s.", "%s sigue desactivado para %s.", "%s est toujours désactivée pour %s.",
		"%s ist für %s weiterhin aus.", "%s continua desativada para %s.",
	},
	"doctor.access_ok": {
		"macOS: %s has the permissions omega needs", "macOS: %s tiene los permisos que omega necesita",
		"macOS : %s a les autorisations dont omega a besoin", "macOS: %s hat die Berechtigungen, die omega braucht",
		"macOS: %s tem as permissões de que o omega precisa",
	},
	"doctor.access_missing": {
		"macOS: %s lacks %s; omega mac access sets it up", "macOS: a %s le falta %s; omega mac access lo configura",
		"macOS : il manque %[2]s à %[1]s ; omega mac access le configure", "macOS: %s fehlt %s; omega mac access richtet es ein",
		"macOS: falta %[2]s a %[1]s; o omega mac access configura-o",
	},
	"doctor.access_unknown": {
		"macOS: cannot tell whether %s has %s; see omega mac access", "macOS: no se sabe si %s tiene %s; mira omega mac access",
		"macOS : impossible de savoir si %s a %s ; voir omega mac access", "macOS: unklar, ob %s %s hat; siehe omega mac access",
		"macOS: não se sabe se %s tem %s; vê omega mac access",
	},
}

func init() {
	for k, v := range accessMessages {
		messages[k] = v
	}
}
