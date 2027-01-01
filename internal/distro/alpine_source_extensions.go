package distro

// AlpineSourceExtension is the tested shared module set in the optional RC.
// Old installed runtimes still require actual catalog and startup probes.
func AlpineSourceExtension(id string) bool {
	switch id {
	case "ioncube", "bcmath", "exif", "ftp", "soap", "sockets":
		return true
	}
	return false
}
