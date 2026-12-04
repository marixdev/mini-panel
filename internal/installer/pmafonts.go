package installer

import (
	"embed"
)

// The type of the database browser theme: Geist and Geist Mono, embedded in mpn and written beside the theme, so the page asks no font service.

//go:embed pmatheme/fonts/*.woff2
var pmaFontFS embed.FS

//go:embed pmatheme/fonts.css
var pmaFontCSS string

// pmaFontFiles are the font files of the theme, by path.
func pmaFontFiles() map[string]string {
	files := map[string]string{}
	entries, err := pmaFontFS.ReadDir("pmatheme/fonts")
	if err != nil {
		return files
	}
	for _, e := range entries {
		data, err := pmaFontFS.ReadFile("pmatheme/fonts/" + e.Name())
		if err == nil {
			files[PMAThemeDir+"/fonts/"+e.Name()] = string(data)
		}
	}
	return files
}
