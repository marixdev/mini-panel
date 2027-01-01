# Registro de cambios

Todos los cambios notables de Mini Panel se registran aquí. Los números de versión siguen el [Versionado Semántico](https://semver.org/lang/es/).

Traducido de [CHANGELOG.md](../CHANGELOG.md) (inglés). Otros idiomas: [English](../CHANGELOG.md) · [Tiếng Việt](CHANGELOG.vi.md) · [简体中文](CHANGELOG.zh.md) · [日本語](CHANGELOG.ja.md) · [한국어](CHANGELOG.ko.md) · [Deutsch](CHANGELOG.de.md) · [Français](CHANGELOG.fr.md) · **Español** · [Português (Brasil)](CHANGELOG.pt.md) · [Bahasa Indonesia](CHANGELOG.id.md) · [Русский](CHANGELOG.ru.md) · [Türkçe](CHANGELOG.tr.md) · [ไทย](CHANGELOG.th.md) · [Filipino](CHANGELOG.fil.md)

## [Unreleased]

## [1.5.0] - 2027-01-01

- RAM mínima 256 MiB; 512 MiB recomendados. Con 256 MiB: sitios estáticos, proxy inverso, PHP y CLI SQLite; se ocultan la gestión de bases, servicios pesados y aplicaciones en segundo plano. 128 MiB sin soporte oficial.
- Alpine Linux 3.25 (amd64/arm64) usa OpenRC y paquetes musl nativos. Panel HTTPS fijo en 2610; publicación web (80/443) activa por defecto y SSH/SFTP independiente. MySQL no está disponible en Alpine; MariaDB, PostgreSQL y Valkey (protocolo Redis) sí en el perfil completo.
- Se corrige la detección de RAM en systemd: los límites por proceso ya no ocultan funciones incorrectamente.
- Nginx 1.30.9 en todas las familias. PageSpeed en Debian/Ubuntu, EL y Alpine amd64/arm64 con el perfil de memoria completo (512 MiB nominales o más); ModSecurity con OWASP CRS está disponible en las tres familias y se instala automáticamente al activarlo en Alpine con el perfil completo. Mantener SELinux enforcing.
- PHP 5.6, 7.0–7.4, 8.0–8.5 y Node.js 18/20/22/24/26; versiones antiguas solo por compatibilidad. Resumen del sitio → extensiones PHP permite activar por sitio; ionCube se prepara cuando es compatible y permanece desactivado hasta activarlo. Los módulos integrados o no disponibles no se pueden cambiar.
- SQLite opcional sin daemon. Instalar en Servicios; en perfil completo, Sitio → Bases de datos crea, elimina y gestiona archivos privados fuera de la raíz web. Editar filas/tablas e importar/exportar JSON, CSV y SQL INSERT literal (100 filas / 64 KiB por importación, exportación paginada). Sin SQL arbitrario ni dump completo; usar copias firmadas para restauración completa.
- Ajustes de cuenta: TOTP solo para acceso o acciones sensibles elegidas, modificables. Los roles delegados no se reutilizan tras recrear un sitio. Configuración nginx sin procesar solo para administradores globales. Los tickets del navegador de BD son limitados y caducan.
- Copias con instantáneas SQLite coherentes con WAL; restauración sin sobrescribir un ID existente. En Alpine, el agente DNS usa OpenRC por separado; DNS autoritativo necesita TCP y UDP 53.

- Alpine 3.25: instale curl con `apk add curl` si falta. Los sitios son públicos por defecto en IPv4 e IPv6 (80/443); permita esos puertos en el cortafuegos del proveedor. El panel usa el puerto fijo 2610. Haga copias antes de actualizar; restaurar el binario no restaura todos los datos. Alpine permite desinstalar Mini Panel desde la página de actualización o con `mpn uninstall`, con copia previa opcional de los sitios. Exporte por separado el correo y DNS antes de desinstalar.
- Los servicios en segundo plano de systemd, vHosts sin procesar e instrucciones de registros systemd se aplican a Debian/Ubuntu y EL, no Alpine. Use los registros disponibles del sitio en Alpine. Solo administradores globales pueden editar vHosts sin procesar.
- El perfil completo de Alpine (512 MiB nominales o más) admite el gestor WordPress y aplicaciones PHP con un clic con Nginx o Apache híbrido y PHP nativo o compilado, según el mínimo de cada aplicación (WordPress ≥7.4; Laravel/Yii ≥8.2; CodeIgniter/CakePHP ≥8.2; phpBB ≥7.2). PHP 8.1/8.2 usan intl verificado cuando es necesario. Se recomienda 1 GiB para Composer. PHP antiguo solo se ofrece por compatibilidad; no se omiten las comprobaciones de seguridad. SSH/SFTP se habilita por sitio.

[ionCube](https://github.com/marixdev/mini-panel/blob/main/docs/ioncube-compatibility.md)

## [1.4.1] - 2026-12-27

- Instalación automática de BIND9 y DNS local primario en AlmaLinux, Rocky Linux, CentOS Stream y RHEL. El servicio utiliza paquetes RPM nativos y etiquetas SELinux, sin modificar las configuraciones existentes de Debian y Ubuntu.
- Corregidos los permisos de los archivos de zona BIND con una umask restrictiva, incluso tras registrar el DNS Agent.

## [1.4.0] - 2026-12-23

### Añadido

- DNS autoritativo opcional con BIND9 y zonas primarias y secundarias. El menú DNS mantiene Cloudflare y DNS local en pestañas separadas. Un agente DNS independiente admite servidores secundarios Debian y de la familia RHEL sin panel web.
- Instalación y registro de agentes DNS secundarios desde el panel mediante SSH, con confirmación de la huella del host y progreso en directo. Se comprueba la sincronización comparando los números de serie SOA autoritativos.
- Mejoras en la lista de zonas de DNS local y la gestión de registros en dispositivos móviles.

## [1.3.9] - 2026-12-20

### Añadido

- Los administradores pueden cambiar una web existente entre todos los tipos compatibles desde la vista general. Mini Panel conserva la cuenta y los datos de la web y restaura la configuración anterior si falla la conversión.

## [1.3.8] - 2026-12-14

### Añadido

- Nuevo tipo de web Go / binario Linux con servicio systemd y proxy inverso nginx.

### Seguridad

- Actualización de Go y las dependencias de ejecución a versiones con correcciones de seguridad.

## [1.3.7] - 2026-12-12

- La configuración de Cloudflare DNS y la prueba de velocidad web están traducidas a todos los idiomas del panel.

## [1.3.6] - 2026-12-11

### Añadido

- El Terminal del sitio web incorpora comandos guardados y un historial de comandos solo para administradores. El historial se conserva hasta 72 horas.
- Gestión compartida de DNS de Cloudflare, consultas del registro de dominios y avisos de vencimiento de dominios en el panel y por Telegram.
- Website Speed Test con mediciones desde el servidor, CheckHost y Google PageSpeed Insights opcionales, y exportación a CSV y HTML.

### Corregido

- Todas las puntuaciones de Lighthouse se muestran correctamente, incluido el cero, y las páginas de la prueba de velocidad y del historial de comandos siguen la interfaz de Mini Panel.

## [1.3.5] - 2026-12-10

### Añadido

- Nueva interfaz V2 del panel con navegación adaptable, cabecera y pie fijos, atajos de teclado y logotipos de servicios y distribuciones.
- El menú de notificaciones de la cabecera muestra la actividad reciente.
- Nombres de host del panel para Cloudflare Tunnel y proxies inversos, independientes de la instalación de certificados.
- Emisión y renovación de certificados del panel mediante Cloudflare DNS-01, con restauración opcional de las IP de los visitantes para conexiones de confianza de Cloudflare y loopback.

### Corregido

- Se aclara la opción de certificado personalizado para Cloudflare Origin CA y cadenas de CA privadas.
- Los controles de gestión de sitios web y de instalación de bases de datos siguen siendo accesibles en el móvil.

## [1.3.4] - 2026-12-08

### Corregido

- Se corrige la configuración de certificados HTTPS cuando nginx carga la ruta de autoconfiguración del correo para el nombre de host principal o su alias www.
- La configuración de nginx generada activa HTTP/2 en cada bloque de servidor y unifica las opciones de escucha de TLS.

## [1.3.3] - 2026-12-07

### Añadido

- Ofrecer 14 idiomas de interfaz en Mini Panel y Webmail.
- Añadir un endpoint de descubrimiento HTTPS para MPN Mail en Android y enlazar la última APK de Android desde la sección de Webmail.

### Actualizado

- Incluir Webmail 1.0.6 con seis idiomas de interfaz adicionales.

### Cambiado

- La página de Correo da a MPN Mail para Android su propia sección, encima de Webmail, con un botón de descarga, un código QR para teléfonos y los pasos de configuración.
- El README y este registro están disponibles en los 14 idiomas de la interfaz. Las traducciones están en la carpeta `translations/`.
- La página de Actualización muestra las notas de la versión en el idioma del panel, con inglés como alternativa.

## [1.3.2] - 2026-12-07

### Corregido

- Corregir los controles que no respondían y las áreas táctiles desiguales en el redactor de Webmail en móvil, y actualizar el selector de idioma.
- Las indicaciones DNS de correo incluyen la única dirección IPv4 pública del servidor en el registro SPF del dominio remitente, y proporcionan un registro SPF para un nombre HELO SMTP independiente.
- Webmail cierra el redactor tras enviar, conserva el borrador si el envío falla, y abre Enviados y las demás carpetas en sus propias URL.

### Añadido

- Webmail tiene una nueva página de inicio de sesión, bandeja de entrada y redactor.
- Elegir vietnamita, inglés o chino simplificado desde la pantalla de inicio de sesión de Webmail o desde el buzón.
- El pie de la página de inicio de sesión de Webmail muestra el copyright de Mini Panel.

## [1.3.1] - 2026-12-06

### Añadido

- Una pestaña de Despliegue para sitios HTTPS estáticos en Debian y Ubuntu. Subir un ZIP verificado desde la CI con un token por sitio, cambiar las compilaciones activas de forma atómica y volver a la compilación anterior.
- Una pestaña de PM2 para descubrir y gestionar los procesos de Node.js existentes que pertenecen a la cuenta del sitio web.
- Se corrigió la activación del webmail por sitio en sitios híbridos de Apache recargando solo Nginx.
- La creación de buzones sugiere una contraseña segura. Importar hasta 50 buzones a la vez desde CSV, Excel XLSX o listas de direcciones en texto plano.
- Se corrigió el diseño móvil de la creación de buzones y se eliminó la unidad MB duplicada de la etiqueta de cuota.
- El Despliegue estático también es compatible con EL9 y EL10. La subida, la entrega por HTTPS, la vuelta atrás y el reinicio del servicio se verificaron en AlmaLinux 9 y 10 con SELinux en modo Enforcing.

## [1.3.0] - 2026-12-06

### Corregido

- Se corrigió el error 403 de Let's Encrypt HTTP-01 cuando el worker de Nginx no podía atravesar el directorio de estado del panel. Afecta a los sitios web híbridos de Nginx y Apache, y repara las instalaciones afectadas en la siguiente solicitud o renovación de certificado.

## [1.2.9] - 2026-12-06

### Añadido

- **Historial de monitorización del servidor de 30 días.** Los gráficos de monitorización ofrecen ahora 1 hora, 6 horas, 24 horas, 7 días y 30 días. Las muestras se recogen cada 30 segundos; las últimas 24 horas se conservan con todo el detalle, mientras que el historial más antiguo se guarda como promedios de 5 minutos para limitar el uso de disco.

### Cambiado

- **Página de bienvenida en chino.** La página de bienvenida rediseñada ahora admite chino simplificado, incluida la detección del idioma del navegador y el selector de idioma.

- **Nueva página de bienvenida.** Cada nuevo sitio web recibe una página de bienvenida rediseñada en vietnamita e inglés que muestra el archivo que la sirve, la versión del entorno de ejecución y los siguientes pasos para ese tipo de sitio web.
- **Los sitios de Node.js y Python reciben su página de bienvenida como código real.** El archivo de inicio es ahora un servidor `.js`/`.cjs`/`.mjs` (módulo ES para `.mjs`) o `.py` legible, con la página dentro, en lugar de una página HTML empaquetada en una sola línea. Esto también corrige el `{{FILE}}` literal que aparecía en la antigua página de Node.js.

### Corregido

- **Instalación en Ubuntu 26.04 con CPU antiguas.** nginx.org compila su nginx de Ubuntu 26.04 para x86-64-v3, así que en un VPS cuya CPU no tiene AVX2 la instalación se detenía con `nginx: CPU ISA level is lower than required`. En esas CPU, el instalador usa ahora la compilación de Ubuntu 24.04 del mismo nginx 1.30.7, que funciona en cualquier CPU x86-64 y carga los mismos módulos PageSpeed y ModSecurity.

## [1.2.8] - 2026-12-06

### Añadido

- **Apache híbrido para sitios PHP.** Elija el servidor web de PHP en la configuración de cada sitio web. Apache admite un conjunto restringido de reglas `.htaccess` y se ejecuta por sitio con su propio socket de PHP-FPM y su propio espacio de nombres de red privado. Nginx sigue gestionando las peticiones públicas, TLS y ACME. Apache híbrido es compatible con Debian/Ubuntu y EL9/EL10, con SELinux en modo Enforcing verificado en AlmaLinux 9 y 10.
- **Estado de Apache en Servicios.** Vea el estado del backend y del socket frontal de cada sitio web de Apache, y abra su configuración desde la lista.

### Corregido

- La vista general del sitio web comprueba el socket de PHP-FPM correcto para Apache e informa del estado del servicio Apache y del socket frontal.
- Los cambios de backend usan sockets de PHP-FPM separados para mantener los permisos correctos al cambiar entre Apache y nginx. Las copias de seguridad registran cuándo el sitio requiere Apache.

## [1.2.7] - 2026-12-05

### Añadido

- **Análisis de malware (YARA).** Una nueva sección de la página de Seguridad busca, en los archivos PHP y JavaScript de cada sitio web, las formas típicas de webshells y puertas traseras (eval de cargas decodificadas, comandos tomados de la petición, webshells conocidos, shells y mineros en Node.js). Instala `yara` al activarlo, analiza cada noche con la prioridad más baja (un cuarto de un núcleo, disco inactivo), omite `node_modules`, `vendor` y los archivos de más de 2 MB, y vuelve a leer solo los archivos nuevos o modificados. Solo informa: no se borra ni se cambia nada, y un hallazgo puede descartarse. `mpn scan status|enable|disable|run|ignore` hace lo mismo por SSH.
- **PostgreSQL.** La página de Servicios instala PostgreSQL desde los repositorios PGDG en la versión mayor que elija, junto a MariaDB o MySQL. Una base de datos nueva indica en qué servidor vive; esto no se puede cambiar después. El servidor escucha solo en las direcciones de loopback y acepta contraseñas SCRAM. Las copias de seguridad vuelcan y restauran bases de datos PostgreSQL con `pg_dump` y `psql`.
- **Adminer para PostgreSQL.** El botón Adminer de la pestaña Bases de datos de un sitio web abre Adminer 6.3.2 con sesión iniciada mediante un rol temporal para esa única base de datos, que caduca a los 30 minutos o al cerrar sesión. El formulario de inicio de sesión propio de Adminer está desactivado. Usa el tema de Mini Panel, que también se usa en phpMyAdmin (que también tiene un interruptor claro y oscuro), con la marca de Mini Panel y un interruptor claro y oscuro.
- **phpMyAdmin con el tema Harbor.** phpMyAdmin tiene un aspecto nuevo hecho para el panel (Harbor: azul y tinta con un acento naranja, un árbol lateral oscuro, tablas y formularios planos, iconos de Lucide, tipografía Geist servida por el propio panel) con un interruptor claro y oscuro arriba a la derecha, que recuerda la elección en el navegador. phpMyAdmin no tiene botón de eliminación: se va con el servidor de bases de datos. `mpn panel migrate` también vuelve a escribir el tema cuando el panel ya está actualizado. `mpn panel migrate` lo instala en los servidores existentes.
- **Redis y Memcached por sitio web.** La página de Servicios instala los programas; cada sitio web activa su propio servidor en su pestaña Vista general, ejecutado con la cuenta del sitio en un socket que solo ese sitio puede abrir, con la memoria que elija (de 16 a 2048 MB). La memoria cuenta dentro de la parte asignada a los servicios en segundo plano.
- **Desinstalación.** La configuración y `mpn uninstall -mode backup|all` eliminan el panel y todo lo que instaló. En modo copia de seguridad, cada sitio web se respalda primero en `/root/mpn-backups-<time>`, y si una copia falla, la desinstalación se detiene antes de borrar nada.

### Cambiado

- PHP 7.3 y anteriores pueden instalarse en una máquina con MySQL 8. La instalación activa el antiguo plugin de contraseña de MySQL (en `99-mpn_legacy.cnf`) y reinicia MySQL; si MySQL no arranca con él, el archivo se retira y MySQL se inicia de nuevo. Los usuarios de bases de datos creados antes conservan el inicio de sesión más seguro: vuelva a establecer su contraseña en la pestaña Bases de datos (o con `mpn db passwd`), lo que los pasa al antiguo plugin. La página de Servicios lo indica encima de las versiones de PHP.
- Desde tablet en adelante, el menú principal se divide en una segunda fila en lugar de ocultar los enlaces que quedan fuera del borde derecho.
- Desde tablet en adelante, el pie de página se mantiene en la parte inferior de la pantalla mientras la página se desplaza, igual que la cabecera se mantiene arriba. El aviso de nueva versión aparece encima de él.

## [1.2.6] - 2026-12-01

### Añadido

- **Iniciar sesión en el almacenamiento desde el navegador.** Dropbox, OneDrive, Box, pCloud, Google Drive (token de rclone) y el resto de almacenamientos que inician sesión mediante el navegador ya no necesitan `rclone authorize` en su propio ordenador. La pestaña de Copias de seguridad muestra un enlace de inicio de sesión; tras permitir el acceso, pegue la dirección (o el código) que devuelve el almacenamiento, y el panel se conecta y lo prueba. «Usar mi propia aplicación» acepta su propio ID de cliente y secreto, lo cual es mejor que la aplicación que comparten todos los usuarios de rclone. Todavía se puede pegar un token creado con `rclone authorize`. Un inicio de sesión a medias puede cancelarse y caduca por sí solo.
- **Copias de seguridad conservadas en este servidor.** Con la copia externa activada, la pestaña de Copias de seguridad muestra un segundo número, *Conservadas en este servidor*, de 0 al número conservado en el almacenamiento. Las copias por encima de ese número se eliminan del servidor una vez se comprueba por completo la copia de cada una en el almacenamiento; una que no pueda comprobarse se queda. Al guardar el número se inicia una copia de inmediato, así que las copias más antiguas se van en minutos y no en la siguiente noche. `mpn backup local -site NAME -n 2 -apply` hace lo mismo por SSH.
- **Parte de memoria para los servicios en segundo plano.** Todos los servicios en segundo plano de todos los sitios web juntos pueden usar como máximo el 40 % de la memoria del servidor (`mpn bg limit -percent 10..90` lo cambia), de modo que la base de datos y los sitios web conservan el resto. Un servicio sin límite propio recibe una cuarta parte de esa parte, y la pestaña de Segundo plano lo muestra como «(predeterminado)».

### Cambiado

- El instalador en `mpanel.biz/install.sh` solo confía en `SHA256SUMS` después de comprobar su firma minisign con la clave de publicación, usando `openssl` y sin descargar nada. Una firma ausente o incorrecta detiene la instalación y no se instala nada; no hay alternativa que use solo la suma de comprobación.
- La pestaña de Copias de seguridad muestra los dos números como filas, con el campo y el botón Guardar a la derecha.

### Notas de actualización

- Los servicios en segundo plano existentes conservan sus archivos de unidad hasta que se vuelven a escribir. Ejecute `mpn bg sync -all` una vez tras actualizar (o cambie un servicio en la pestaña de Segundo plano) para que los que no tienen límite reciban el predeterminado de la parte indicada arriba.

## [1.2.5] - 2026-11-27

### Añadido

- **Usuarios de sitio.** El administrador puede crear cuentas que solo llegan a los sitios web elegidos, cada una con un rol: *view* ve las páginas, archivos, copias de seguridad y actividad de un sitio web; *manage* además cambia archivos, bases de datos, tareas cron, servicios en segundo plano, WordPress y correo; *full* además cambia SSL, el vhost, SSH y el terminal, y restaura copias de seguridad. Users y access (`/users`) los crea, define sus sitios web y roles, restablece una contraseña, desactiva, elimina o desactiva el 2FA. Las páginas y botones que un usuario no puede usar se ocultan, y el panel rechaza la petición de todos modos. Un usuario de sitio tiene su propio 2FA y cambia su propia contraseña en Configuración; la configuración del servidor sigue siendo del administrador. phpMyAdmin solo se abre para un usuario de sitio cuando el administrador lo permite y el usuario puede gestionar el sitio web que es dueño de la base de datos; una ventana de phpMyAdmin ya abierta sigue funcionando hasta que caduque su usuario temporal de base de datos, 30 minutos después de abrirse. La actividad muestra a un usuario de sitio solo los eventos de sus sitios web. `mpn web user-off NAME` desactiva uno por SSH.
- **Servicios en segundo plano.** Un sitio web PHP, Node.js o Python puede ejecutar hasta 10 comandos de larga duración propios, como un worker de colas o un bot, como servicios de systemd bajo la cuenta del sitio (pestaña Segundo plano, o `mpn bg`). Cada uno puede activarse y desactivarse, reiniciarse y recibir un límite de memoria, y la pestaña muestra si se está ejecutando. Se vuelven a escribir cuando cambia la versión de PHP, Node.js o Python del sitio, y se eliminan junto con el sitio. `mpn bg sync -site NAME` (o `-all`) vuelve a escribir todos los servicios desde la base de datos y elimina lo que sobre.
- **Menú de rescate.** `sudo mpn` en una terminal muestra los comandos para volver a entrar: restablecer la contraseña del administrador, desactivar el 2FA, desactivar un usuario de sitio, crear un nuevo enlace de configuración, desactivar el certificado del panel, mostrar o cancelar un cambio de puerto, desbloquear una dirección, desactivar el cortafuegos y reiniciar el panel. Cada uno pregunta antes de cambiar nada e imprime el comando que ejecuta. En un script o una tubería, `mpn` imprime su uso como antes.

## [1.2.4] - 2026-11-25

### Añadido

- **Avisos de actualización.** El panel busca por sí mismo una nueva versión, 30 segundos después de arrancar y luego cada 6 horas, y conserva lo que encontró entre reinicios. Cuando existe una, la página de Actualización muestra el registro de cambios de cada versión posterior a la que se ejecuta, en el idioma del panel, con un botón que la instala; cada otra página muestra un aviso en la esquina inferior derecha que lleva a esa página. Cuando el programa ejecuta la versión, el aviso desaparece. La × del aviso lo oculta en ese navegador hasta la siguiente versión. «Comprobar ahora» consulta a GitHub de inmediato.
- **PHP 5.6**, para sitios antiguos que todavía no pueden migrar. En Debian y Ubuntu viene de Sury (`php5.6-*`, que Sury sigue parcheando); en AlmaLinux, Rocky Linux y CentOS Stream 9 y 10, de [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/el-r3), compilado con OpenSSL 1.0.2u enlazado en privado. Tiene mysqli, PDO y las antiguas funciones `mysql_*`, opcache, gd, curl, mbstring, xml y zip. PHP no ha publicado ninguna corrección de seguridad para la 5.6 desde enero de 2019: úselo solo para un sitio que no pueda funcionar con la 7.4 o una posterior.
- **Acceso remoto a bases de datos.** Se puede acceder a una base de datos desde direcciones elegidas por el puerto 3306 (Bases de datos › Acceso remoto). El servidor escucha en todas las direcciones solo mientras alguna base de datos permita una; el cortafuegos abre el 3306 solo a esas direcciones, y el usuario creado para ellas tiene derechos solo sobre esa base de datos. Cambiar la contraseña la cambia para todas las direcciones. `mpn db remote` hace lo mismo por SSH.
- **Configuración del servidor de bases de datos.** Servicios › Base de datos › Configuración cambia `max_connections`, el buffer pool, el tamaño de paquete, los tiempos de espera y algunos otros valores, cada uno dentro de un rango comprobado. El servidor se reinicia con el nuevo archivo; si no arranca, se restaura el archivo anterior y el servidor se inicia con él.
- **SSL mediante DNS de Cloudflare.** Un sitio detrás del proxy de Cloudflare (nube naranja), o un nombre que todavía no apunta aquí, puede obtener su certificado con un registro TXT: indique un token de API con Zone:Read y DNS:Edit en la pestaña SSL. El token se guarda para las renovaciones y solo root puede leerlo.
- **Recordar este navegador.** La página de inicio de sesión puede mantener un navegador con sesión iniciada durante 30 días. Las sesiones ahora sobreviven a un reinicio o a una actualización del panel. Configuración muestra cuántos navegadores tienen la sesión iniciada y cierra la sesión de todos los demás; una nueva contraseña cierra la sesión en todos los navegadores, incluido `mpn web passwd`.
- **Número de copias conservadas.** La pestaña de Copias de seguridad de un sitio web establece cuántas copias se conservan, de 1 a 365 (7 hasta que se cambie). La copia nocturna, una copia hecha a mano y la copia al almacenamiento conservan esa cantidad; un número menor elimina de inmediato las copias más antiguas del sitio. `mpn backup keep -site NAME -n 3 -apply` hace lo mismo por SSH.

### Corregido

- La instalación se detenía en el paso de swap con «fallocate failed: Text file busy» en máquinas cuyo proveedor creó un `/swapfile` y ya lo usa. El swap existente ahora se conserva, y lo que falta va a un archivo propio, `/swapfile-mpn`. En un sistema de archivos sin fallocate, el archivo se escribe con dd.
- La renovación de un certificado fallaba para un sitio detrás de Cloudflare en modo «Full» con «Always use HTTPS»: la autoridad seguía la redirección a https, donde el sitio enviaba todas las rutas, incluido el desafío, a otra parte. El servidor https ahora responde él mismo a `/.well-known/acme-challenge/`, y la comprobación previa a una petición sigue las redirecciones en el mismo nombre, como lo hace Let's Encrypt.
- El instalador de phpBB se rompía al final con «The ../styles/prosilver/template directory does not exist»: el panel eliminaba `/install/` en cuanto existía un administrador, mientras el instalador seguía ejecutándose desde allí. Ahora espera a que el instalador termine.
- En el editor de archivos, Ctrl+A fuera del texto y copiar desde un menú solo tomaban las líneas en pantalla. Ahora toman el archivo completo.

### Notas de actualización

- La primera búsqueda de una versión se hace 30 segundos después de arrancar el panel; hasta entonces, la página de Actualización indica que todavía no ha buscado.

## [1.2.3] - 2026-11-22

### Añadido

- **Registro de actividad.** Una nueva página de Actividad registra lo que se hace a través del panel: inicios de sesión, sitios web, archivos, bases de datos, SSL, copias de seguridad, cortafuegos y seguridad, con la hora, la dirección, el sitio web y si funcionó. Cada sitio web tiene su propia pestaña de Actividad. Filtros por sitio web, tipo, dirección y fechas; exportación CSV de hasta 1000 líneas. Las entradas se conservan 90 días y solo las escribe el ayudante de root, de modo que no se pueden cambiar ni borrar desde el panel. Las contraseñas, claves, certificados, contenidos de archivos y lo escrito en el terminal nunca se registran. Véase [Registro de actividad](https://mpanel.biz/activity/).
- **Alertas de Telegram.** La nueva página de Telegram envía un mensaje cuando se detiene un servicio, un sitio web deja de responder, la CPU, la memoria o el disco permanecen por encima de un límite, alguien inicia sesión desde una nueva dirección, fail2ban bloquea una dirección, falla una copia de seguridad, un certificado está a punto de caducar o se hace un cambio marcado como Importante en el registro de actividad. Un panel es el centro y aloja el bot; otros servidores se emparejan con él mediante un código de un solo uso e informan cada minuto, y un servidor que se queda callado durante 3 minutos se notifica. Las alertas se ejecutan en su propio servicio, `mpn-notify`, así que siguen funcionando mientras el panel se reinicia o se actualiza. Véase [Alertas de Telegram](https://mpanel.biz/notify/).
- **Puertos de servicio.** Una nueva tarjeta en la página de Cortafuegos cambia SSH, el panel, phpMyAdmin o el webmail a otro puerto. SSH y el panel cambian en dos pasos: el nuevo puerto se abre junto al antiguo, y el antiguo se cierra solo cuando usted confirma que el nuevo funciona; sin confirmación, el puerto antiguo se restaura solo tras 10 minutos. Las reglas del cortafuegos y las jaulas de fail2ban siguen el cambio. `mpn port status|set|finish|cancel` hace lo mismo por SSH. Véase [Cortafuegos › Puertos de servicio](https://mpanel.biz/firewall/#service-ports).
- **phpBB.** phpBB 3.3.19 puede elegirse como código de un nuevo sitio web PHP. El panel descarga el paquete oficial, comprueba su SHA-256, crea la base de datos y escribe una configuración de nginx hecha para phpBB (rutas `app.php`, PATH_INFO, carpetas internas rechazadas). Usted termina en el propio instalador de phpBB en `/install/`, con los datos de la base de datos que muestra la página de resultados. Cuando existe un administrador, el panel cierra `/install/` y elimina la carpeta en un minuto.

### Corregido

- La terminal y el gestor de archivos de cada sitio web fallaban en un servidor cuyo SSH escucha en un puerto distinto del 22, como algunos proveedores configuran. El panel siempre se conectaba a `127.0.0.1:22`. Ahora pregunta al ayudante de root en qué puerto escucha sshd, guarda la respuesta un minuto y vuelve a preguntar cuando se rechaza una conexión, de modo que un puerto cambiado más tarde se encuentra sin reiniciar.
- En Ubuntu 24.04 y posteriores, donde sshd lo inicia `ssh.socket` solo cuando llega una conexión, el cortafuegos no podía leer el puerto SSH y mantenía abierto el 22 en lugar del real, lo que dejaba fuera de SSH a un servidor cuyo SSH no está en el 22. El panel ahora también lee el puerto desde `ssh.socket`, y solo mientras se ejecuta: systemd también muestra las direcciones de un socket desactivado, así que en Debian el puerto antiguo (22) seguía listado y abierto junto al nuevo tras un cambio.
- En AlmaLinux, Rocky Linux y CentOS Stream, el paso de SELinux etiquetaba el puerto 2612 del webmail sin importar el puerto del panel. Con un puerto de panel distinto de 2610, nginx no podía escuchar en el puerto del webmail. La etiqueta ahora sigue al puerto del panel, y activar el webmail vuelve a etiquetar su puerto.

### Cambiado

- Ubuntu 26.04 ahora toma nginx 1.30.7 desde nginx.org, como cualquier otro sistema compatible, con los módulos PageSpeed y ModSecurity de [mpn-packages](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r2). Antes conservaba el nginx 1.28.3 de Ubuntu, que el panel bloquea con `apt-mark hold`; un paquete bloqueado no recibe actualizaciones de seguridad, así que una máquina instalada antes del 18 de noviembre seguía sin la corrección de CVE-2026-123007.

### Notas de actualización

- En Ubuntu 26.04, `mpn update` reemplaza el nginx de Ubuntu, `nginx-module-pagespeed` (We-Amp) y `libnginx-mod-http-modsecurity` por nginx 1.30.7 de nginx.org y los módulos compilados para él, en una sola ejecución de apt. Los sitios y la configuración del panel en `/etc/nginx` se mantienen. Si el nuevo nginx falla en `nginx -t`, se restauran los paquetes antiguos y los archivos de apt, y la actualización se detiene; los archivos anteriores al cambio están en `/var/backups/mpn-nginx-upgrade/old`.

## [1.2.2] - 2026-11-19

### Seguridad

- nginx pasa de 1.28.3 a 1.30.7, lo que corrige los avisos de seguridad de nginx del 18 de noviembre de 2026, entre ellos CVE-2026-123007 (corrupción de memoria en el control de flujo de HTTP/2, accesible sin iniciar sesión en todo sitio con HTTP/2) y CVE-2026-118899. La rama 1.28 no recibe corrección. Los módulos PageSpeed y ModSecurity se vuelven a compilar para 1.30.7 ([nginx-1.30.7-r1](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.30.7-r1), [el-r2](https://github.com/marixdev/mpn-packages/releases/tag/el-r2)) y se comprueban por SHA-256 como antes.

### Corregido

- `mpn update` restauraba la versión anterior en una máquina donde la cuenta de administrador todavía no se había creado, porque `/login` envía allí el navegador a `/setup`, y la comprobación lo tomaba por un panel que no responde. La corrección funciona para actualizaciones desde la 1.2.2 en adelante.
- La fuente propia del panel (JetBrains Mono) era rechazada por la política de seguridad de contenido en todas las páginas.

### Notas de actualización

- `mpn update` (y la página de Actualización) pasa el nginx de una máquina instalada con una versión anterior a 1.30.7, junto con los módulos que carga. La configuración y los módulos antiguos se conservan en `/var/backups/mpn-nginx-upgrade/old`. Si el nuevo nginx falla en `nginx -t`, se restauran el paquete antiguo, los módulos y el bloqueo, y la actualización se detiene. Ubuntu 26.04 mantiene el nginx de la distribución.

## [1.2.1] - 2026-11-18

### Corregido

- Las páginas del panel eran más lentas en la 1.2.0, porque rclone hacía que el programa `mpn` pesara 109 MB y que cada arranque tardara unos 100 ms más, y el panel inicia `mpn` varias veces por cada página. rclone ahora viene en un segundo programa, `/usr/local/bin/mpn-cloud` (el mismo código compilado con rclone), que `mpn` ejecuta solo para conectar un almacenamiento y para copiar, listar o descargar copias de seguridad. `mpn` vuelve a pesar 19 MB y arranca en 0,02 s en lugar de 0,18 s en un servidor de 1 vCPU.
- La lista de almacenamientos externos mostraba claves de traducción como `cld.kind.azureblob` para el almacenamiento generado a partir de la lista de rclone. Ahora cada uno muestra su nombre, una descripción y una pista, y un cuadro de búsqueda filtra la lista.

### Cambiado

- La actualización tiene su propia página, **Actualizar** en el menú principal, en lugar de una sección de Configuración.
- El panel y el sitio de documentación están en inglés por defecto. Un navegador que pide vietnamita o chino los obtiene, y el menú de idioma sigue permitiendo cambiarlo. Las antiguas direcciones de documentación bajo `/en/` llevan a las nuevas.

### Notas de actualización

- `mpn update`, el botón Actualizar del panel y el instalador descargan ambos programas. Una máquina actualizada desde la 1.2.0, que solo conocía `mpn`, recibe `mpn-cloud` cuando el nuevo `mpn` ejecuta `mpn panel migrate -apply` al final de la actualización.
## [1.2.0] - 2026-11-18

### Añadido

- Actualizar el panel desde la interfaz (Configuración, Actualizaciones) o con `mpn update -apply`. El `SHA256SUMS` de cada versión se firma con minisign, y el panel acepta solo una versión cuya firma coincida con la clave integrada en el programa. El comentario firmado indica la versión, así que una versión antigua no puede hacerse pasar por una nueva. El programa en ejecución se guarda como `/usr/local/bin/mpn.prev` y se restaura si el panel no responde tras la actualización.
- Las copias de seguridad externas ahora pasan por rclone: Google Drive, S3 (Cloudflare R2, AWS, Wasabi…), Backblaze B2, SFTP, WebDAV (Nextcloud, ownCloud) y FTP/FTPS. Una conexión solo se guarda después de que el panel haya escrito, leído y borrado un archivo de prueba. El formulario pasa a rclone solo los campos de una lista fija, así que ninguna opción puede ejecutar un comando ni leer un archivo de la máquina.
- Una opción para ver las direcciones reales de los visitantes cuando los sitios están detrás de Cloudflare (Seguridad, o `mpn security cloudflare -on -apply`). nginx toma la dirección de `CF-Connecting-IP`, pero solo en conexiones desde las redes publicadas de Cloudflare. Desactivada por defecto.
- Instalar MariaDB o MySQL también instala phpMyAdmin, de modo que la pestaña de Bases de datos puede abrirlo de inmediato.
- `mpn panel migrate` lleva una máquina instalada con una versión anterior a la configuración que escribe una instalación nueva. El instalador y `mpn update` lo ejecutan.

### Cambiado

- El panel escucha en el socket Unix `/run/mpn-web/web.sock`, que systemd crea y mantiene (`mpn-web.socket`), en lugar de `127.0.0.1:8780`. Solo nginx y phpMyAdmin (grupo `mpn-front`) pueden conectarse. El socket permanece mientras el panel se reinicia, así que ningún otro programa puede ocupar su lugar. La dirección del cliente en `X-Real-IP` solo es de confianza cuando el panel escucha en ese socket.
- Los nuevos sitios de Node.js y Python (Debian, Ubuntu) escuchan en el socket Unix `/run/mpn-app/<site>/app.sock` y no abren ningún puerto TCP. Solo nginx puede conectarse. La ruta del socket está en `SOCKET`, y `PORT` contiene la misma ruta, porque `listen(process.env.PORT)` de Node.js acepta una ruta. Un campo de puerto vacío significa el socket; un número de puerto hace que la aplicación escuche en `127.0.0.1` como antes. Los sitios existentes conservan su puerto. En la familia RHEL, las aplicaciones siguen usando un puerto.
- La página de configuración `/setup` solo se abre con un enlace que lleva una clave de un solo uso. El instalador la muestra, el mensaje de inicio de sesión SSH la muestra hasta que existe la cuenta, y `mpn web setup-link` la vuelve a imprimir. Antes, quien abría `/setup` primero creaba la cuenta.
- Node.js solo se instala si `SHASUMS256.txt` lleva una firma válida de un responsable de publicaciones de Node.js. Se comprueba con `gpgv` frente a 29 claves integradas en mpn, de modo que ni nodejs.org ni un espejo pueden elegir las claves. `gpgv` está en los paquetes base.
- El MANIFEST de una copia de seguridad contiene el SHA-256 de cada archivo y un HMAC hecho con la clave propia de la máquina (`/etc/mpn/backup.key`, modo 0600). Una copia de seguridad descargada desde almacenamiento externo debe estar firmada por esta máquina, y cada archivo debe coincidir con su suma.
- Un vHost escrito a mano no puede registrar fuera de `/var/log/mpn/sites/<site>/`, y se rechazan las directivas que leen archivos o afectan a toda la máquina (`include`, `load_module`, `ssl_certificate` fuera de las carpetas de certificados del sitio, `*_temp_path`, `*_cache_path`, `user`, `pid`…). nginx abre los archivos de registro como root antes de cambiar a la cuenta de los workers.
- Laravel recibe `DB_HOST=localhost` (por el socket Unix), igual que ya lo recibían WordPress y CodeIgniter.
- El código QR de la 2FA lo dibuja el propio código del panel, en sustitución de la biblioteca go-qrcode, que ya no se mantiene.
- Los comandos y operaciones que se ejecutan como root crean carpetas dentro del directorio personal de un sitio mediante descriptores de carpeta abiertos y nunca siguen enlaces simbólicos, de modo que la cuenta del sitio no puede usar un enlace simbólico para apuntar a root hacia otro archivo.
- No se puede crear una base de datos con un nombre que pertenezca más de cerca a otro sitio (por ejemplo `blog_shop` cuando existe un sitio `blog-shop`).
- Cuando hay demasiados inicios de sesión esperando para calcular el hash de una contraseña, el panel responde 429 de inmediato en lugar de ponerlos en cola, así que una ráfaga de adivinación de contraseñas no puede acaparar toda la CPU.
- El código fuente público incluye las pruebas, y GitHub Actions ejecuta gofmt, vet, las pruebas y govulncheck en cada push.

### Notas de actualización

- Las copias de seguridad hechas con la 1.1.x no están firmadas, así que ya no pueden descargarse desde almacenamiento externo. Las copias guardadas en la máquina se restauran como antes.
- Un sitio cuyo vHost escrito a mano usa `include` o registra en otro lugar informa de un error en su siguiente aplicación hasta que se corrija esa parte.

## [1.1.1] - 2026-11-14

### Corregido

- Las copias de seguridad ahora archivan toda la carpeta `htdocs` cuando la raíz web está por debajo de ella, por ejemplo `htdocs/public` para Laravel, Flarum o Symfony. Antes, una copia contenía solo `public/` y le faltaban `config.php`/`.env`, `storage` (archivos subidos) y `vendor`, así que el sitio no podía volver a funcionar tras una restauración. Los sitios cuya raíz web es `htdocs` en sí no cambian.
- El MANIFEST de esas copias tiene una línea nueva, `files_root=htdocs`, en la que confía la restauración: las copias antiguas (que solo contienen la raíz web) siguen extrayéndose en la raíz web como antes. mpn 1.1.0 y anteriores no pueden leer el nuevo MANIFEST, así que actualice antes de restaurar copias nuevas.

## [1.1.0] - 2026-11-13

### Añadido

- Funciona en AlmaLinux, Rocky Linux y CentOS Stream 9 y 10, tanto en x86_64 como en arm64. Nginx 1.28.3 viene de nginx.org y se bloquea con `dnf versionlock`; PHP 7.4 y posteriores desde Remi (con EPEL); PHP 7.0 a 7.3, el módulo ModSecurity y OWASP CRS 4.25.2 desde la versión [el-r1](https://github.com/marixdev/mpn-packages/releases/tag/el-r1) de mpn-packages; PageSpeed desde la versión [nginx-1.28.3-r3](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r3). Cada descarga se comprueba con un SHA-256 fijado.
- MariaDB viene de rpm.mariadb.org y MySQL de repo.mysql.com; las claves de firma de ambos repositorios se comprueban por huella digital. EL10 solo tiene MySQL 8.4.
- SELinux sigue activado: el panel etiqueta las carpetas de los sitios, los registros, los sockets de PHP-FPM, los venv de los sitios Python, Node.js, los buzones y el puerto del panel, y activa `httpd_can_network_connect` para que los sitios puedan llegar a sus bases de datos y a servicios externos.
- El instalador desactiva firewalld, porque el panel gestiona el cortafuegos con nftables.
- Correo en la familia RHEL: las contraseñas de los buzones se cifran con bcrypt (`BLF-CRYPT`), porque Dovecot allí no tiene argon2; OpenDKIM escucha en el puerto 8891 en loopback, porque la política de SELinux no permite a Postfix conectarse a su socket.

### Cambiado

- Los módulos de nginx ahora están en el repositorio mpn-packages (antes mpn-nginx-modules; la dirección antigua sigue redirigiendo allí).

## [1.0.3] - 2026-11-13

### Añadido

- Funciona en máquinas ARM (arm64, aarch64). El instalador reconoce aarch64 y descarga `mpn_linux_arm64`. Los módulos PageSpeed y ModSecurity para arm64 vienen de la versión [nginx-1.28.3-r2](https://github.com/marixdev/mpn-packages/releases/tag/nginx-1.28.3-r2) (compilada en los runners ARM de GitHub, SHA-256 fijado por sistema operativo y arquitectura). El webmail pasa a [mpn-mail 1.0.2](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.2), que tiene una compilación `mpn-mail_linux_arm64`.
- Activar el correo elimina los servidores de correo existentes que ocuparían el puerto 25 (Exim, Sendmail, OpenSMTPD) antes de instalar Postfix, en lugar de detenerse y pedir que se eliminen a mano.

### Corregido

- El correo puede activarse en Debian 13 (y Ubuntu 26.04): el panel reconoce Dovecot 2.4 y escribe `dovecot.conf` con la sintaxis nueva (`dovecot_config_version`, `mail_driver`, la cuota `quota_storage_size`). Dovecot 2.3 conserva la configuración antigua.
- El paso de paquetes base instala y activa `cron`: algunas imágenes de Debian 13 no lo tienen, así que la pestaña Cron no podía ejecutar ningún trabajo.

## [1.0.2] - 2026-11-12

### Añadido

- El gestor de archivos tiene Cortar, Copiar y Pegar, en el menú del clic derecho, en la barra cuando se seleccionan varios elementos, y con Ctrl+X, Ctrl+C, Ctrl+V. Los elementos cortados o copiados se recuerdan por sitio web en la pestaña abierta del navegador, así que puede abrir otra carpeta y pegar allí. Hacer clic derecho sobre una carpeta pega dentro de esa carpeta.
- Copiar en la carpeta que contiene el original nombra la copia `name (copy).ext`, `name (copy 2).ext` y así sucesivamente. Las copias conservan los permisos del original; los enlaces y los archivos especiales se omiten.

### Seguridad

- Pegar nunca sobrescribe: si ya existe un nombre en la carpeta de destino, no se mueve ni se copia nada. Una carpeta no puede pegarse dentro de sí misma ni en una de sus subcarpetas, y nada puede salir de la carpeta personal del sitio web.

## [1.0.1] - 2026-11-12

### Añadido

- Interfaz en chino simplificado (`zh`), junto a vietnamita e inglés. Elíjala con el botón de idioma de la barra superior, también en la página de inicio de sesión y en `/setup`; en la primera visita, el panel elige según el `Accept-Language` del navegador.
- La pila de fuentes añade PingFang SC, Microsoft YaHei y Noto Sans CJK SC, porque JetBrains Mono no tiene caracteres chinos.

### Cambiado

- El webmail pasa a [mpn-mail 1.0.1](https://github.com/marixdev/mpn-mail/releases/tag/v1.0.1), que tiene chino y sigue el idioma del panel.
- Las descripciones de los ajustes de PHP en la pestaña Vista general ahora siguen el idioma seleccionado; antes siempre estaban en vietnamita.
- El README ahora también está en inglés y chino ([README.zh.md](README.zh.md)), con una tabla de los repositorios complementarios (mpn-mail, mpn-nginx-modules).

## [1.0.0] - 2026-11-12

Primera versión: sitios PHP, Node.js, Python, estáticos y proxy; SSL de Let's Encrypt; MariaDB/MySQL y phpMyAdmin; correo y webmail mpn-mail 1.0.0; copias de seguridad; cortafuegos, ModSecurity, fail2ban, 2FA; monitorización; interfaz en vietnamita e inglés.

[1.2.0]: https://github.com/marixdev/mini-panel/compare/v1.1.1...v1.2.0
[1.1.1]: https://github.com/marixdev/mini-panel/compare/v1.1.0...v1.1.1
[1.1.0]: https://github.com/marixdev/mini-panel/compare/v1.0.3...v1.1.0
[1.0.3]: https://github.com/marixdev/mini-panel/compare/v1.0.2...v1.0.3
[1.0.2]: https://github.com/marixdev/mini-panel/compare/v1.0.1...v1.0.2
[1.0.1]: https://github.com/marixdev/mini-panel/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/marixdev/mini-panel/releases/tag/v1.0.0
