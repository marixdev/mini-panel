# Go and Linux application websites

Choose **Websites → Add website → Go / Linux binary**. Set the public domain and
the executable path relative to the website root, for example `app`.

1. Build the executable for the server's Linux architecture.
2. Upload it through the website's File Manager and grant its owner execute
   permission (for example, mode `0700`).
3. In **Overview**, apply the website to start it. See its output in **Logs → App**.
4. Point the domain to Mini Panel and issue a certificate in the website's **SSL** tab.

Mini Panel allocates a TCP port, runs the executable as the website account under
systemd, and proxies HTTP through nginx. The program must bind `127.0.0.1` at the
port passed in the `PORT` environment variable. The current port appears in
Overview. The process starts in the website root and receives no command-line
arguments. Uploaded files need to match the architecture and runtime libraries of
the server.

## Benix

Choose **Benix → Deploy Benix** to install the official server on Linux amd64 or
arm64. The panel downloads the release from GitHub, checks the server binary
against the release's `SHA256SUMS`, and checks the local `/health` endpoint.
Use **Apply and restart** to retry deployment or restart the existing service.
This flow creates no SSH login.

The website and API share the domain. For `benix.app`, the report endpoint is
`https://benix.app/api/v2/reports`. DNS and SSL are managed through the panel.
SQLite data lives in `/home/<website-account>/.benix/benix.sqlite`. The Go app
starts with a new database. After changing the primary hostname, apply the
website again so Benix uses the updated origin for share links.
