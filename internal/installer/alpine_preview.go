package installer

import "mpn/internal/tune"

// BuildAlpinePreview combines the tested base and OpenRC panel plans for
// a fresh, explicit opt-in installation. Do not expose this through the
// stable public installer until the remaining platform ports are complete.
func BuildAlpinePreview(osRelease, self, php, engine string, p tune.Profile) (Plan, error) {
	base, err := BuildAlpineBase(osRelease, php, engine, p)
	if err != nil {
		return nil, err
	}
	panel, err := BuildAlpinePanel(osRelease, self)
	if err != nil {
		return nil, err
	}
	// The caller has already required a fresh host with no existing nginx.
	// Drop the package's public default vhost before nginx is started.
	base[0].Actions = append(base[0].Actions, Run("rm", "-f", "/etc/nginx/http.d/default.conf"))
	plan := append(base, panel...)
	return append(plan, Step{Name: "Verify loopback preview", Actions: []Action{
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
