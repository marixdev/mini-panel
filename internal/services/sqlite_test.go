package services

import "testing"

func TestSQLiteIsAnInstallableToolNotAService(t *testing.T) {
	for _, installed := range []bool{false, true} {
		files := map[string]string{}
		if installed {
			files[SQLiteBinary] = ""
		}
		rows := Status(probe(map[string]string{"mariadb.service": "active"}, files))
		it, ok := byKey(rows, SQLite)
		if !ok || it.Group != GroupDatabase || it.Installed != installed || it.Installable == installed || it.Unit != "" || it.Active || len(it.Actions) != 0 || it.Removable {
			t.Fatalf("unexpected SQLite row: %+v", it)
		}
	}
	if ValidInstall(SQLite) != nil || ValidRemove(SQLite) == nil || ValidAction(SQLite, Start) == nil {
		t.Fatal("SQLite should be installable but not controllable or removable")
	}
}
