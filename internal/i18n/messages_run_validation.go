package i18n

func init() {
	messages["err.sources"] = []string{"Choose only one of %s.", "Elige solo una opción de %s.", "Choisissez une seule option parmi %s.", "Nur eine Option wählen aus %s.", "Escolha apenas uma opção de %s."}
	messages["err.cost_finite"] = []string{"--max-cost must be finite", "--max-cost debe ser finito", "--max-cost doit être fini", "--max-cost muss endlich sein", "--max-cost deve ser finito"}
	messages["err.fix_empty"] = []string{"fix input is empty", "La entrada de fix está vacía", "Entrée de fix vide", "Leere Eingabe für fix", "A entrada de fix está vazia"}
	messages["err.fix_size"] = []string{"fix input exceeds %d bytes. Select a smaller excerpt.", "La entrada de fix supera %d bytes. Elige un fragmento menor.", "L’entrée de fix dépasse %d octets. Choisissez un extrait plus court.", "Eingabe für fix über %d Bytes. Kürzeren Auszug wählen.", "A entrada de fix excede %d bytes. Escolha um trecho menor."}
	messages["err.needs_noai"] = []string{"%s require --no-ai or JSON output", "%s requieren --no-ai o salida JSON", "%s nécessitent --no-ai ou une sortie JSON", "%s erfordern --no-ai oder JSON-Ausgabe", "%s exigem --no-ai ou saída JSON"}
}
