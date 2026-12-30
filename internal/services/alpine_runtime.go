package services

import "mpn/internal/installer"

const Python = "python"

// AlpineRuntimeStatus shows the actual native runtimes. A different installed
// major is not overwritten, and unavailable glibc builds are never offered.
func AlpineRuntimeStatus(node []string, python string) []Item {
	var items []Item
	if len(node) == 0 {
		items = append(items, Item{Key: NodeKey(installer.AlpineNodeMajor), Label: "Node.js " + installer.AlpineNodeMajor, Group: GroupNode, Installable: true})
	} else {
		for _, v := range node {
			items = append(items, Item{Key: NodeKey(v), Label: "Node.js " + v, Group: GroupNode, Installed: true})
		}
	}
	if python == "" {
		items = append(items, Item{Key: Python, Label: "Python " + installer.AlpinePythonMinor, Group: GroupNode, Installable: true})
	} else {
		items = append(items, Item{Key: Python, Label: "Python " + python, Group: GroupNode, Installed: true})
	}
	return items
}
