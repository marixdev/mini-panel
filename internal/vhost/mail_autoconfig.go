package vhost

const MailAutoconfigDir = "/usr/share/mpn/mail-autoconfig"

const mailAutoconfigLocation = `    location = /.well-known/autoconfig/mail/config-v1.1.xml {
        access_log off;
        open_file_cache off;
        default_type application/xml;
        alias ` + MailAutoconfigDir + `/$host.xml;
    }`

// MailAutoconfigLocation returns the same read-only exact-match location for native Alpine vhosts.
func MailAutoconfigLocation() string { return mailAutoconfigLocation }
