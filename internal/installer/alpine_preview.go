package installer

import "mpn/internal/tune"

// BuildAlpinePreview combines the tested base and OpenRC panel plans for
// a fresh installation. The HTTPS panel is reachable remotely by default;
// publishing website ports remains a separate explicit operation.
func BuildAlpinePreview(osRelease, self, php, engine string, p tune.Profile) (Plan, error) {
	return BuildAlpinePreviewWithPanelAccess(osRelease, self, php, engine, p, false)
}

// BuildAlpinePreviewWithPanelAccess also supports administrators who explicitly
// require panel access through a local SSH tunnel only.
func BuildAlpinePreviewWithPanelAccess(osRelease, self, php, engine string, p tune.Profile, loopbackOnly bool) (Plan, error) {
	base, err := BuildAlpineBase(osRelease, php, engine, p)
	if err != nil {
		return nil, err
	}
	panel, err := buildAlpinePanel(osRelease, self, loopbackOnly)
	if err != nil {
		return nil, err
	}
	// The caller has already required a fresh host with no existing nginx.
	// Drop the package's public default vhost before nginx is started.
	base[0].Actions = append(base[0].Actions, Run("rm", "-f", "/etc/nginx/http.d/default.conf"))
	plan := append(base, panel...)
	if !p.Resource.Limited() {
		plan = append(plan, Step{Name: "Nightly local backup on Alpine", Actions: []Action{
			Run("apk", "add", "--no-cache", "busybox-openrc"),
			Run("sh", "-ec", "grep -Eq '^[^#].*run-parts[[:space:]]+/etc/periodic/daily([[:space:]]|$)' /etc/crontabs/root"),
			WriteFile("/etc/periodic/daily/mpn-backup", alpineNightlyBackup, 0755),
			Run("rc-update", "add", "crond", "default"),
			Run("rc-service", "crond", "start"),
		}})
	}
	return append(plan, Step{Name: "Verify HTTPS panel", Actions: []Action{
		Run("rc-service", "mpn-root", "status"),
		Run("rc-service", "mpn-web", "status"),
		Run("nginx", "-t"),
		Run("sh", "-ec", `for i in $(seq 1 15); do
  if curl --noproxy '*' -kfsS --max-time 5 -o /dev/null https://127.0.0.1:2610/; then exit 0; fi
  sleep 1
done
echo "Alpine preview panel did not become ready" >&2
exit 1`),
	}}), nil
}

const alpineNightlyBackup = `#!/bin/sh
# Run at Alpine's normal daily maintenance time. Never override the host's crontab.
exec nice -n 10 /usr/local/bin/mpn backup create -all -keep 7 -scheduled -apply
`
