package installer

import (
	_ "embed"
)

// The look of Mini Panel for the database browser: a theme of phpMyAdmin 5.2 of its own, "minipanel" (themes/minipanel). It is built
// on pmahomme, the default theme, which phpMyAdmin keeps in every release: the stylesheet of the theme imports that of pmahomme and
// then changes the colours, the type, the side tree, the menu, the tables and the forms. phpMyAdmin takes the icons from pmahomme by
// itself when a theme has no img folder, and the jQuery UI stylesheet is imported, so no image is copied. The mark of Mini Panel takes
// the place of phpMyAdmin's logo at the top of the side tree. The same name and look are used for Adminer (adminer.css).

// PMAThemeDir is the folder of the theme inside the database browser.
const PMAThemeDir = pmaDir + "/themes/minipanel"

//go:embed pmatheme/harbor.css
var pmaHarborLight string

//go:embed pmatheme/harbor-dark.css
var pmaHarborDark string

//go:embed pmatheme/mpn.css
var pmaMpnRules string

// pmaThemeRules are the rules after pmahomme's: Harbor (light), Harbor Dark (when the page has data-theme="dark") and the mark and switch of Mini Panel.
var pmaThemeRules = pmaFontCSS + "\n" + pmaHarborLight + "\n" + pmaHarborDark + "\n" + pmaMpnRules

//go:embed pmatheme/mpn-mark.svg
var pmaThemeMark string

const pmaThemeJSON = `{
    "name": "Mini Panel",
    "version": "5.2",
    "description": "The look of Mini Panel. Written by mpn.",
    "author": "Mini Panel",
    "url": "https://mpanel.biz",
    "supports": ["5.2"]
}
`

// pmaHeaderHook is config.header.inc.php, which phpMyAdmin prints inside its page header: the light and dark switch. The choice is kept in
// the browser (localStorage "mpn-theme"); without one the system decides. The script sets data-theme on the page, which harbor-dark.css and mpn.css read.
const pmaHeaderHook = `<script>
(function () {
  var d = document.documentElement, k = 'mpn-theme';
  function get() { try { return localStorage.getItem(k); } catch (e) { return null; } }
  function sys() { return window.matchMedia && matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'; }
  d.setAttribute('data-theme', get() || sys());
  document.addEventListener('DOMContentLoaded', function () {
    var b = document.createElement('button');
    b.type = 'button'; b.className = 'mpn-theme-toggle'; b.title = 'Light / dark'; b.setAttribute('aria-label', 'Light / dark');
    b.innerHTML = '<svg class="mpn-moon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M21 12.8A9 9 0 1 1 11.2 3a7 7 0 0 0 9.8 9.8z"/></svg>' +
      '<svg class="mpn-sun" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="4"/><path d="M12 2v2M12 20v2M4.9 4.9l1.4 1.4M17.7 17.7l1.4 1.4M2 12h2M20 12h2M4.9 19.1l1.4-1.4M17.7 6.3l1.4-1.4"/></svg>';
    b.addEventListener('click', function () {
      var n = d.getAttribute('data-theme') === 'dark' ? 'light' : 'dark';
      d.setAttribute('data-theme', n);
      try { localStorage.setItem(k, n); } catch (e) {}
    });
    document.body.appendChild(b);
  });
})();
</script>
`

// pmaThemeCSS is the stylesheet phpMyAdmin loads for the theme: pmahomme's, then the rules of Mini Panel. A right-to-left page gets the
// right-to-left stylesheet of pmahomme.
func pmaThemeCSS(rtl bool) string {
	base := "theme.css"
	if rtl {
		base = "theme.rtl.css"
	}
	return "/* Mini Panel theme for phpMyAdmin. Written by mpn: changes are overwritten when the panel is updated. */\n" +
		`@import url("../../pmahomme/css/` + base + `");` + "\n\n" + pmaThemeRules
}

// pmaThemeFiles are the files of the theme that mpn writes, by path.
func pmaThemeFiles() map[string]string {
	files := pmaFontFiles()
	for p, c := range map[string]string{
		pmaDir + "/config.header.inc.php":     pmaHeaderHook,
		PMAThemeDir + "/theme.json":           pmaThemeJSON,
		PMAThemeDir + "/css/theme.css":        pmaThemeCSS(false),
		PMAThemeDir + "/css/theme.rtl.css":    pmaThemeCSS(true),
		PMAThemeDir + "/css/mpn-mark.svg":     pmaThemeMark,
		PMAThemeDir + "/jquery/jquery-ui.css": `@import url("../../pmahomme/jquery/jquery-ui.css");` + "\n",
	} {
		files[p] = c
	}
	return files
}
