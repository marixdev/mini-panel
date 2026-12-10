package web

import (
	"testing"

	"mpn/internal/osinfo"
	"mpn/internal/services"
)

func TestSupportedOSBrandsHaveEmbeddedAssets(t *testing.T) {
	for _, target := range osinfo.Supported() {
		logo := osBrand(target.ID)
		if assetVersion[logo] == "" {
			t.Errorf("no embedded logo for %s", target.ID)
		}
	}
	if logo := osBrand("unknown"); logo != "" {
		t.Errorf("unknown OS selected %q", logo)
	}
}

func TestServiceBrandMatchesInstalledEngineAndRuntime(t *testing.T) {
	for _, test := range []struct {
		item services.Item
		want string
	}{
		{services.Item{Key: "database", Unit: "mariadb.service"}, "brand/mariadb.svg"},
		{services.Item{Key: "database", Unit: "mysqld.service"}, "brand/mysql.svg"},
		{services.Item{Key: "database"}, ""},
		{services.Item{Key: services.Postgres}, "brand/postgresql.svg"},
		{services.Item{Key: "php-8.5", Group: services.GroupPHP}, "brand/php.svg"},
		{services.Item{Key: "node-24", Group: services.GroupNode}, "brand/nodejs.svg"},
	} {
		if got := serviceBrand(test.item); got != test.want || got != "" && assetVersion[got] == "" {
			t.Errorf("%+v selected %q, want %q and an embedded asset", test.item, got, test.want)
		}
	}
}
