package services

// SQLiteBinary is the distro-provided command-line client, not a server unit.
const SQLiteBinary = "/usr/bin/sqlite3"

// SQLiteStatus describes the optional embedded database tool. No daemon,
// controls, or removal action: removing a shared library could break sites.
func SQLiteStatus(exists func(string) bool) Item {
	installed := exists != nil && exists(SQLiteBinary)
	return Item{Key: SQLite, Label: "SQLite", Group: GroupDatabase, Installed: installed, Installable: !installed}
}
