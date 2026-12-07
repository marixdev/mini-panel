package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "Website hinzufügen",
		"sites.new":        "Website hinzufügen",
		"new.title":        "Website hinzufügen",
		"new.sub":          "Wählen Sie den Typ der zu erstellenden Website.",
		"new.back":         "Zurück",
		"new.create":       "Website erstellen",
		"new.desc.php":     "Eine PHP-Website wie WordPress oder Laravel. Jede Website hat einen eigenen PHP-Prozesspool.",
		"new.desc.python":  "Eine Python-Anwendung (Flask, Django, FastAPI…), die als Dienst in einer eigenen virtuellen Umgebung läuft, wobei nginx Anfragen an sie weiterleitet.",
		"new.desc.node":    "Eine Node.js-Anwendung, die als eigener Dienst läuft, wobei nginx Anfragen an sie weiterleitet.",
		"new.desc.static":  "Vorhandene HTML-, CSS- und Bilddateien ausliefern.",
		"new.desc.proxy":   "Alle Anfragen an eine andere Adresse weiterleiten, z. B. an eine Anwendung auf einem anderen Server.",
		"f.hosts.hint":     "Eine Domain, z. B. example.com. Konfigurieren Sie www später unter Übersicht und stellen Sie im Tab SSL ein Zertifikat aus.",
		"f.user":           "Website-Konto",
		"f.user.hint":      "Das Haupt-SSH/SFTP-Konto für diese Website. Wird aus der Domain vorausgefüllt; Sie können es ändern.",
		"f.password":       "Kontopasswort",
		"f.password.hint":  "Wird für SSH/SFTP verwendet. Nach dem Erstellen wird es nur einmal auf der Ergebnisseite angezeigt: Speichern Sie es.",
		"f.password.gen":   "Neues Passwort generieren",
		"f.password.empty": "Leer lassen, um automatisch zu generieren",
		"res.access":       "SSH/SFTP-Anmeldung\n  Server:   %s\n  Benutzername: %s\n  Passwort: %s",
		"err.password":     "Ungültiges Passwort: Verwenden Sie 12–64 Zeichen ohne Leerzeichen, Anführungszeichen, Backslashes oder Backticks.",
		"err.sitename":     "Aus der Domain konnte kein Website-Name abgeleitet werden. Prüfen Sie die Domain.",
		"err.kind":         "Ungültiger Website-Typ.",
		"err.nohosts":      "Geben Sie mindestens eine Domain ein.",
		"err.userreserved": "Der Kontoname %q ist vom System reserviert. Wählen Sie einen anderen.",
		"err.userexists":   "Das Konto %q existiert auf diesem Server bereits. Wählen Sie ein anderes.",
		"err.userused":     "Das Konto %q wird bereits von der Website %q verwendet. Wählen Sie ein anderes.",
		"err.siteused":     "Eine Website mit dem Namen %q existiert bereits.",
		"err.phpmissing":   "PHP %q ist nicht installiert. Installation mit: mpn plan -php <version> -apply",
		"err.nodemissing":  "Node.js %q ist nicht installiert. Installation mit: mpn plan -node <version> -apply",
		"new.nophp":        "Keine PHP-Versionen installiert. Installation mit: mpn plan -php 8.4 -apply",
		"new.nonode":       "Keine Node.js-Versionen installiert. Installation mit: mpn plan -node 22 -apply",
		"err.exitstatus":   "Der Befehl ist fehlgeschlagen. Details zum Ergebnis siehe unten.",
	} {
		de[k] = v
	}
}
