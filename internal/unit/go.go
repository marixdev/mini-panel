package unit

import (
	"fmt"
	"strings"

	"mpn/internal/site"
)

// Go runs a compiled HTTP application as the website account.
func Go(s site.Site, memoryMB int) (string, error) {
	if s.Kind != site.Go {
		return "", fmt.Errorf("site %q is %s, not go", s.Name, s.Kind)
	}
	if err := s.Validate(); err != nil {
		return "", err
	}
	binary := s.Root + "/" + s.Entry
	command := binary
	if s.App == "benix" {
		command += fmt.Sprintf(" --listen 127.0.0.1:%d --origin https://%s --db /home/%s/.benix/benix.sqlite", s.NodePort, s.Hostnames[0], s.User)
	}
	lines := []string{
		"[Unit]",
		"Description=Go application " + s.Name,
		"After=network.target",
		"ConditionFileIsExecutable=" + binary,
		"",
		"[Service]",
		"User=" + s.User,
		"WorkingDirectory=" + s.Root,
		"Environment=HOST=127.0.0.1",
		fmt.Sprintf("Environment=PORT=%d", s.NodePort),
		"ExecStart=" + command,
		"Restart=on-failure",
		"RestartSec=3",
		"NoNewPrivileges=yes",
		"PrivateTmp=yes",
		"UMask=0077",
	}
	if memoryMB > 0 {
		lines = append(lines, fmt.Sprintf("MemoryMax=%dM", memoryMB))
	}
	lines = append(lines, "", "[Install]", "WantedBy=multi-user.target", "")
	return strings.Join(lines, "\n"), nil
}
