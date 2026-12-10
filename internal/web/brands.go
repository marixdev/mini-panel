package web

import "mpn/internal/services"

func osBrand(id string) string {
	switch id {
	case "debian", "ubuntu", "almalinux", "centos":
		return "brand/" + id + ".svg"
	case "rocky":
		return "brand/rocky-linux.svg"
	default:
		return ""
	}
}

func serviceBrand(item services.Item) string {
	switch item.Group {
	case services.GroupPHP:
		return "brand/php.svg"
	case services.GroupNode:
		return "brand/nodejs.svg"
	case services.GroupApache:
		return "brand/apache.svg"
	}

	switch item.Key {
	case "database":
		switch item.Unit {
		case "mariadb.service":
			return "brand/mariadb.svg"
		case "mysql.service", "mysqld.service":
			return "brand/mysql.svg"
		}
	case "fail2ban":
		return "brand/fail2ban.png"
	case "notify":
		return "brand/telegram.svg"
	case "nginx", "dovecot", "postfix", "mariadb", "mysql", services.Postgres, services.Redis, services.Memcached, services.PhpMyAdmin, services.Adminer:
		return "brand/" + item.Key + ".svg"
	}
	return ""
}
