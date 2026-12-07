package web

// English text of the "add a website" flow.
func init() {
	for k, v := range map[string]string{
		"page.sitenew":     "Añadir sitio web",
		"sites.new":        "Añadir sitio web",
		"new.title":        "Añadir sitio web",
		"new.sub":          "Elija el tipo de sitio web que desea crear.",
		"new.back":         "Atrás",
		"new.create":       "Crear sitio web",
		"new.desc.php":     "Un sitio web PHP, como WordPress o Laravel. Cada sitio web tiene su propio grupo de procesos PHP.",
		"new.desc.python":  "Una aplicación Python (Flask, Django, FastAPI…) que se ejecuta como servicio en su propio entorno virtual, con nginx reenviándole las solicitudes.",
		"new.desc.node":    "Una aplicación Node.js que se ejecuta como servicio dedicado, con nginx reenviándole las solicitudes.",
		"new.desc.static":  "Sirve archivos HTML, CSS e imágenes existentes.",
		"new.desc.proxy":   "Reenvía todas las solicitudes a otra dirección, como una aplicación en otro servidor.",
		"f.hosts.hint":     "Un dominio, p. ej. example.com. Configure www más tarde en Resumen y emita un certificado en la pestaña SSL.",
		"f.user":           "Cuenta del sitio web",
		"f.user.hint":      "La cuenta principal de SSH/SFTP de este sitio web. Se rellena a partir del dominio; puede cambiarla.",
		"f.password":       "Contraseña de la cuenta",
		"f.password.hint":  "Se usa para SSH/SFTP. Tras la creación, aparece una sola vez en la página de resultados: guárdela.",
		"f.password.gen":   "Generar nueva contraseña",
		"f.password.empty": "Déjelo en blanco para generarla automáticamente",
		"res.access":       "Inicio de sesión SSH/SFTP\n  servidor:   %s\n  usuario:    %s\n  contraseña: %s",
		"err.password":     "Contraseña no válida: use entre 12 y 64 caracteres sin espacios en blanco, comillas, barras invertidas ni acentos graves.",
		"err.sitename":     "No se pudo obtener un nombre de sitio web a partir del dominio. Compruebe el dominio.",
		"err.kind":         "Tipo de sitio web no válido.",
		"err.nohosts":      "Introduzca al menos un dominio.",
		"err.userreserved": "El nombre de cuenta %q está reservado por el sistema. Elija otro.",
		"err.userexists":   "La cuenta %q ya existe en este servidor. Elija otra.",
		"err.userused":     "La cuenta %q ya la usa el sitio web %q. Elija otra.",
		"err.siteused":     "Ya existe un sitio web llamado %q.",
		"err.phpmissing":   "PHP %q no está instalado. Instálelo con: mpn plan -php <version> -apply",
		"err.nodemissing":  "Node.js %q no está instalado. Instálelo con: mpn plan -node <version> -apply",
		"new.nophp":        "No hay versiones de PHP instaladas. Instala con: mpn plan -php 8.4 -apply",
		"new.nonode":       "No hay versiones de Node.js instaladas. Instala con: mpn plan -node 22 -apply",
		"err.exitstatus":   "El comando falló. Consulta los detalles del resultado abajo.",
	} {
		es[k] = v
	}
}
