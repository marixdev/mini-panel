package installer

// systemd refuses daemon-reload below its 16 MiB free-space safety threshold.
// On tiny VPSs /run's default tmpfs size can be smaller than that. Increase
// only the capacity of the existing /run tmpfs, never reserve physical RAM,
// change swap, change mount security flags or overwrite an existing fstab.
const tinyRuntimeSpaceScript = `#!/bin/sh
set -eu
set -- $(df -Pk /run/systemd | awk 'NR == 2 {print $3, $4}')
[ "$#" -eq 2 ]
used="$1"
avail="$2"
[ "$avail" -ge 16384 ] && exit 0
[ "$(findmnt -n -o TARGET --target /run/systemd)" = /run ] || {
    echo "Mini Panel: /run/systemd needs at least 16 MiB of free filesystem capacity" >&2
    exit 1
}
[ "$(findmnt -n -o FSTYPE --mountpoint /run)" = tmpfs ] || {
    echo "Mini Panel: refusing to resize a non-tmpfs /run" >&2
    exit 1
}
flags="$(findmnt -n -o VFS-OPTIONS --mountpoint /run)"
[ -n "$flags" ]
# A tmpfs size is an upper bound, not a RAM allocation. Leave 32 MiB free.
mount -o "remount,$flags,size=$((used + 32768))k" /run
avail="$(df -Pk /run/systemd | awk 'NR == 2 {print $4}')"
[ "$avail" -ge 16384 ]
echo "Mini Panel: /run tmpfs capacity adjusted, free KiB=$avail"
`

const tinyRuntimeSpaceUnit = `[Unit]
Description=Ensure systemd runtime filesystem capacity on small servers
DefaultDependencies=no
After=local-fs.target
Before=sysinit.target nginx.service mpn-root.service mpn-web.socket shutdown.target
Conflicts=shutdown.target

[Service]
Type=oneshot
ExecStart=/bin/sh /usr/local/libexec/mpn-runtime-space
RemainAfterExit=yes

[Install]
WantedBy=sysinit.target
`

func tinyRuntimeSpaceStep() Step {
	return Step{"tiny systemd runtime capacity", []Action{
		Run("install", "-d", "-m", "0755", "/usr/local/libexec"),
		WriteFile("/usr/local/libexec/mpn-runtime-space", tinyRuntimeSpaceScript, 0o755),
		Run("/bin/sh", "/usr/local/libexec/mpn-runtime-space"),
		WriteFile("/etc/systemd/system/mpn-runtime-space.service", tinyRuntimeSpaceUnit, 0o644),
		Run("systemctl", "daemon-reload"),
		Run("systemctl", "enable", "--now", "mpn-runtime-space.service"),
	}}
}
