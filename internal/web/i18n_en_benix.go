package web

func init() {
	for k, v := range map[string]string{
		"kind.go":           "Go / Linux binary",
		"new.desc.go":       "Run a compiled Go or other Linux HTTP application as a website service.",
		"new.go.entry":      "Path to the executable within the website root. The app listens on 127.0.0.1 using the PORT environment variable.",
		"go.run.hint":       "Upload the Linux executable with File Manager, grant the website account execute permission, then apply the website to start the service.",
		"page.benix":        "Benix",
		"benix.intro":       "Install Benix %s from GitHub with its website and API on one domain.",
		"benix.deploy":      "Deploy Benix",
		"benix.apply":       "Apply and restart",
		"benix.empty":       "No Benix website has been configured.",
		"benix.dns":         "Point the domain to this server and issue a certificate in the website’s SSL tab.",
		"benix.benchmark":   "VPS benchmark",
		"benix.local":       "Measure CPU, memory, disk and network on this VPS. Results stay in this session for 30 minutes unless you publish them.",
		"benix.running":     "Benchmark running. This page refreshes automatically.",
		"benix.disk":        "Disk performance",
		"benix.average":     "Average",
		"benix.round":       "Run %d",
		"benix.seq.write":   "Sequential write",
		"benix.seq.read":    "Sequential read",
		"benix.latency":     "Latency",
		"benix.block":       "Block size",
		"benix.read.iops":   "Read IOPS",
		"benix.write.iops":  "Write IOPS",
		"benix.read.bw":     "Read bandwidth",
		"benix.write.bw":    "Write bandwidth",
		"benix.network":     "Network speed",
		"benix.endpoint":    "Endpoint",
		"benix.download":    "Download",
		"benix.upload":      "Upload",
		"benix.run":         "Run benchmark",
		"benix.metric":      "Metric",
		"benix.value":       "Result",
		"benix.public":      "View public report",
		"benix.publish":     "Publish result",
		"benix.needs.https": "Deploy Benix and enable HTTPS to publish this result.",
		"benix.expired":     "This result expired, was replaced, or is already being published.",
	} {
		en[k] = v
	}
}
