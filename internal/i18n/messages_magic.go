package i18n

// Strings for omega magic and its interactive permissions preflight.
var magicMessages = map[string][]string{
	"cmd.magic": {
		"Check permissions, then run the full ultra suite",
		"Comprobar permisos y ejecutar toda la suite ultra",
		"Vérifier les permissions puis lancer toute la suite ultra",
		"Rechte prüfen und die gesamte Ultra-Suite ausführen",
		"Verificar permissões e correr toda a suite ultra",
	},
	"cmd.magic_long": {
		"Verify that omega has every permission needed for a full pass (Full Disk Access, Automation, App Management on macOS, plus administrator and provider readiness), guide you through granting any that are missing, and then run the complete two-stage ultra suite: a deep read-only audit followed by one reviewable action plan.",
		"Comprueba primero que omega tenga todos los permisos necesarios (Acceso total al disco, Automatización y Gestión de apps en macOS, además de sudo y proveedor), te guía para conceder los que falten y ejecuta después toda la suite ultra en dos fases: auditoría profunda de solo lectura y un único plan revisable.",
		"Vérifie d'abord qu'omega dispose de toutes les permissions nécessaires (Accès complet au disque, Automatisation, Gestion d'apps sur macOS, plus sudo et fournisseur), vous guide pour accorder celles qui manquent, puis lance la suite ultra complète en deux étapes : audit approfondi en lecture seule puis plan d'action unique.",
		"Prüft zuerst, ob omega alle nötigen Berechtigungen hat (Festplattenvollzugriff, Automation, App-Verwaltung unter macOS sowie sudo und Anbieter), führt durch das Freigeben fehlender Rechte und startet dann die komplette zweistufige Ultra-Suite: tiefes schreibgeschütztes Audit und ein gemeinsamer Aktionsplan.",
		"Verifica primeiro se o omega tem todas as permissões necessárias (Acesso total ao disco, Automação e Gestão de apps no macOS, além de sudo e fornecedor), guia-o a conceder as que faltam e corre depois toda a suite ultra em duas fases: auditoria profunda só de leitura e um único plano revisável.",
	},
	"flag.magic_check": {
		"only verify permissions and exit without running the suite",
		"solo comprobar permisos y salir sin ejecutar la suite",
		"vérifier seulement les permissions et quitter sans lancer la suite",
		"nur Berechtigungen prüfen und ohne Suite beenden",
		"apenas verificar permissões e sair sem correr a suite",
	},
	"magic.intro": {
		"omega magic: permissions verified. Starting the full two-stage audit, then one plan you review and tick.",
		"omega magic: permisos comprobados. Empieza la auditoría completa de solo lectura y después un único plan para marcar.",
		"omega magic : permissions vérifiées. Lancement de l'audit complet en lecture seule, puis d'un plan unique à cocher.",
		"omega magic: Berechtigungen geprüft. Das vollständige schreibgeschützte Audit startet, danach ein Plan zum Abhaken.",
		"omega magic: permissões verificadas. A iniciar a auditoria completa só de leitura e depois um único plano para marcar.",
	},
	"magic.audit_title": {
		"Magic audit", "Auditoría magic", "Audit magic", "Magic-Audit", "Auditoria magic",
	},
	"magic.audit_note": {
		"read-only audit: nothing changes until you tick the plan",
		"auditoría de solo lectura: nada cambia hasta que marques el plan",
		"audit en lecture seule : rien ne change avant votre validation",
		"schreibgeschütztes Audit: nichts ändert sich, bis du abhakst",
		"auditoria só de leitura: nada muda até marcares o plano",
	},
	"magic.run_title": {
		"Magic plan", "Plan magic", "Plan magic", "Magic-Plan", "Plano magic",
	},
	"magic.run_note": {
		"carrying out only the actions you ticked",
		"ejecutando solo las acciones que marcaste",
		"exécution des seules actions cochées",
		"führt nur die abgehakten Aktionen aus",
		"a executar apenas as ações que marcaste",
	},
	"magic.preflight_title": {
		"Permissions check", "Comprobación de permisos", "Vérification des permissions", "Berechtigungsprüfung", "Verificação de permissões",
	},
	"magic.preflight_sub": {
		"before running the full suite",
		"antes de ejecutar la suite completa",
		"avant de lancer la suite complète",
		"vor dem Start der kompletten Suite",
		"antes de correr a suite completa",
	},
	"magic.preflight_ok": {
		"All required permissions are ready (%s).",
		"Todos los permisos necesarios están listos (%s).",
		"Toutes les permissions requises sont prêtes (%s).",
		"Alle nötigen Berechtigungen sind bereit (%s).",
		"Todas as permissões necessárias estão prontas (%s).",
	},
	"magic.preflight_missing": {
		"%d required permission(s) still missing or waiting for reopen.",
		"Faltan %d permiso(s) necesario(s) o requieren reabrir la app.",
		"%d permission(s) requise(s) manquante(s) ou en attente de redémarrage.",
		"%d erforderliche Berechtigung(en) fehlen noch oder warten auf Neustart.",
		"Faltam %d permissão(ões) necessária(s) ou aguardam reabertura.",
	},
	"magic.preflight_continue_ask": {
		"Some required permissions are missing. Continue running the suite anyway?",
		"Faltan algunos permisos necesarios. ¿Continuar con la suite igualmente?",
		"Certaines permissions requises manquent. Continuer la suite malgré tout ?",
		"Einige erforderliche Berechtigungen fehlen. Suite trotzdem starten?",
		"Faltam algumas permissões necessárias. Continuar a suite mesmo assim?",
	},
	"magic.preflight_cancelled": {
		"Stopped before the audit so you can grant the permissions (or reopen the terminal) and run omega magic again.",
		"Detenido antes de la auditoría para que concedas los permisos (o reabras el terminal) y vuelvas a ejecutar omega magic.",
		"Arrêté avant l'audit afin d'accorder les permissions (ou rouvrir le terminal) et relancer omega magic.",
		"Vor dem Audit gestoppt, damit du die Rechte freigeben (oder das Terminal neu öffnen) und omega magic erneut starten kannst.",
		"Parado antes da auditoria para concederes as permissões (ou reabrires o terminal) e voltares a correr omega magic.",
	},
	"magic.check_sudo_name": {
		"Administrator (sudo)", "Administrador (sudo)", "Administrateur (sudo)", "Administrator (sudo)", "Administrador (sudo)",
	},
	"magic.check_sudo_why": {
		"System updates, launch daemons and root-owned caches need sudo (asked once before the audit starts).",
		"Las actualizaciones del sistema, demonios y cachés de root necesitan sudo (se pide una sola vez al inicio).",
		"Les mises à jour système, daemons et caches root demandent sudo (demandé une seule fois au départ).",
		"Systemupdates, Daemons und Root-Caches brauchen sudo (wird einmal vor dem Audit abgefragt).",
		"Atualizações do sistema, daemons e caches de root precisam de sudo (pedido uma só vez no início).",
	},
	"magic.check_sudo_ready": {
		"passwordless", "sin contraseña", "sans mot de passe", "ohne Passwort", "sem palavra-passe",
	},
	"magic.check_sudo_prompt": {
		"will prompt once", "se pedirá una vez", "sera demandé une fois", "wird einmal abgefragt", "será pedido uma vez",
	},
	"magic.check_provider_name": {
		"AI provider (%s)", "Proveedor de IA (%s)", "Fournisseur IA (%s)", "KI-Anbieter (%s)", "Fornecedor de IA (%s)",
	},
	"magic.check_provider_why": {
		"omega magic runs the full deep audit on your configured provider's strongest models.",
		"omega magic ejecuta la auditoría profunda completa con los modelos más capaces de tu proveedor.",
		"omega magic lance l'audit complet avec les meilleurs modèles de votre fournisseur.",
		"omega magic führt das komplette Audit mit den stärksten Modellen deines Anbieters aus.",
		"omega magic corre a auditoria profunda completa nos modelos mais capazes do teu fornecedor.",
	},
	"magic.check_provider_hint": {
		"Run `omega setup` or `omega auth set %s` to save an API key.",
		"Ejecuta `omega setup` o `omega auth set %s` para guardar una API key.",
		"Lancez `omega setup` ou `omega auth set %s` pour enregistrer une clé API.",
		"Führe `omega setup` oder `omega auth set %s` aus, um einen API-Key zu speichern.",
		"Corre `omega setup` ou `omega auth set %s` para guardar uma API key.",
	},
	"magic.holder_system": {
		"System and setup", "Sistema y configuración", "Système et configuration", "System und Einrichtung", "Sistema e configuração",
	},
	"magic.need_tty": {
		"omega magic needs a terminal to check permissions and review the plan (use --check in scripts).",
		"omega magic necesita un terminal para comprobar permisos y revisar el plan (usa --check en scripts).",
		"omega magic a besoin d'un terminal pour vérifier les permissions et revoir le plan (utilisez --check dans un script).",
		"omega magic braucht ein Terminal zum Prüfen der Rechte und des Plans (nutze --check in Skripten).",
		"omega magic precisa de um terminal para verificar permissões e rever o plano (usa --check em scripts).",
	},

	// Preflight TUI labels & keys
	"preflight.list_head":    {"PERMISSIONS", "PERMISOS", "PERMISSIONS", "BERECHTIGUNGEN", "PERMISSÕES"},
	"preflight.detail_head":  {"SELECTED CHECK", "COMPROBACIÓN", "VÉRIFICATION", "AUSGEWÄHLTE PRÜFUNG", "VERIFICAÇÃO"},
	"preflight.why_head":     {"WHY IT IS NEEDED", "POR QUÉ HACE FALTA", "POURQUOI C'EST REQUIS", "WARUM NÖTIG", "PORQUE É NECESSÁRIO"},
	"preflight.how_head":     {"HOW TO GRANT", "CÓMO CONCEDERLO", "COMMENT ACCORDER", "SO WIRD ES FREIGEGEBEN", "COMO CONCEDER"},
	"preflight.holder_head":  {"PROCESS", "PROCESO", "PROCESSUS", "PROZESS", "PROCESSO"},
	"preflight.ready_all":    {"All %d required ready", "Los %d necesarios listos", "Les %d requis prêts", "Alle %d nötigen bereit", "Os %d necessários prontos"},
	"preflight.ready_some":   {"%d/%d required ready", "%d/%d necesarios listos", "%d/%d requis prêts", "%d/%d nötige bereit", "%d/%d necessários prontos"},
	"preflight.missing_tag":  {"%d missing", "%d faltan", "%d manquantes", "%d fehlen", "%d em falta"},
	"preflight.unknown_tag":  {"%d unverified", "%d sin verificar", "%d non vérifiées", "%d ungeprüft", "%d por verificar"},
	"preflight.stale_tag":    {"%d reopen", "%d reabrir", "%d à rouvrir", "%d neu öffnen", "%d reabrir"},
	"preflight.k_fix":        {"grant", "conceder", "accorder", "freigeben", "conceder"},
	"preflight.k_configure":  {"set key", "poner clave", "saisir clé", "Key setzen", "definir chave"},
	"preflight.k_fix_all":    {"fix all", "corregir todo", "tout régler", "alle lösen", "corrigir tudo"},
	"preflight.k_open":       {"settings", "ajustes", "réglages", "Einstellungen", "definições"},
	"preflight.k_reset":      {"reset", "restablecer", "réinitialiser", "zurücksetzen", "repor"},
	"preflight.k_recheck":    {"recheck", "reprobar", "revérifier", "neu prüfen", "reverificar"},
	"preflight.k_start":      {"start magic", "iniciar magic", "lancer magic", "magic starten", "iniciar magic"},
	"preflight.k_continue":   {"continue anyway", "continuar igual", "continuer quand même", "trotzdem starten", "continuar mesmo assim"},
	"preflight.k_save":       {"save", "guardar", "enregistrer", "speichern", "guardar"},
	"preflight.k_cancel":     {"cancel", "cancelar", "annuler", "abbrechen", "cancelar"},
	"preflight.k_quit":       {"quit", "salir", "quitter", "beenden", "sair"},
	"preflight.watching":     {"live check", "vigilando", "suivi en direct", "Live-Prüfung", "a monitorizar"},
	"preflight.rechecked":    {"Permissions rechecked.", "Permisos comprobados de nuevo.", "Permissions revérifiées.", "Berechtigungen neu geprüft.", "Permissões verificadas novamente."},
	"preflight.all_ready_ok": {"Everything required is granted — press enter to start omega magic.", "Todo lo necesario está concedido — pulsa enter para iniciar omega magic.", "Tout le nécessaire est accordé — appuyez sur entrée pour lancer omega magic.", "Alles Nötige ist freigegeben — drücke Enter für omega magic.", "Tudo o necessário está concedido — prime enter para iniciar omega magic."},
	"preflight.how_auto":     {"Press f or enter: omega will send a harmless System Events query so macOS opens its Automation prompt. Press x to reset a previous refusal, or o to open System Settings.", "Pulsa f o enter: omega enviará una consulta inocua a System Events para que macOS muestre el diálogo de Automatización. Pulsa x para restablecer un rechazo previo, u o para abrir Ajustes del Sistema.", "Appuyez sur f ou entrée : omega envoie une requête inoffensive à System Events pour ouvrir le dialogue macOS. Appuyez sur x pour réinitialiser un refus ou o pour ouvrir Réglages Système.", "Drücke f oder Enter: omega sendet eine harmlose Abfrage an System Events für den macOS-Dialog. Drücke x zum Zurücksetzen oder o für die Systemeinstellungen.", "Prime f ou enter: o omega envia uma consulta inofensiva ao System Events para abrir o diálogo do macOS. Prime x para repor uma recusa anterior ou o para abrir as Definições do Sistema."},
	"preflight.how_pane":     {"Press f or enter to open System Settings on this permission and reveal the app in Finder; toggle it on and omega will detect it automatically (or press r).", "Pulsa f o enter para abrir Ajustes del Sistema en este permiso y mostrar la app en Finder; actívala y omega lo detectará automáticamente (o pulsa r).", "Appuyez sur f ou entrée pour ouvrir Réglages Système et afficher l'app dans le Finder ; activez-la et omega le détectera automatiquement (ou appuyez sur r).", "Drücke f oder Enter, um Systemeinstellungen und Finder zu öffnen; aktiviere die App und omega erkennt es automatisch (oder drücke r).", "Prime f ou enter para abrir as Definições do Sistema e mostrar a app no Finder; ativa-a e o omega deteta-o automaticamente (ou prime r)."},
	"preflight.how_unknown_pane": {
		"omega cannot read this status until Full Disk Access is granted. Press f or enter to open System Settings on this permission and reveal the app in Finder.",
		"omega no puede leer este estado hasta tener Acceso total al disco. Pulsa f o enter para abrir Ajustes del Sistema en este permiso y mostrar la app en Finder.",
		"omega ne peut pas lire cet état sans l'accès complet au disque. Appuyez sur f ou entrée pour ouvrir Réglages Système et afficher l'app dans le Finder.",
		"omega kann diesen Status erst mit Festplattenvollzugriff lesen. Drücke f oder Enter, um Systemeinstellungen und Finder zu öffnen.",
		"O omega não consegue ler este estado sem Acesso total ao disco. Prime f ou enter para abrir as Definições do Sistema e mostrar a app no Finder.",
	},
	"preflight.how_reopen":  {"macOS lists this permission as granted, but the running app does not have it yet. Quit and reopen the app, then run omega magic again (press o to inspect System Settings).", "macOS ya muestra este permiso concedido, pero la app abierta aún no lo recibe. Ciérrala, vuelve a abrirla y ejecuta omega magic de nuevo (pulsa o para revisar Ajustes).", "macOS indique la permission accordée, mais l'app ouverte ne l'a pas encore. Quittez et rouvrez l'app, puis relancez omega magic (o pour ouvrir Réglages).", "macOS zeigt das Recht als erteilt, aber die laufende App hat es noch nicht. App schließen, neu öffnen und omega magic erneut starten (o für Systemeinstellungen).", "O macOS já mostra esta permissão concedida, mas a app aberta ainda não a tem. Fecha, reabre a app e corre omega magic novamente (prime o para abrir Definições)."},
	"preflight.how_ok":      {"This check is ready.", "Esta comprobación está lista.", "Cette vérification est prête.", "Diese Prüfung ist bereit.", "Esta verificação está pronta."},
	"preflight.how_ok_open": {"This permission is granted. Press o to open it in System Settings or x to reset it.", "Este permiso está concedido. Pulsa o para abrirlo en Ajustes del Sistema o x para restablecerlo.", "Cette permission est accordée. Appuyez sur o pour ouvrir Réglages Système ou x pour réinitialiser.", "Diese Berechtigung ist erteilt. Drücke o für Systemeinstellungen oder x zum Zurücksetzen.", "Esta permissão está concedida. Prime o para abrir nas Definições do Sistema ou x para repor."},
	"preflight.how_provider": {
		"Press f or enter to paste your %s API key directly here and save it securely (or press o to open the key page in your browser).",
		"Pulsa f o enter para pegar tu API key de %s directamente aquí y guardarla de forma segura (o pulsa o para abrir la página de claves en el navegador).",
		"Appuyez sur f ou entrée pour coller votre clé API %s ici et l'enregistrer en toute sécurité (ou o pour ouvrir la page des clés).",
		"Drücke f oder Enter, um deinen %s-API-Key direkt hier einzufügen und sicher zu speichern (oder o für die Key-Seite im Browser).",
		"Prime f ou enter para colar a tua API key de %s diretamente aqui e guardá-la em segurança (ou o para abrir a página de chaves no navegador).",
	},
	"preflight.provider_secret_hint": {
		"%s API key", "API key de %s", "Clé API %s", "%s API-Key", "API key de %s",
	},
	"preflight.secret_prompt": {
		"Paste API key", "Pega la API key", "Collez la clé API", "API-Key einfügen", "Cola a API key",
	},
	"preflight.secret_placeholder": {
		"paste key and press enter…", "pega la clave y pulsa enter…", "collez la clé puis entrée…", "Key einfügen und Enter…", "cola a chave e prime enter…",
	},
	"preflight.secret_keys": {
		"enter to save · esc to cancel", "enter guardar · esc cancelar", "entrée enregistrer · esc annuler", "Enter speichern · Esc abbrechen", "enter guardar · esc cancelar",
	},
	"preflight.reset_done": {
		"Reset %s for %s (tccutil reset). Press f or enter to grant it again.",
		"Restablecido %s para %s (tccutil reset). Pulsa f o enter para volver a concederlo.",
		"%s réinitialisé pour %s (tccutil reset). Appuyez sur f ou entrée pour l'accorder à nouveau.",
		"%s für %s zurückgesetzt (tccutil reset). Drücke f oder Enter, um es erneut zu erteilen.",
		"%s reposto para %s (tccutil reset). Prime f ou enter para voltar a conceder.",
	},
	"preflight.opened_url": {
		"Opened %s in your browser. Paste the key here with f or enter.",
		"Abierto %s en tu navegador. Pega aquí la clave con f o enter.",
		"%s ouvert dans le navigateur. Collez la clé ici avec f ou entrée.",
		"%s im Browser geöffnet. Füge den Key hier mit f oder Enter ein.",
		"%s aberto no navegador. Cola a chave aqui com f ou enter.",
	},
	"preflight.fix_all_provider": {
		"Next: paste your %s API key here (press enter).",
		"Siguiente: pega aquí tu API key de %s (pulsa enter).",
		"Suite : collez votre clé API %s ici (appuyez sur entrée).",
		"Als Nächstes: füge deinen %s-API-Key hier ein (Enter).",
		"Seguinte: cola aqui a tua API key de %s (prime enter).",
	},
}

func init() {
	for k, v := range magicMessages {
		messages[k] = v
	}
}
