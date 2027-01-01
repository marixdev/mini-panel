# ionCube compatibility (1.5.0)

Mini Panel 1.5.0 shows ionCube availability when selecting PHP and in Website Overview → PHP Extensions. A loader is staged where available and can be enabled only after compatibility checks; this is not a guarantee for all systems or patched PHP builds. The table records Mini Panel verification, not an upstream vendor support promise. Keep SELinux enforcing. Unverified combinations remain conditional; check the Panel's runtime availability indicator.

PHP can still be used without ionCube. Select a compatible version if your application requires it. The compatible loader is missing or failed the runtime check.

| Operating system | Architecture | Verified (PHP) | Conditional / pending verification (PHP) | Unavailable (PHP) |
| --- | --- | --- | --- | --- |
| Debian 12/13; Ubuntu 22.04/24.04/26.04 | amd64 / arm64 | 5.6, 7.0–7.4, 8.1–8.2 | 8.3–8.5 | 8.0 |
| EL 9/10 (AlmaLinux, Rocky Linux, CentOS Stream) | amd64 | 5.6, 7.0–7.4, 8.1–8.2, 8.4 | 8.3, 8.5 | 8.0 |
| EL 9 | arm64 | 8.1–8.2 | 8.3–8.5 | 5.6, 7.0–7.4, 8.0 |
| EL 10 | arm64 | 8.1–8.2 | 8.3–8.5 | 5.6, 7.0–7.4, 8.0 |
| Alpine Linux 3.25 | amd64 | 7.1–7.4, 8.1–8.5 | — | 5.6, 7.0, 8.0 |
| Alpine Linux 3.25 | arm64 | — | — | 5.6, 7.0–7.4, 8.0–8.5 |

- No compatible PHP 8.0 loader is bundled.
- No compatible Alpine ARM64 (musl) loader is bundled.
- No compatible Alpine loader for PHP 5.6 or 7.0 is bundled.
- The legacy ARM64 loader is incompatible with enforcing SELinux on EL9/10.

Verification: [Debian/Ubuntu legacy](https://github.com/marixdev/mini-panel/actions/runs/52698878432), [EL amd64](https://github.com/marixdev/mini-panel/actions/runs/52662353371), [EL ARM64 legacy](https://github.com/marixdev/mini-panel/actions/runs/52715804247), [EL ARM64 focused follow-up](https://github.com/marixdev/mini-panel/actions/runs/52730091630), [EL10 ARM64 successful retry](https://github.com/marixdev/mini-panel/actions/runs/52747116768), [Alpine source PHP](https://github.com/marixdev/mini-panel/actions/runs/52473922104), [Alpine native PHP](https://github.com/marixdev/mini-panel/actions/runs/52462129981).
