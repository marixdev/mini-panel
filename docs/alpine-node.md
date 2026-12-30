# Native multi-version Node.js on Alpine 3.25

Mini Panel offers the same Node.js major versions on Alpine as on Debian/Ubuntu and RHEL: 18, 20, 22, 24 and 26. Install the versions your websites need from **Services**. Individual versions are isolated under `/opt/node/<major>`; a website uses the major selected in its overview, independently of other websites. npm and npx are included. The packaged binaries are musl-native on AMD64 and ARM64, independently tested on clean Alpine 3.25, not the glibc packages used on Debian/RHEL.

| Major | Tested patch |
| --- | --- |
| 18 | 18.20.8 |
| 20 | 20.20.2 |
| 22 | 22.24.0 |
| 24 | 24.24.0 |
| 26 | 26.15.1 |

Package provenance: [mpn-packages run 52788815277](https://github.com/marixdev/mpn-packages/actions/runs/52788815277). Archives and Node licenses are SHA-256 pinned in the panel installer. An already installed system Node.js is still recognized and can run existing RC websites when its major matches; Mini Panel does not replace or uninstall that APK package. The panel refuses to remove a managed major while a website still uses it. Node.js 18 and 20 are end-of-life, retained for compatibility only; use a currently supported LTS line for new projects. Availability is limited to the full memory tier (nominal 512 MB or above); 128/256 MB profiles do not offer Node.js.
