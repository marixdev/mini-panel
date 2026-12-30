package services

import "testing"

func TestAlpineNativeRuntimeRows(t *testing.T) {
	items := AlpineRuntimeStatus(nil, "")
	if len(items) != 2 || !items[0].Installable || !items[1].Installable {
		t.Fatalf("expected two native runtime choices: %+v", items)
	}
	items = AlpineRuntimeStatus([]string{"26"}, "3.14")
	if len(items) != 2 || !items[0].Installed || !items[1].Installed || items[0].Installable || items[1].Installable {
		t.Fatalf("installed runtimes must not offer replacement: %+v", items)
	}
}
