package web

func init() {
	for k, v := range map[string]string{
		"kind.go":      "Go / Linux binary",
		"new.desc.go":  "Run a compiled Go or other Linux HTTP application as a website service.",
		"new.go.entry": "Path to the executable within the website root. The app listens on 127.0.0.1 using the PORT environment variable.",
		"go.run.hint":  "Upload the Linux executable with File Manager, grant the website account execute permission, then apply the website to start the service.",
		"page.benix":   "Benix",
		"benix.intro":  "Install Benix %s from GitHub with its website and API on one domain.",
		"benix.deploy": "Deploy Benix",
		"benix.apply":  "Apply and restart",
		"benix.empty":  "No Benix website has been configured.",
		"benix.dns":    "Point the domain to this server and issue a certificate in the website’s SSL tab.",
	} {
		en[k] = v
	}
}
