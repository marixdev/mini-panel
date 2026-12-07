package vhost

const (
	MailDiscoveryPath = "/.well-known/mpn-mail/v1.json"
	MailDiscoveryFile = "/usr/share/mpn/mail-autoconfig/discovery-v1.json"
)

// MailDiscoveryLocation serves public connection settings on an existing HTTPS vhost.
func MailDiscoveryLocation() string {
	return `    location = ` + MailDiscoveryPath + ` {
        access_log off;
        open_file_cache off;
        default_type application/json;
        add_header Cache-Control "no-store" always;
        alias ` + MailDiscoveryFile + `;
    }
`
}
