# Change a website type

Open the website's **Overview** as an administrator. Under **Change website
type**, choose PHP, Node.js, Python, Go / Linux binary, Static, or Reverse proxy,
then select **Configure**. Fill in the settings for the new type and select
**Change website type** to apply them. The account, domains, TLS settings, files,
databases, and backups belong to the existing website.

Install any required runtime first. For an application, put its entry file and
dependencies in the selected document root. For a reverse proxy, provide an
HTTP or HTTPS upstream. If the site uses a custom Nginx configuration, save a
copy and reset to the generated configuration before changing its type.

Mini Panel starts and checks a new Node.js, Python, or Go application before
switching Nginx. A failed conversion triggers recovery of the prior website
configuration. Before switching away from Static, Mini Panel pauses the site's
automatic deployment. You can enable it again from the Deploy tab after
switching back to Static.

Administrators can preview a change from the command line by omitting `-apply`:

```sh
mpn site set -name example-com -kind node -from-kind static -node 22 -entry server.js
```
