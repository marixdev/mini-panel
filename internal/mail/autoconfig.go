package mail

import (
	"fmt"
	"strings"

	"mpn/internal/installer"
	"mpn/internal/vhost"
)

// AutoconfigXML describes the public IMAP and submission services for a mail
// domain. Validated domain names are safe to put in XML and file names.
func AutoconfigXML(domain, host string) (string, error) {
	if err := ValidDomain(domain); err != nil {
		return "", err
	}
	if err := ValidDomain(host); err != nil {
		return "", err
	}
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<clientConfig version="1.1">
  <emailProvider id="%[1]s">
    <domain>%[1]s</domain>
    <displayName>%[1]s Mail</displayName>
    <displayShortName>%[1]s</displayShortName>
    <incomingServer type="imap">
      <hostname>%[2]s</hostname>
      <port>993</port>
      <socketType>SSL</socketType>
      <authentication>password-cleartext</authentication>
      <username>%%EMAILADDRESS%%</username>
    </incomingServer>
    <outgoingServer type="smtp">
      <hostname>%[2]s</hostname>
      <port>587</port>
      <socketType>STARTTLS</socketType>
      <authentication>password-cleartext</authentication>
      <username>%%EMAILADDRESS%%</username>
    </outgoingServer>
  </emailProvider>
</clientConfig>
`, domain, host), nil
}

func autoconfigFiles(s State) ([]installer.Action, error) {
	actions := []installer.Action{installer.Run("install", "-d", "-o", "root", "-g", "root", "-m", "0755", vhost.MailAutoconfigDir)}
	for _, domain := range s.Domains {
		text, err := AutoconfigXML(domain, s.Host)
		if err != nil {
			return nil, err
		}
		actions = append(actions, installer.WriteFile(vhost.MailAutoconfigDir+"/"+domain+".xml", text, 0o644))
	}
	return append(actions, installer.Run("sh", "-c", staleAutoconfigScript(s.Domains))), nil
}

// AutoconfigPlan refreshes discovery files without restarting the mail services.
func AutoconfigPlan(s State) (installer.Plan, error) {
	if err := s.Check(); err != nil {
		return nil, err
	}
	actions, err := autoconfigFiles(s)
	if err != nil {
		return nil, err
	}
	return installer.Plan{{Name: "publish mail account discovery", Actions: actions}}, nil
}

// Every entry in keep has passed ValidDomain. Only generated XML files in
// this dedicated directory are candidates for removal.
func staleAutoconfigScript(keep []string) string {
	return "cd " + vhost.MailAutoconfigDir + " 2>/dev/null || exit 0\n" +
		"for f in *.xml; do\n" +
		"  [ -f \"$f\" ] || continue\n" +
		"  case ' " + strings.Join(keep, " ") + " ' in *\" ${f%.xml} \"*) ;; *) rm -f -- \"$f\" || exit 1 ;; esac\n" +
		"done"
}
