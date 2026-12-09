package i18n

// Strings for the mascot's live readout: what it is doing, and what it says
// about the work as it happens.
var pulseMessages = map[string][]string{
	"pulse.do.idle":   {"standing by", "en espera", "en veille", "bereit", "em espera"},
	"pulse.do.think":  {"thinking", "pensando", "réflexion", "denkt nach", "a pensar"},
	"pulse.do.scan":   {"scanning", "analizando", "analyse", "analysiert", "a analisar"},
	"pulse.do.clean":  {"cleaning", "limpiando", "nettoyage", "bereinigt", "a limpar"},
	"pulse.do.update": {"updating", "actualizando", "mise à jour", "aktualisiert", "a atualizar"},
	"pulse.do.net":    {"fetching", "consultando", "requête", "ruft ab", "a consultar"},
	"pulse.do.box":    {"containers", "contenedores", "conteneurs", "Container", "contentores"},
	"pulse.do.build":  {"building", "compilando", "compilation", "baut", "a compilar"},
	"pulse.do.system": {"system", "sistema", "système", "System", "sistema"},
	"pulse.do.work":   {"working", "trabajando", "travail", "arbeitet", "a trabalhar"},
	"pulse.do.done":   {"done", "listo", "terminé", "fertig", "concluído"},

	"uix.waiting_you": {"waiting for you", "esperándote", "attend votre réponse", "wartet auf dich", "à espera de ti"},

	"pulse.ran": {"%d ran", "%d ejecutados", "%d exécutés", "%d ausgeführt", "%d executados"},
	"pulse.found": {
		"%s found", "%s localizados", "%s repérés", "%s gefunden", "%s encontrados",
	},
	"pulse.eta": {"~%s left", "faltan ~%s", "~%s restantes", "noch ~%s", "faltam ~%s"},

	"pulse.fail": {
		"%s failed (exit %d). I note it and move on.",
		"%s falló (código %d). Lo anoto y sigo.",
		"%s a échoué (code %d). Je le note et je continue.",
		"%s ist fehlgeschlagen (Code %d). Ich notiere es und mache weiter.",
		"%s falhou (código %d). Anoto e sigo.",
	},
	"pulse.fail_streak": {
		"%d failures in a row. I keep going, but the log is worth a look.",
		"%d fallos seguidos. Sigo, pero conviene mirar el registro.",
		"%d échecs de suite. Je continue, mais le journal mérite un coup d'œil.",
		"%d Fehler in Folge. Ich mache weiter, aber ein Blick ins Protokoll lohnt sich.",
		"%d falhas seguidas. Continuo, mas vale a pena ver o registo.",
	},
	"pulse.denied": {
		"%s needs a person to approve it. Skipped and kept for the report.",
		"%s necesita que una persona lo apruebe. Omitido y guardado para el informe.",
		"%s demande l'accord d'une personne. Ignoré et gardé pour le rapport.",
		"%s braucht die Freigabe einer Person. Übersprungen und für den Bericht vermerkt.",
		"%s precisa da aprovação de uma pessoa. Ignorado e guardado para o relatório.",
	},
	"pulse.found_react": {
		"+%s found since the last check.",
		"+%s localizados desde la última comprobación.",
		"+%s repérés depuis la dernière vérification.",
		"+%s seit der letzten Prüfung gefunden.",
		"+%s encontrados desde a última verificação.",
	},
	"pulse.slow": {
		"%s is still going after %s. Slow, not stuck.",
		"%s sigue tras %s. Lento, no atascado.",
		"%s continue après %s. Lent, pas bloqué.",
		"%s läuft nach %s noch. Langsam, nicht festgefahren.",
		"%s continua após %s. Lento, não encravado.",
	},
	"pulse.silent": {
		"%s has printed nothing for %s. Still running.",
		"%s lleva %s sin escribir nada. Sigue en marcha.",
		"%s n'a rien affiché depuis %s. Toujours en cours.",
		"%s hat seit %s nichts ausgegeben. Läuft weiter.",
		"%s não escreve nada há %s. Continua em curso.",
	},
	"pulse.stage_ok": {
		"%s done: %d commands, %d failed.",
		"%s listo: %d comandos, %d fallidos.",
		"%s terminé : %d commandes, %d échouées.",
		"%s fertig: %d Befehle, %d fehlgeschlagen.",
		"%s concluído: %d comandos, %d falhados.",
	},
	"pulse.stage_bad": {
		"%s ended with errors. On to the next one.",
		"%s terminó con errores. Paso al siguiente.",
		"%s s'est terminé avec des erreurs. Je passe au suivant.",
		"%s endete mit Fehlern. Weiter zum nächsten.",
		"%s terminou com erros. Passo ao seguinte.",
	},

	"pulse.menu_disk": {
		"The system disk is %d%% full. `omega free` can win space back.",
		"El disco del sistema está al %d%%. `omega free` puede recuperar espacio.",
		"Le disque système est plein à %d%%. `omega free` peut regagner de la place.",
		"Die Systemplatte ist zu %d%% belegt. `omega free` kann Platz zurückholen.",
		"O disco do sistema está a %d%%. `omega free` pode recuperar espaço.",
	},
	"pulse.menu_cpu": {
		"The machine is busy (CPU %d%%). Heavy runs will be slower right now.",
		"La máquina está ocupada (CPU %d%%). Las tareas pesadas irán más lentas ahora.",
		"La machine est occupée (CPU %d%%). Les tâches lourdes seront plus lentes.",
		"Der Rechner ist ausgelastet (CPU %d%%). Aufwendige Läufe sind jetzt langsamer.",
		"A máquina está ocupada (CPU %d%%). Tarefas pesadas vão ser mais lentas.",
	},
	"pulse.menu_mem": {
		"Memory is at %d%%. Closing heavy apps before a run helps.",
		"La memoria está al %d%%. Conviene cerrar apps pesadas antes de un análisis.",
		"La mémoire est à %d%%. Fermer les apps lourdes avant un passage aide.",
		"Der Speicher ist zu %d%% belegt. Schwere Apps vor einem Lauf zu schließen hilft.",
		"A memória está a %d%%. Fechar apps pesadas antes de uma execução ajuda.",
	},
	"pulse.menu_calm": {
		"All calm. %s free on the system disk.",
		"Todo en calma. %s libres en el disco del sistema.",
		"Tout est calme. %s libres sur le disque système.",
		"Alles ruhig. %s frei auf der Systemplatte.",
		"Tudo calmo. %s livres no disco do sistema.",
	},
}

func init() {
	for k, v := range pulseMessages {
		messages[k] = v
	}
}
