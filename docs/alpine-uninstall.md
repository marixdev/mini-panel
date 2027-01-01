# Uninstall Mini Panel on Alpine 3.25

The Update page includes the same uninstall confirmation as on Debian and EL. Only a global administrator can start it. The CLI equivalent is:

```sh
mpn uninstall -mode backup
mpn uninstall -mode backup -confirm "$(hostname)" -apply
```

The first command is a dry run. In backup mode, Mini Panel creates signed website backups (files, SQL databases and managed SQLite files where applicable), stores them and the signing key in `/root/mpn-backups-<time>`, and stops before deletion if a backup fails. Mode `all` deletes the websites and their data without making a backup. Both modes require the exact hostname.

Export email, DNS records and other non-website data independently if you need to retain them. The website backup is not a full VPS snapshot. This operation assumes a dedicated Mini Panel installation rather than a shared server with unrelated web/database service packages. The system SSH configuration, unrelated user accounts, base OS utilities and shared runtime libraries are retained. The Panel's managed SSH service and its users are removed.

The asynchronous uninstall writes its output to `/root/mpn-uninstall.log`. The Panel becomes unreachable as OpenRC services stop; access the VPS through its existing system SSH connection to inspect the result. If removal fails after the backup, inspect the log before attempting manual recovery. Do not run the uninstall on a production VPS merely to test it.
