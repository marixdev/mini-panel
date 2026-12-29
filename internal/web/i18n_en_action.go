package web

func init() {
	for k, v := range map[string]string{
		"action.group.site_extensions": "Change PHP extensions",
		"page.action2fa":               "Confirm action",
		"action.title":                 "Action protection",
		"action.scope":                 "Protection scope",
		"action.login":                 "Sign-in only",
		"action.advanced":              "Sign-in and selected actions",
		"action.choose":                "Protected actions",
		"action.scopehint":             "Choose which operations require a fresh code. Existing permissions still apply.",
		"action.fresh":                 "Use a fresh code; a code already used to sign in or confirm an action cannot be reused.",
		"action.save":                  "Save protection",
		"action.saved":                 "Action protection saved",
		"action.invalid":               "Choose a valid protection scope and at least one action.",
		"action.expired":               "This confirmation has expired or is no longer valid. Start the action again.",
		"action.locked":                "Too many attempts or pending actions. Try again later.",
		"action.wrong":                 "Invalid or already used code. Wait for the next code.",
		"action.confirmhint":           "Review the operation before entering your code. This confirmation expires in two minutes.",
		"action.confirm":               "Verify and continue",
		"action.group.site_create":     "Create websites",
		"action.group.site_delete":     "Delete websites",
		"action.group.site_kind":       "Change website type",
		"action.group.db_delete":       "Delete databases",
		"action.group.db_password":     "Change database passwords",
		"action.group.backup_restore":  "Restore backups",
		"action.group.vhost":           "Edit Nginx configuration",
		"action.group.terminal":        "Open Terminal",
		"action.group.ssh":             "Manage SSH/SFTP access",
		"action.group.users":           "Manage user accounts and permissions",
		"action.group.password":        "Change account password",
		"action.group.security":        "Change security settings",
		"action.group.services":        "Manage services",
		"action.group.update":          "Update Mini Panel",
		"action.group.uninstall":       "Uninstall Mini Panel",
	} {
		en[k] = v
	}
}
