package tune

import (
	"strings"
	"testing"
)

func TestSmallHost(t *testing.T) {
	p := New(Input{RAMMB: 1024, CPUs: 1})
	want := Profile{
		Tier: "small", SwapMB: 1024, JournalMaxMB: 50,
		BufferPoolMB: 128, RedoMB: 48, MaxConnections: 40, TmpTableMB: 16, PerfSchema: false,
		PHPMaxChildren: 8, PHPMemoryLimitMB: 256, OpcacheMB: 64,
		NginxWorkers: 1, WorkerConnections: 1024,
	}
	if p != want {
		t.Errorf("got %+v\nwant %+v", p, want)
	}
}

func TestLargeHostIsCapped(t *testing.T) {
	p := New(Input{RAMMB: 8192, CPUs: 4})
	if p.BufferPoolMB != 1024 || p.MaxConnections != 300 || p.TmpTableMB != 128 {
		t.Errorf("db values: %+v", p)
	}
	if p.PHPMaxChildren != 64 || p.OpcacheMB != 256 || !p.PerfSchema || p.NginxWorkers != 4 {
		t.Errorf("php/nginx values: %+v", p)
	}
}

func TestBelowMinimumIsRaised(t *testing.T) {
	for _, ram := range []int{100, 128, 256} {
		p := New(Input{RAMMB: ram, CPUs: 4})
		if p.NginxWorkers != 1 || p.PHPMaxChildren != 1 || p.PHPMemoryLimitMB != 64 || p.OpcacheMB != 16 {
			t.Errorf("RAM %d: %+v", ram, p)
		}
	}
}

func TestDBConfEngines(t *testing.T) {
	p := New(Input{RAMMB: 1024, CPUs: 1})
	my, err := p.DBConf("mariadb")
	if err != nil || !strings.Contains(my, "innodb_log_file_size = 48M") || !strings.Contains(my, "performance_schema = OFF") {
		t.Errorf("mariadb conf: %q err=%v", my, err)
	}
	ms, err := p.DBConf("mysql")
	if err != nil || !strings.Contains(ms, "innodb_redo_log_capacity = 48M") || strings.Contains(ms, "innodb_log_file_size") {
		t.Errorf("mysql conf: %q err=%v", ms, err)
	}
	if _, err := p.DBConf("postgres"); err == nil {
		t.Error("unknown engine must return an error")
	}
}

func TestPHPPool(t *testing.T) {
	out := New(Input{RAMMB: 1024, CPUs: 1}).PHPPool("a.com", "acom", "/run/php/a.sock")
	for _, s := range []string{"[a.com]", "user = acom", "listen = /run/php/a.sock", "pm = ondemand", "pm.max_children = 8"} {
		if !strings.Contains(out, s) {
			t.Errorf("pool missing %q:\n%s", s, out)
		}
	}
}

func TestAlpineLowMemoryProfile(t *testing.T) {
	base := New(Input{RAMMB: 512, CPUs: 1})
	p := base.AlpineLowMemory()
	if p.BufferPoolMB != 32 || p.MaxConnections != 20 || p.TmpTableMB != 8 ||
		p.PHPMaxChildren != 2 || p.OpcacheMB != 32 || p.PerfSchema {
		t.Fatalf("unexpected Alpine small profile: %+v", p)
	}
	if p.PHPMemoryLimitMB != base.PHPMemoryLimitMB || base.BufferPoolMB == p.BufferPoolMB {
		t.Fatal("must preserve app memory limit and leave base profile unchanged")
	}
	large := New(Input{RAMMB: 2048, CPUs: 2})
	if large.AlpineLowMemory() != large {
		t.Fatal("unexpected tuning of larger Alpine hosts")
	}
}

func TestEconomy512(t *testing.T) {
	for _, ram := range []int{448, 480, 512, 767} {
		p := New(Input{RAMMB: ram, CPUs: 4})
		if !p.Economy || p.Resource.Limited() || p.NginxWorkers != 1 || p.WorkerConnections != 1024 || p.PHPMaxChildren != 2 || p.PHPMemoryLimitMB != 128 || p.OpcacheMB != 32 || p.BufferPoolMB != 48 || p.MaxConnections != 20 || p.TmpTableMB != 8 || p.JournalMaxMB != 32 {
			t.Fatalf("RAM %d: %+v", ram, p)
		}
		for _, engine := range []string{"mariadb", "mysql"} {
			conf, err := p.DBConf(engine)
			if err != nil || !strings.Contains(conf, "key_buffer_size=8M") || !strings.Contains(conf, "max_connections = 20") || (engine == "mysql" && strings.Contains(conf, "aria_pagecache")) {
				t.Fatalf("%s: %s (%v)", engine, conf, err)
			}
		}
		if !strings.Contains(p.PGConf(), "maintenance_work_mem = 16MB") {
			t.Fatal(p.PGConf())
		}
		pool := p.PHPPool("example", "example", "/run/php/example.sock")
		for _, v := range []string{"pm.max_children = 2", "pm.process_idle_timeout = 5s", "pm.max_requests = 250", "memory_limit] = 128M"} {
			if !strings.Contains(pool, v) {
				t.Fatalf("missing %s: %s", v, pool)
			}
		}
		if p.RuntimeMemoryDefault(256) != 128 || p.RuntimeMemoryDefault(192) != 192 || p.RuntimeMemoryDefault(0) != 0 {
			t.Fatal("runtime defaults")
		}
		if p.BrowserPool("pm.max_children = 3\nphp_admin_value[memory_limit] = 192M") != "pm.max_children = 1\nphp_admin_value[memory_limit] = 128M" {
			t.Fatal("browser defaults")
		}
	}
	if New(Input{RAMMB: 768, CPUs: 4}).Economy || New(Input{RAMMB: 256, CPUs: 4}).Economy {
		t.Fatal("unexpected economy tier")
	}
}
