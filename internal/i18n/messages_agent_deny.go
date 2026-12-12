package i18n

func init() {
	for k, v := range agentDenyMessages {
		messages[k] = v
	}
}

// Agent denial strings: shown in the UI and returned to the model.
var agentDenyMessages = map[string][]string{
	"agent.deny.blocked": {
		"Blocked by omega's safety policy; this command can never run.",
		"Bloqueado por la política de seguridad de omega; este comando no puede ejecutarse nunca.",
		"Bloqué par la politique de sécurité d'omega ; cette commande ne peut jamais s'exécuter.",
		"Von omegas Sicherheitsrichtlinie blockiert; dieser Befehl kann niemals laufen.",
		"Bloqueado pela política de segurança do omega; este comando nunca pode correr.",
	},
	"agent.deny.ultra_audit": {
		"omega ultra audit: nothing changes during the audit, so this was not run. Add it to the plan with plan_actions (this same call as a step) and go on with the audit.",
		"auditoría omega ultra: durante la auditoría no cambia nada, así que no se ejecutó. Añádelo al plan con plan_actions (esta misma llamada como paso) y sigue con la auditoría.",
		"audit omega ultra : rien ne change pendant l'audit, donc ce n'a pas été exécuté. Ajoutez-le au plan avec plan_actions (cet appel comme étape) et poursuivez l'audit.",
		"omega-ultra-Audit: während des Audits ändert sich nichts, deshalb wurde dies nicht ausgeführt. Mit plan_actions zum Plan hinzufügen (derselbe Aufruf als Schritt) und mit dem Audit fortfahren.",
		"auditoria omega ultra: durante a auditoria nada muda, por isso não foi executado. Acrescenta ao plano com plan_actions (esta mesma chamada como passo) e continua a auditoria.",
	},
	"agent.deny.read_only": {
		"Read-only mode: this action would change the system and was rejected. Offer it to the user with propose_actions instead.",
		"Modo solo lectura: esta acción cambiaría el sistema y se rechazó. Ofrece al usuario propose_actions en su lugar.",
		"Mode lecture seule : cette action modifierait le système et a été refusée. Proposez-la à l'utilisateur avec propose_actions.",
		"Nur-Lese-Modus: diese Aktion würde das System ändern und wurde abgelehnt. Bieten Sie propose_actions stattdessen an.",
		"Modo só de leitura: esta ação alteraria o sistema e foi recusada. Oferece propose_actions em alternativa.",
	},
	"agent.deny.unattended_cmd": {
		"Unattended run: this command changes %s, which is how the user set up this machine, not upkeep, so it was not run. Do not retry it or an equivalent; put it in your summary as a suggestion for the user. Updates and cleanups go through run_step, whose steps leave out what needs a person.",
		"Ejecución desatendida: este comando cambia %s, la configuración del usuario y no mantenimiento, así que no se ejecutó. No lo reintentes ni un equivalente; ponlo en el resumen como sugerencia. Las actualizaciones y limpiezas van con run_step.",
		"Exécution sans surveillance : cette commande modifie %s, la configuration de l'utilisateur et non l'entretien, donc elle n'a pas été exécutée. Ne réessayez pas ; mettez-la dans le résumé comme suggestion. Mises à jour et nettoyages passent par run_step.",
		"Unbeaufsichtigter Lauf: dieser Befehl ändert %s (Benutzereinrichtung, nicht Wartung) und wurde nicht ausgeführt. Nicht erneut versuchen; als Vorschlag ins Resümee. Updates und Aufräumen über run_step.",
		"Execução não assistida: este comando altera %s, a configuração do utilizador e não manutenção, por isso não foi executado. Não tentes de novo; põe no resumo como sugestão. Atualizações e limpezas usam run_step.",
	},
	"agent.deny.unattended_personal": {
		"Unattended run: %s is how the user arranged this machine, not maintenance, so it was left as it is. Do not retry it or an equivalent; mention it in your summary as a suggestion for the user.",
		"Ejecución desatendida: %s es la configuración del usuario, no mantenimiento, así que se dejó como estaba. No reintentes; menciónalo en el resumen como sugerencia.",
		"Exécution sans surveillance : %s est l'arrangement de l'utilisateur, pas de l'entretien, donc laissé tel quel. Ne réessayez pas ; mentionnez-le dans le résumé.",
		"Unbeaufsichtigter Lauf: %s ist Benutzereinrichtung, nicht Wartung, daher unverändert. Nicht erneut versuchen; im Resümee erwähnen.",
		"Execução não assistida: %s é configuração do utilizador, não manutenção, por isso ficou como estava. Não tentes de novo; menciona no resumo.",
	},
	"agent.deny.unattended_always": {
		"Unattended run: this action always needs a person (it deletes data the user may want to keep, or changes what the machine runs at login), so it was skipped. Do not retry it; list it in your summary as something to do by hand.",
		"Ejecución desatendida: esta acción siempre necesita a alguien (borra datos que el usuario puede querer o cambia el inicio de sesión), así que se omitió. No reintentes; indícalo en el resumen para hacerlo a mano.",
		"Exécution sans surveillance : cette action demande toujours une personne (supprime des données ou change le démarrage), donc ignorée. Ne réessayez pas ; listez-la dans le résumé.",
		"Unbeaufsichtigter Lauf: diese Aktion braucht immer eine Person (löscht Daten oder ändert den Login), daher übersprungen. Nicht erneut; im Resümee zum manuellen Erledigen.",
		"Execução não assistida: esta ação precisa sempre de alguém (apaga dados ou altera o início de sessão), por isso foi saltada. Não tentes de novo; lista no resumo.",
	},
	"agent.deny.user_denied": {
		"The user denied this action. Do not retry it or an equivalent; carry on with the rest.",
		"El usuario rechazó esta acción. No la reintentes ni un equivalente; continúa con el resto.",
		"L'utilisateur a refusé cette action. Ne réessayez pas ; continuez avec le reste.",
		"Der Benutzer hat abgelehnt. Nicht erneut versuchen; mit dem Rest fortfahren.",
		"O utilizador recusou esta ação. Não tentes de novo; continua com o resto.",
	},
	"agent.deny.cancelled": {
		"cancelled",
		"cancelado",
		"annulé",
		"abgebrochen",
		"cancelado",
	},
	"agent.deny.unattended_tool": {
		"Unattended run: %s. That is how the user set up this machine, not upkeep, so it was left as it is. Do not retry it or an equivalent command; put it in your summary as a suggestion the user can apply themselves.",
		"Ejecución desatendida: %s. Es la configuración del usuario, no mantenimiento, así que se dejó como estaba. No reintentes; sugiérelo en el resumen.",
		"Exécution sans surveillance : %s. C'est l'arrangement de l'utilisateur, pas l'entretien, donc laissé tel quel. Ne réessayez pas ; suggestion dans le résumé.",
		"Unbeaufsichtigter Lauf: %s. Benutzereinrichtung, nicht Wartung, daher unverändert. Nicht erneut; als Vorschlag ins Resümee.",
		"Execução não assistida: %s. Configuração do utilizador, não manutenção, por isso ficou igual. Não tentes de novo; sugere no resumo.",
	},
	"agent.deny.unattended_settings": {
		"Unattended run: nobody is at the screen, so System Settings was not opened. Put this link in your summary for the user to open: %s",
		"Ejecución desatendida: no hay nadie ante la pantalla, así que no se abrió Ajustes del sistema. Pon este enlace en el resumen para el usuario: %s",
		"Exécution sans surveillance : personne devant l'écran, Réglages système non ouverts. Mettez ce lien dans le résumé : %s",
		"Unbeaufsichtigter Lauf: niemand am Bildschirm, Systemeinstellungen nicht geöffnet. Link ins Resümee: %s",
		"Execução não assistida: ninguém no ecrã, Definições do sistema não abertas. Põe esta ligação no resumo: %s",
	},
	"agent.deny.unattended_mac_personal": {
		"Unattended run: %s is how the user arranged this machine, not maintenance, so it was left as it is. Do not retry it or an equivalent; mention it in your summary as a suggestion. The user can apply it by running omega mac themselves, where a person answers the cards (it is refused only in unattended runs).",
		"Ejecución desatendida: %s es la configuración del usuario, no mantenimiento. No reintentes; sugiérelo en el resumen. El usuario puede usar omega mac con alguien que responda las tarjetas.",
		"Exécution sans surveillance : %s est l'arrangement de l'utilisateur. Ne réessayez pas ; suggestion dans le résumé. L'utilisateur peut lancer omega mac avec quelqu'un pour répondre aux cartes.",
		"Unbeaufsichtigter Lauf: %s ist Benutzereinrichtung. Nicht erneut; im Resümee. Der Benutzer kann omega mac mit Antworten auf die Karten ausführen.",
		"Execução não assistida: %s é configuração do utilizador. Não tentes de novo; sugere no resumo. O utilizador pode correr omega mac com alguém a responder aos cartões.",
	},
	"agent.deny.unattended_mac_change": {
		"Unattended run: %s removes an app, stops software the user installed from starting, or resets a permission for every app, which needs a person, so it was not done. Do not retry it; list it in your summary as a suggestion for the user.",
		"Ejecución desatendida: %s quita una app, impide software del usuario o restablece permisos para todas las apps; hace falta una persona. No reintentes; indícalo en el resumen.",
		"Exécution sans surveillance : %s retire une app, arrête un logiciel ou réinitialise des permissions ; une personne est nécessaire. Ne réessayez pas ; listez dans le résumé.",
		"Unbeaufsichtigter Lauf: %s entfernt eine App, stoppt Software oder setzt Berechtigungen zurück; braucht eine Person. Nicht erneut; im Resümee.",
		"Execução não assistida: %s remove uma app, pára software do utilizador ou repõe permissões; precisa de alguém. Não tentes de novo; lista no resumo.",
	},
	"agent.upkeep.what.write_file": {
		"a configuration file", "un archivo de configuración", "un fichier de configuration", "eine Konfigurationsdatei", "um ficheiro de configuração",
	},
	"agent.upkeep.what.mac_change": {
		"what runs on the Mac (login and background items, the menu bar, the Dock, shortcuts, apps, permissions)",
		"lo que se ejecuta en el Mac (elementos de inicio, barra de menú, Dock, atajos, apps, permisos)",
		"ce qui tourne sur le Mac (ouverture, barre de menus, Dock, raccourcis, apps, permissions)",
		"was auf dem Mac läuft (Login, Menüleiste, Dock, Apps, Berechtigungen)",
		"o que corre no Mac (início de sessão, Dock, apps, permissões)",
	},
	"agent.upkeep.what.mac_policy": {
		"the rules in mac.toml", "las reglas en mac.toml", "les règles dans mac.toml", "die Regeln in mac.toml", "as regras em mac.toml",
	},
	"agent.upkeep.what.mac_undo": {
		"a change the user made with omega mac", "un cambio que el usuario hizo con omega mac", "un changement fait par l'utilisateur avec omega mac", "eine Änderung des Benutzers mit omega mac", "uma alteração do utilizador com omega mac",
	},
	"agent.upkeep.what.dev_install": {
		"the installed language versions", "las versiones de lenguaje instaladas", "les versions de langages installées", "die installierten Sprachversionen", "as versões de linguagem instaladas",
	},
	"agent.upkeep.what.dev_activate": {
		"the active language versions", "las versiones de lenguaje activas", "les versions de langages actives", "die aktiven Sprachversionen", "as versões de linguagem ativas",
	},
	"agent.upkeep.what.omega_settings": {
		"omega's own settings", "la configuración de omega", "les réglages d'omega", "omegas eigene Einstellungen", "as definições do omega",
	},
	"agent.upkeep.step.trash": {
		"emptying the Trash deletes the user's files for good",
		"vaciar la Papelera borra los archivos del usuario para siempre",
		"vider la Corbeille supprime définitivement les fichiers",
		"den Papierkorb leeren löscht die Dateien endgültig",
		"esvaziar o Lixo apaga os ficheiros do utilizador para sempre",
	},
	"agent.upkeep.step.mole-optimize": {
		"Mole's optimize repairs login items, background services, preferences and the saved windows of apps, which is how the user set up the Mac",
		"optimize de Mole repara elementos de inicio y preferencias, la configuración del usuario en el Mac",
		"l'optimisation de Mole répare l'ouverture et les préférences, configuration de l'utilisateur",
		"Moles optimize repariert Login und Einstellungen, Benutzereinrichtung am Mac",
		"optimize do Mole repara início de sessão e preferências no Mac",
	},
	"agent.upkeep.step.brew-greedy": {
		"it upgrades the apps that update themselves, quitting them while they are open",
		"actualiza apps que se actualizan solas, cerrándolas si están abiertas",
		"met à jour des apps qui se mettent à jour seules, en les fermant",
		"aktualisiert Apps, die sich selbst updaten, und beendet sie",
		"atualiza apps que se atualizam sozinhas, fechando-as",
	},
	"agent.upkeep.step.topgrade": {
		"topgrade upgrades every app with its own steps, which quit open apps and remove login items without omega's checks; the catalogue steps do the same upkeep with them",
		"topgrade actualiza cada app a su manera, cerrando apps y quitando inicios sin las comprobaciones de omega",
		"topgrade met à jour chaque app à sa façon, sans les contrôles d'omega",
		"topgrade aktualisiert jede App eigenständig, ohne omegas Prüfungen",
		"topgrade atualiza cada app à sua maneira, sem as verificações do omega",
	},
}
