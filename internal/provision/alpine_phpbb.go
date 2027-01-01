package provision

import (
 "fmt"
 "mpn/internal/site"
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
if s.AppReady { head += "    location ^~ /install/ { return 404; }\n" } else {
head += "    location ^~ /install/ {\n        try_files $uri $uri/ @rewrite_installapp;\n        location ~ \\.php(/|$) {\n" + fcgi + "        }\n    }\n    location @rewrite_installapp { rewrite ^(.*)$ /install/app.php/$1 last; }\n"
}
head += `    location ~* ^/(?:config\.php|common\.php|composer\.(?:json|lock)|cache|files|images/avatars/upload|includes|phpbb|store|vendor|vendor-ext)(?:/|$) { deny all; }
    location ~ \.php(/|$) {
` + fcgi + "    }\n    location ~* \\.(?:php[0-9]*|phtml|phar|inc)(?:[./]|$) { return 404; }\n    location / { try_files $uri $uri/ @rewriteapp; }\n    location @rewriteapp { rewrite ^(.*)$ /app.php/$1 last; }\n}\n"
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
