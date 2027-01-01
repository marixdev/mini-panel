package services

import (
	"testing"

	"mpn/internal/installer"
	"mpn/internal/site"
)

func TestAlpineNativeRuntimeRows(t *testing.T) {
	items := AlpineRuntimeStatus(nil, nil, "", nil)
	if len(items) != len(site.NodeVersions)+1 {
		t.Fatalf("unexpected runtime choices: %+v", items)
	}
	for _, v := range site.NodeVersions {
		found := false
		for _, it := range items {
			if it.Key == NodeKey(v) {
				found = true
				if it.Installable != installer.AlpineNodeAvailable(v) {
					t.Fatal(it)
				}
			}
		}
		if !found {
			t.Fatalf("missing Node.js %s", v)
		}
	}
	items = AlpineRuntimeStatus([]string{"18", "26"}, []string{"18"}, "3.14", []site.Site{{Name: "legacy", Kind: site.Node, NodeVersion: "18"}})
	for _, it := range items {
		switch it.Key {
		case "node-18":
			if !it.Installed || !it.Removable || it.Installable || len(it.UsedBy) != 1 {
				t.Fatal(it)
			}
		case "node-26":
			if !it.Installed || it.Removable || it.Installable {
				t.Fatal(it)
			}
		case Python:
			if !it.Installed || it.Installable {
				t.Fatal(it)
			}
		}
	}
}
