package ctl

import (
	"reflect"
	"testing"
)

func TestPostgresIsInstalledInTheChosenVersionOnly(t *testing.T) {
	got, err := Request{Op: "services.install", SvcKey: "postgresql", DBSeries: "17"}.Argv()
	if err != nil || !reflect.DeepEqual(got, []string{"services", "install", "-key=postgresql", "-apply", "-series=17"}) {
		t.Errorf("%v %v", got, err)
	}
	for _, bad := range []string{"16", "11.8", "18 ", "-apply", "18;id"} {
		if _, err := (Request{Op: "services.install", SvcKey: "postgresql", DBSeries: bad}).Argv(); err == nil {
			t.Errorf("series %q must be refused", bad)
		}
	}
	if _, err := (Request{Op: "services.install", SvcKey: "redis", DBSeries: "7"}).Argv(); err == nil {
		t.Error("redis has no version to choose")
	}
}

func TestADatabaseIsMadeOnAKnownServer(t *testing.T) {
	got, err := Request{Op: "db.add", Site: "blog", Engine: "postgresql"}.Argv()
	if err != nil || !reflect.DeepEqual(got, []string{"db", "add", "-site", "blog", "-engine", "postgresql", "-apply"}) {
		t.Errorf("%v %v", got, err)
	}
	if got, _ := (Request{Op: "db.add", Site: "blog"}).Argv(); !reflect.DeepEqual(got, []string{"db", "add", "-site", "blog", "-apply"}) {
		t.Errorf("no engine is MariaDB/MySQL as before: %v", got)
	}
	for _, bad := range []string{"oracle", "-apply", "postgres"} {
		if _, err := (Request{Op: "db.add", Site: "blog", Engine: bad}).Argv(); err == nil {
			t.Errorf("engine %q must be refused", bad)
		}
	}
}

func TestAdminerOpsTakeOnlyADatabaseOrATemporaryRole(t *testing.T) {
	for _, op := range []string{"db.adminer", "db.adminerdrop", "site.cache"} {
		if !Known(op) || !IsWrite(op) {
			t.Errorf("%s must be a known write", op)
		}
	}
	if got, err := (Request{Op: "db.adminer", Name: "blog"}).Argv(); err != nil || !reflect.DeepEqual(got, []string{"db", "adminer", "-name", "blog", "-apply"}) {
		t.Errorf("%v %v", got, err)
	}
	for _, bad := range []string{"postgres", "blog", "pma_x", "pma_rdwxyz_ab12cd34; DROP ROLE postgres"} {
		if _, err := (Request{Op: "db.adminerdrop", User: bad}).Argv(); err == nil {
			t.Errorf("role %q must be refused", bad)
		}
	}
}

func TestAWebsiteCacheHasAKindAndAMemory(t *testing.T) {
	got, err := Request{Op: "site.cache", Site: "blog", CacheKind: "redis", CacheMB: 64, Enable: true}.Argv()
	if err != nil || !reflect.DeepEqual(got, []string{"site", "cache", "-name", "blog", "-kind=redis", "-memory=64", "-apply"}) {
		t.Errorf("%v %v", got, err)
	}
	if got, _ := (Request{Op: "site.cache", Site: "blog", CacheKind: "memcached"}).Argv(); !reflect.DeepEqual(got, []string{"site", "cache", "-name", "blog", "-kind=memcached", "-off", "-apply"}) {
		t.Errorf("off: %v", got)
	}
	for _, r := range []Request{
		{Op: "site.cache", Site: "blog", CacheKind: "mongodb", CacheMB: 64, Enable: true},
		{Op: "site.cache", Site: "blog", CacheKind: "redis", CacheMB: 8, Enable: true},
		{Op: "site.cache", Site: "blog", CacheKind: "redis", CacheMB: 99999, Enable: true},
		{Op: "site.cache", Site: "../x", CacheKind: "redis", CacheMB: 64, Enable: true},
	} {
		if _, err := r.Argv(); err == nil {
			t.Errorf("%+v must be refused", r)
		}
	}
}

func TestUninstallTakesAModeAndTheNameOfTheMachine(t *testing.T) {
	got, err := Request{Op: "panel.uninstall", UninstallMode: "backup", Hostname: "localhost"}.Argv()
	if err != nil || !reflect.DeepEqual(got, []string{"uninstall", "-mode=backup", "-confirm=localhost", "-apply", "-detach"}) {
		t.Errorf("%v %v", got, err)
	}
	if !IsWrite("panel.uninstall") {
		t.Error("panel.uninstall is a write")
	}
	for _, r := range []Request{{Op: "panel.uninstall", UninstallMode: "purge", Hostname: "a"}, {Op: "panel.uninstall", UninstallMode: "all"},
		{Op: "panel.uninstall", UninstallMode: "all", Hostname: "-apply"}, {Op: "panel.uninstall", UninstallMode: "all", Hostname: "a b"}} {
		if _, err := r.Argv(); err == nil {
			t.Errorf("%+v must be refused", r)
		}
	}
}
