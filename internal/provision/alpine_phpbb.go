package provision

import (
 "fmt"
 "mpn/internal/site"
 "mpn/internal/installer"
)

func alpinePHPBBVhost(s site.Site, head string) string {
fcgi := fmt.Sprintf(`        fastcgi_split_path_info ^(.+?\.php)(/.*)$;
        set $mpn_path_info $fastcgi_path_info;
        try_files $fastcgi_script_name =404;
        include fastcgi_params;
        fastcgi_param SCRIPT_FILENAME $document_root$fastcgi_script_name;
        fastcgi_param PATH_INFO $mpn_path_info;
        fastcgi_param HTTPS $https if_not_empty;
        fastcgi_pass unix:%s;
        fastcgi_read_timeout %ds;
`, AlpinePHPSocket(s), s.RequestSeconds())
head += fmt.Sprintf("    index index.php index.html;\n    client_max_body_size %s;\n", s.BodyLimit())
if s.AppReady { head += "    location = /install { return 404; }\n    location ^~ /install/ { return 404; }\n" } else {
head += "    location = /install { return 301 /install/; }\n    location ^~ /install/ {\n        index app.php;\n        try_files $uri $uri/ @rewrite_installapp;\n        location ~ \\.php(/|$) {\n" + fcgi + "        }\n    }\n    location @rewrite_installapp { rewrite ^/install/(.*)$ /install/app.php/$1 last; }\n"
}
head += `    location ~* ^/(?:config\.php|common\.php|composer\.(?:json|lock)|cache|files|images/avatars/upload|includes|phpbb|store|vendor|vendor-ext)(?:/|$) { deny all; }
    location ~ \.php(/|$) {
` + fcgi + "    }\n    location ~* \\.(?:php[0-9]*|phtml|phar|inc)(?:[./]|$) { return 404; }\n    location / { try_files $uri $uri/ @rewriteapp; }\n    location @rewriteapp { rewrite ^/(.*)$ /app.php/$1 last; }\n}\n"
return head
}


// Protect phpBB's internal files before forwarding to the isolated Apache backend.
func alpinePHPBBProtection(s site.Site) string {
    text := "    location ~* ^/(?:config\\.php|common\\.php|composer\\.(?:json|lock)|cache|files|images/avatars/upload|includes|phpbb|store|vendor|vendor-ext)(?:/|$) { deny all; }\n"
    if s.AppReady {
        text += "    location = /install { return 404; }\n    location ^~ /install/ { return 404; }\n"
    }
    return text
}


// AlpinePHPBBGuardPlan activates the phpBB-specific protections while the
// website document root is still empty. Reload is asynchronous: verify via the
// local virtual host that a new worker is actually denying config.php before
// any phpBB files or credentials are written to the document root.
func AlpinePHPBBGuardPlan(s site.Site) (installer.Plan, error) {
    if s.Kind != site.PHP || s.App != "" {
        return nil, fmt.Errorf("phpBB install protection requires an empty PHP site")
    }
    guard := s
    guard.App = "phpbb"
    guard.AppReady = false
    plan, err := AlpineVhostPlan(guard)
    if err != nil {
        return nil, err
    }
    scheme, port := "http", "80"
    if s.TLS {
        scheme, port = "https", "443"
    }
    return append(plan, installer.Step{Name: "Wait for phpBB credential protection", Actions: []installer.Action{
        installer.Run("sh", "-ec", `for i in $(seq 1 20); do
  code=$(curl --noproxy '*' --resolve "$1:$2:127.0.0.1" --insecure --silent --max-time 2 -o /dev/null -w '%{http_code}' "$3://$1:$2/config.php") || code=000
  [ "$code" = 403 ] && exit 0
  sleep 1
done
echo "phpBB virtual host protection did not become active (HTTP $code)" >&2
exit 1`, "mpn-phpbb-guard", s.Primary(), port, scheme),
    }}), nil
}
