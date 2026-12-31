package installer

import (
	"fmt"
	"strings"

	"mpn/internal/distro"
)

// PMAFiles are the files of the database browser that depend on how this machine is set up: its configuration and the two pages of the
// sign-on, by path. They are what a first install writes. mpn panel sync writes them again when they differ, so a machine whose browser
// was installed before one of them changed (as /pma/ did) gets the change without installing the browser again.
func PMAFiles(panelPort int) map[string]string {
	repl := strings.NewReplacer("@BACKEND@", PanelSocket, "@PANELPORT@", fmt.Sprint(panelPort))
	files := map[string]string{
		pmaDir + "/config.inc.php": pmaConfig(),
		pmaDir + "/signon.php":     repl.Replace(strings.ReplaceAll(pmaSignon, "@NOTICE@", browserNoticePHP)),
		pmaDir + "/logout.php":     repl.Replace(pmaLogout),
	}
	for path, content := range pmaThemeFiles() {
		files[path] = content
	}
	return files
}

// PMAPHPService is the service of PHP-FPM that runs the browser; it is told to read the files again after they are replaced.
func PMAPHPService() string { return distro.PHPService(pmaPHP) }

// BrowserPHPServiceFor identifies the shared PHP-FPM for both database browsers on the specified OS.
func BrowserPHPServiceFor(f distro.Family) string { return f.PHPService(pmaPHP) }
