# Deploy a static website from CI

Open **Deployment** on a static website with a public HTTPS certificate and the generated Nginx configuration. On Debian, Ubuntu, or Enterprise Linux 9/10, enable uploads and copy the one-time deployment token to the CI secret store. Use the URL displayed on the tab as `DEPLOY_URL`, and the token as `DEPLOY_TOKEN`.

Run the following after building the project. The ZIP must have `index.html` at its root. Uploads are limited to 64 MiB compressed and 256 MiB extracted.

```bash
(cd dist && zip -qr ../website.zip .)
digest="$(sha256sum website.zip | cut -d ' ' -f 1)"
curl --fail-with-body --silent --show-error \
  -H "Authorization: Bearer ${DEPLOY_TOKEN}" \
  -H "X-Artifact-SHA256: ${digest}" \
  --data-binary @website.zip "${DEPLOY_URL}"
```

Use the Deployment tab to roll back to the previous build or rotate the token. The existing document root serves traffic until the first build is accepted. Deployed releases live in `/var/lib/mpn-deploy` on the server.

## Existing PM2 applications

On a Node.js website, open **PM2** and provide the executable path and the optional `PM2_HOME` used by the website's Linux account. The page shows processes whose working directories are inside the configured site and provides single-process controls. Use the site's existing upstream when adopting an application. If a separate systemd unit currently starts the same application, plan the handoff before operating it through PM2.
