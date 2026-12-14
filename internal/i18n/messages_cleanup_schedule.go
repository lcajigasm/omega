package i18n

func init() {
	for k, v := range map[string][]string{
		"cleanup.repair":       {"Check permissions on %s and its folder. Back up damaged JSON and restore a valid journal before retrying", "Comprueba los permisos de %s y su carpeta. Guarda una copia del JSON dañado y restaura un diario válido antes de reintentar", "Vérifiez les droits sur %s et son dossier. Sauvegardez le JSON endommagé et restaurez un journal valide avant de réessayer", "Rechte für %s und den Ordner prüfen. Beschädigtes JSON sichern und vor dem nächsten Versuch ein gültiges Journal wiederherstellen", "Verifique as permissões de %s e da pasta. Guarde uma cópia do JSON danificado e restaure um diário válido antes de tentar novamente"},
		"cleanup.permanent":    {"Permanent deletion without recovery on this platform", "En esta plataforma el borrado es definitivo y sin recuperación", "Suppression définitive sans restauration sur cette plateforme", "Auf diesem System wird endgültig ohne Wiederherstellung gelöscht", "Nesta plataforma a eliminação é definitiva e sem recuperação"},
		"cleanup.selected":     {"Selected: %s", "Seleccionado: %s", "Sélection : %s", "Ausgewählt: %s", "Selecionado: %s"},
		"cleanup.trashed":      {"Moved to Trash: %s", "Enviado a la papelera: %s", "Mis à la corbeille : %s", "In den Papierkorb verschoben: %s", "Movido para o lixo: %s"},
		"cleanup.deleted":      {"Permanently deleted: %s", "Borrado definitivamente: %s", "Supprimé définitivement : %s", "Endgültig gelöscht: %s", "Eliminado definitivamente: %s"},
		"cleanup.delta":        {"Observed change in free space on the system volume: %s", "Variación observada del espacio libre en el volumen del sistema: %s", "Variation observée de l’espace libre du volume système : %s", "Beobachtete Änderung des freien Speichers auf dem Systemvolume: %s", "Variação observada do espaço livre no volume do sistema: %s"},
		"cleanup.unknown":      {"unavailable", "no disponible", "indisponible", "nicht verfügbar", "indisponível"},
		"schedule.forecast":    {"Estimated next run: %s", "Próxima ejecución estimada: %s", "Prochaine exécution prévue : %s", "Nächster Lauf voraussichtlich: %s", "Próxima execução prevista: %s"},
		"schedule.estimate":    {"estimated next", "previsión", "prévision", "voraussichtlich", "previsão"},
		"schedule.unconfirmed": {"no confirmed result", "sin resultado confirmado", "aucun résultat confirmé", "kein bestätigtes Ergebnis", "sem resultado confirmado"},
		"schedule.elapsed":     {"Duration: %s", "Duración: %s", "Durée : %s", "Dauer: %s", "Duração: %s"},
		"schedule.missed":      {"No run confirmed for the last scheduled time", "No se confirmó la última ejecución prevista", "Dernière exécution prévue non confirmée", "Letzter geplanter Lauf nicht bestätigt", "Última execução prevista sem confirmação"},
		"schedule.save_error":  {"Could not save scheduled result: %v", "No se pudo guardar el resultado programado: %v", "Impossible d’enregistrer le résultat planifié : %v", "Geplantes Ergebnis konnte nicht gespeichert werden: %v", "Não foi possível guardar o resultado agendado: %v"},
	} {
		messages[k] = v
	}
}
