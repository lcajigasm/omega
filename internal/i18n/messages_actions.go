package i18n

// Messages of the action journal: an action a previous run left unfinished,
// and the result of an action as verified after it ran.
func init() {
	messages["det.halted"] = []string{
		"%s (not started: the run was interrupted)", "%s (no iniciado: la ejecución se interrumpió)", "%s (non démarré : l'exécution a été interrompue)",
		"%s (nicht gestartet: der Lauf wurde unterbrochen)", "%s (não iniciado: a execução foi interrompida)",
	}
	messages["det.reason_halted"] = []string{
		"not started after the run was interrupted", "no iniciado tras interrumpirse la ejecución", "non démarré après l'interruption de l'exécution",
		"nach der Unterbrechung des Laufs nicht gestartet", "não iniciado após a interrupção da execução",
	}
	messages["det.unfinished"] = []string{
		"%s: a previous run did not finish it (%s)", "%s: una ejecución anterior no lo terminó (%s)", "%s : une exécution précédente ne l'a pas terminé (%s)",
		"%s: ein früherer Lauf hat es nicht beendet (%s)", "%s: uma execução anterior não o terminou (%s)",
	}
	messages["det.unfinished_confirm"] = []string{
		"A previous run of %s was interrupted and its result could not be checked. Run it again?",
		"Una ejecución anterior de %s se interrumpió y no se pudo comprobar su resultado. ¿Ejecutarlo de nuevo?",
		"Une exécution précédente de %s a été interrompue et son résultat n'a pas pu être vérifié. La relancer ?",
		"Ein früherer Lauf von %s wurde unterbrochen, sein Ergebnis ließ sich nicht prüfen. Erneut ausführen?",
		"Uma execução anterior de %s foi interrompida e o resultado não pôde ser verificado. Executar de novo?",
	}
	messages["det.settled"] = []string{
		"%s (%s)", "%s (%s)", "%s (%s)", "%s (%s)", "%s (%s)",
	}
	messages["det.reason_uptodate"] = []string{
		"verified up to date by an earlier run; nothing listed now", "verificado al día por una ejecución anterior; nada pendiente ahora",
		"vérifié à jour par une exécution précédente ; rien en attente", "von einem früheren Lauf als aktuell geprüft; jetzt nichts offen",
		"verificado em dia por uma execução anterior; nada pendente agora",
	}
	messages["det.reason_reboot"] = []string{
		"applied by an earlier run; waiting for a restart", "aplicado por una ejecución anterior; pendiente de reinicio",
		"appliqué par une exécution précédente ; redémarrage en attente", "von einem früheren Lauf angewendet; Neustart ausstehend",
		"aplicado por uma execução anterior; reinício pendente",
	}
}
