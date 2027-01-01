package services

import (
	"slices"

	"mpn/internal/installer"
	"mpn/internal/site"
)

const Python = "python"

// Show the same five majors as the other platforms, but only offer an install
// where a verified musl package exists. A distro runtime is not removable here.
func AlpineRuntimeStatus(node, managed []string, python string, sites []site.Site) []Item {
	var items []Item
	for _, v := range slices.Backward(site.NodeVersions) {
		it := Item{Key: NodeKey(v), Label: "Node.js " + v, Group: GroupNode}
		if slices.Contains(node, v) {
			it.Installed = true
			it.Removable = slices.Contains(managed, v)
			for _, s := range sites {
				if s.Kind == site.Node && s.NodeVersion == v {
					it.UsedBy = append(it.UsedBy, s.Name)
				}
			}
		} else {
			it.Installable = installer.AlpineNodeAvailable(v)
		}
		items = append(items, it)
	}
	if python == "" {
		items = append(items, Item{Key: Python, Label: "Python " + installer.AlpinePythonMinor, Group: GroupNode, Installable: true})
	} else {
		items = append(items, Item{Key: Python, Label: "Python " + python, Group: GroupNode, Installed: true})
	}
	return items
}
