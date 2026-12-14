package i18n

func init() {
	for k, v := range map[string][]string{
		"plan.check_short":   {"Check plan validity", "Comprobar la validez del plan", "Vérifier la validité du plan", "Plan auf Gültigkeit prüfen", "Verificar a validade do plano"},
		"plan.retry_file":    {"Plan with failed actions saved to %s", "Plan con acciones fallidas guardado en %s", "Plan des actions échouées enregistré dans %s", "Plan mit fehlgeschlagenen Aktionen gespeichert unter %s", "Plano com ações falhadas guardado em %s"},
		"plan.check":         {"Check without changes. Exit 0 if valid, 1 on failure. JSON includes valid and cause.", "Comprobar sin cambios. Código 0 si es válido, 1 si falla. JSON incluye valid y cause.", "Vérifier sans modification. Code 0 si valide, 1 en cas d’échec. JSON inclut valid et cause.", "Ohne Änderungen prüfen. Exit 0 bei Erfolg, 1 bei Fehler. JSON enthält valid und cause.", "Verificar sem alterações. Código 0 se válido, 1 em caso de falha. JSON inclui valid e cause."},
		"plan.allow_purge":   {"Authorize permanent deletion with --allow-purge", "Autoriza el borrado definitivo con --allow-purge", "Autoriser la suppression définitive avec --allow-purge", "Endgültiges Löschen mit --allow-purge erlauben", "Autorizar a eliminação definitiva com --allow-purge"},
		"plan.permanent":     {"permanent, cannot restore", "definitivo, sin recuperación", "définitif, irrécupérable", "endgültig, nicht wiederherstellbar", "definitivo, sem recuperação"},
		"plan.recoverable":   {"recoverable from Trash", "recuperable de la papelera", "récupérable dans la corbeille", "aus dem Papierkorb wiederherstellbar", "recuperável do lixo"},
		"plan.restored_path": {"returns to original path", "vuelve a la ruta original", "retour au chemin initial", "zurück zum ursprünglichen Pfad", "volta ao caminho original"},
	} {
		messages[k] = v
	}
}
