<p align="center"><img src="../logo.svg" alt="Mini Panel" width="72"></p>

<h1 align="center">Mini Panel</h1>

<p align="center">
Panel de control de hosting ligero para VPS pequeños, escrito en Go. Un único binario que funciona bien en una máquina de 1 vCPU / 256 MiB de RAM.<br>
<a href="https://mpanel.biz">mpanel.biz</a> · <a href="https://mpanel.biz/install/">Instalación</a> · <a href="https://github.com/marixdev/mini-panel/releases">Versiones</a> · <a href="https://demo.mpanel.biz">Demo</a> · <a href="https://t.me/minipanelbiz">Telegram</a>
</p>

<p align="center"><a href="../README.md">English</a> · <a href="README.vi.md">Tiếng Việt</a> · <a href="README.zh.md">简体中文</a> · <a href="README.ja.md">日本語</a> · <a href="README.ko.md">한국어</a> · <a href="README.de.md">Deutsch</a> · <a href="README.fr.md">Français</a> · <b>Español</b> · <a href="README.pt.md">Português (Brasil)</a> · <a href="README.id.md">Bahasa Indonesia</a> · <a href="README.ru.md">Русский</a> · <a href="README.tr.md">Türkçe</a> · <a href="README.th.md">ไทย</a> · <a href="README.fil.md">Filipino</a></p>

---

## Instalación

Inicie sesión en el VPS como root y ejecute:

```sh
curl -fsSL https://mpanel.biz/install.sh | sh
```

El instalador verifica la firma minisign de SHA256SUMS y la suma del programa. PHP, Node.js y bases de datos son opcionales.

Nginx 1.30.9 en todas las familias. PageSpeed en Debian/Ubuntu, EL y Alpine amd64/arm64 con el perfil de memoria completo (512 MiB nominales o más); ModSecurity opcional. Mantener SELinux enforcing.

Al terminar, abra el enlace de configuración que imprime (`https://<IP>:2610/setup?t=…`) para crear la cuenta de administrador. El enlace contiene una clave de un solo uso y funciona hasta que exista la cuenta. `mpn web setup-link` lo vuelve a mostrar.

Opciones: `MPN_VERSION=1.0.2` instala una versión fija, `MPN_PANEL_PORT=2610` cambia el puerto del panel.

**Sistemas operativos:** Ubuntu 22.04, 24.04, 26.04, Debian 12, 13, y AlmaLinux, Rocky Linux, CentOS Stream 9, 10, en x86_64 o arm64 (aarch64). En la familia RHEL, SELinux permanece activado y firewalld se desactiva (el panel gestiona el cortafuegos con nftables).


## Soporte y límites de 1.5.0

- RAM mínima 256 MiB; 512 MiB recomendados. Con 256 MiB: sitios estáticos, proxy inverso, PHP y CLI SQLite; se ocultan la gestión de bases, servicios pesados y aplicaciones en segundo plano. 128 MiB sin soporte oficial.
- Alpine Linux 3.25 (amd64/arm64) usa OpenRC y paquetes musl nativos. Panel HTTPS fijo en 2610; publicación web (80/443) activa por defecto y SSH/SFTP independiente. MySQL no está disponible en Alpine; MariaDB, PostgreSQL y Valkey (protocolo Redis) sí en el perfil completo.
- Se corrige la detección de RAM en systemd: los límites por proceso ya no ocultan funciones incorrectamente.
- Nginx 1.30.9 en todas las familias. PageSpeed en Debian/Ubuntu, EL y Alpine amd64/arm64 con el perfil de memoria completo (512 MiB nominales o más); ModSecurity opcional. Mantener SELinux enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 y Node.js 18/20/22/24/26; versiones antiguas solo por compatibilidad. Resumen del sitio → extensiones PHP permite activar por sitio; ionCube se prepara cuando es compatible y permanece desactivado hasta activarlo. Los módulos integrados o no disponibles no se pueden cambiar.
- SQLite opcional sin daemon. Instalar en Servicios; en perfil completo, Sitio → Bases de datos crea, elimina y gestiona archivos privados fuera de la raíz web. Editar filas/tablas e importar/exportar JSON, CSV y SQL INSERT literal (100 filas / 64 KiB por importación, exportación paginada). Sin SQL arbitrario ni dump completo; usar copias firmadas para restauración completa.
- Ajustes de cuenta: TOTP solo para acceso o acciones sensibles elegidas, modificables. Los roles delegados no se reutilizan tras recrear un sitio. Configuración nginx sin procesar solo para administradores globales. Los tickets del navegador de BD son limitados y caducan.
- Copias con instantáneas SQLite coherentes con WAL; restauración sin sobrescribir un ID existente. En Alpine, el agente DNS usa OpenRC por separado; DNS autoritativo necesita TCP y UDP 53.

