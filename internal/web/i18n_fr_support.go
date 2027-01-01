package web

func init() {
	for k, v := range map[string]string{
		"page.support":        "Centre d’assistance",
		"support.activate":    "Activez Mini Panel pour utiliser l’assistance.",
		"support.unavailable": "Assistance temporairement indisponible. Réessayez.",
		"support.staff":       "Équipe d’assistance",
		"support.you":         "Vous",
		"support.reply":       "Répondre",
		"support.privacy":     "N’incluez pas de mots de passe, de clés privées ni de données sensibles de site.",
		"support.send":        "Envoyer",
		"support.new":         "Nouveau ticket",
		"support.subject":     "Sujet",
		"support.message":     "Décrivez le problème",
		"support.tickets":     "Mes tickets",
		"support.empty":       "Aucun ticket.",
	} {
		fr[k] = v
	}
}