- Alpine 3.25: instale curl con `apk add curl` si falta. Los sitios son públicos por defecto en IPv4 e IPv6 (80/443); permita esos puertos en el cortafuegos del proveedor. El panel usa el puerto fijo 2610. Haga copias antes de actualizar; restaurar el binario no restaura todos los datos. Alpine permite desinstalar Mini Panel desde la página de actualización o con `mpn uninstall`, con copia previa opcional de los sitios. Exporte por separado el correo y DNS antes de desinstalar.
- Los servicios en segundo plano de systemd, vHosts sin procesar e instrucciones de registros systemd se aplican a Debian/Ubuntu y EL, no Alpine. Use los registros disponibles del sitio en Alpine. Solo administradores globales pueden editar vHosts sin procesar.
- El perfil completo de Alpine (512 MiB nominales o más) admite el gestor WordPress y aplicaciones PHP con un clic con Nginx o Apache híbrido y PHP nativo o compilado, según el mínimo de cada aplicación (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 usan intl verificado cuando es necesario. Se recomienda 1 GiB para Composer. PHP antiguo solo se ofrece por compatibilidad; no se omiten las comprobaciones de seguridad. SSH/SFTP se habilita por sitio.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)


## Características

- **Sitios web:** PHP 5.6 y de 7.0 a 8.5 (un pool de PHP-FPM por sitio), Node.js de 18 a 24, Python, sitios estáticos y proxies inversos. Cada sitio tiene su propia cuenta del sistema, dominio, SSH/SFTP, gestor de archivos, terminal web, cron, registros y un vHost editable (comprobado con `nginx -t` antes de cargarse).
- **Instalador de aplicaciones:** WordPress, Laravel, CodeIgniter 4, CakePHP, Yii 2, además de un gestor de WordPress (actualizaciones, plugins, temas).
- **SSL:** Let's Encrypt con una comprobación previa del DNS y renovación automática, certificados personalizados, generación de CSR. El panel también tiene su propio certificado.
- **Bases de datos:** MariaDB o MySQL, un usuario por base de datos, phpMyAdmin que inicia sesión con una cuenta temporal.
- **Correo electrónico** (desactivado por defecto): Postfix, Dovecot, OpenDKIM. Los dominios, buzones y alias se gestionan dentro de cada sitio web, con registros MX/SPF/DKIM/DMARC listos para añadirse directamente en Cloudflare. El webmail [mpn-mail](https://github.com/marixdev/mpn-mail) se apaga cuando nadie lo usa.

  Abra **Sitio web → Correo**. El formulario de nuevo buzón empieza con una contraseña generada que puede reemplazar. Para crear hasta 50 buzones a la vez, suba un CSV en UTF-8, un libro de Excel `.xlsx` o un archivo TXT en UTF-8 (máximo 256 KiB). El CSV y la primera hoja de Excel usan el orden `address,password,quota_mb`. El TXT tiene una dirección por línea. Use direcciones completas del dominio de correo del sitio o nombres locales como `support`. Deje la contraseña en blanco para generar una. Copie las contraseñas generadas del resultado antes de salir de la página.
- **Copias de seguridad:** nocturnas, se conservan 7, restauración desde la interfaz, copia externa mediante rclone a Google Drive, S3 (Cloudflare R2, AWS, Wasabi), Backblaze B2, SFTP, WebDAV o FTP. Cada MANIFEST se firma con la clave propia de la máquina.
- **Seguridad:** cortafuegos nftables que no puede bloquear SSH ni el puerto del panel, ModSecurity con OWASP CRS, fail2ban, inicio de sesión en dos pasos (TOTP), direcciones reales de los visitantes detrás de Cloudflare.
- **Monitorización:** CPU, memoria, carga, red, disco y estado de los servicios durante 24 horas.
- **Actualizaciones:** desde **Actualizar** en el menú principal o con `mpn update -apply`; una versión solo se instala si su firma coincide con la clave integrada en el programa.
- **Interfaz** en 14 idiomas (inglés, vietnamita, chino simplificado, japonés, coreano, alemán, francés, español, portugués de Brasil, indonesio, ruso, turco, tailandés, filipino), en modo claro y oscuro.

## Cómo funciona

- `mpn web` sirve la interfaz como usuario sin privilegios de root. Escucha en el socket Unix `/run/mpn-web/web.sock`, que systemd mantiene y que solo nginx y phpMyAdmin pueden abrir, y funciona detrás de nginx con TLS.
- Las aplicaciones de Node.js y Python escuchan en su propio socket Unix (`/run/mpn-app/<site>/app.sock`, la ruta está en `SOCKET` y `PORT`), al que solo puede acceder nginx. En la familia RHEL escuchan en un puerto de `127.0.0.1`.
- `mpn root` es un asistente que se ejecuta como root. Escucha en un socket Unix y acepta solo una lista fija de operaciones. Cada valor se vuelve a comprobar antes de convertirse en argumento de línea de comandos, y no interviene ningún shell.
- Las contraseñas, las claves privadas y los certificados viajan por la entrada estándar, nunca en argumentos, registros ni en la base de datos.
- Cada cambio en la máquina es un plan de pasos. Por defecto solo se muestra, y se ejecuta con `-apply`. Si `nginx -t` o un paso falla, se restauran los archivos anteriores.
- nginx está fijado en 1.30.9 en todos los sistemas operativos (desde nginx.org, bloqueado con `apt-mark hold` o `dnf versionlock`), de modo que `apt upgrade` o `dnf upgrade` no rompen los módulos compilados para esa versión ([mpn-packages](https://github.com/marixdev/mpn-packages)). Cada descarga se compara con un SHA-256 escrito en el código fuente, y las versiones de Node.js también deben llevar una firma válida de un responsable de publicaciones de Node.js.
- Los datos del panel están en SQLite, `/var/lib/mpn/mpn.db`, modo 0600.

## Repositorios complementarios

El panel descarga estos componentes desde sus versiones publicadas y comprueba el SHA-256 fijado en el código fuente:

| Repositorio | Lo usa el panel para | Fijado en |
|---|---|---|
| [marixdev/mpn-mail](https://github.com/marixdev/mpn-mail) | Webmail en `/webmail/` (un lilmail personalizado) | `internal/mail/webmail.go` |
| [marixdev/mpn-packages](https://github.com/marixdev/mpn-packages) | Módulos PageSpeed y ModSecurity compilados para nginx 1.30.9; PHP 5.6 y de 7.0 a 7.3, y el OWASP CRS para AlmaLinux, Rocky Linux, CentOS Stream | `internal/installer/nginx.go`, `internal/installer/el.go` |

## Línea de comandos

```
mpn version | update | tune | plan | site | db | backup | cron | firewall | security | panel | cloud | app | wp | mail | services | root | web
```

Añada `-h` después de un subcomando para ver sus opciones. Los comandos que cambian la máquina solo muestran lo que harían, a menos que se use `-apply`. ¿Olvidó la contraseña?: `mpn web passwd`. ¿Perdió la aplicación de autenticación?: `mpn web 2fa-off`.

| Qué | Dónde |
|---|---|
| Binario | `/usr/local/bin/mpn`, y `/usr/local/bin/mpn-cloud` (el mismo programa con rclone, para copias externas) |
| Base de datos del panel | `/var/lib/mpn/mpn.db` |
| Certificados de cada sitio | `/etc/mpn/certs/<site>/` |
| Registros de nginx de cada sitio | `/var/log/mpn/sites/<site>/` |
| Copias de seguridad | `/var/backups/mpn/<site>/<time>/` |
| Clave de firma de las copias | `/etc/mpn/backup.key` |
| Servicios | `mpn-root`, `mpn-web.socket`, `mpn-web`, `mpn-renew.timer`, `mpn-backup.timer` |

## Compilación desde el código fuente

Requiere Go 1.27 o posterior:

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o mpn ./cmd/mpn
```

Ejecute las pruebas con `go test ./...`. La CI ejecuta gofmt, vet, las pruebas y govulncheck en cada push ([ci.yml](../.github/workflows/ci.yml)). Las versiones las compila y firma GitHub Actions cuando se sube una etiqueta `v*` ([release.yml](../.github/workflows/release.yml)); las notas de la versión salen de la sección de esa versión en [CHANGELOG.md](../CHANGELOG.md). Después de editar las plantillas de `internal/web`, recompile el CSS con Tailwind v4: `tailwindcss -i assets/input.css -o assets/app.css --minify`. El editor CodeMirror se compila en `tools/editor`.

## Licencia

Mini Panel se publica bajo la [GNU General Public License v3.0](../LICENSE). Las bibliotecas de terceros y sus licencias aparecen en [NOTICE](../NOTICE).
