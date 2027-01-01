package main

import "testing"

func TestAlpineRootLocalDNSOperations(t *testing.T) {
	for _, op := range []string{"localdns.status", "localdns.enable", "localdns.disable", "localdns.change", "localdns.agent-enroll"} {
		if !alpineRootOperation(op) {
			t.Errorf("blocked supported Local DNS operation: %s", op)
		}
	}
	for _, op := range []string{"localdns.unknown", "mail.cfadd", "site.vhost", "localdns.agent-revoke"} {
		if alpineRootOperation(op) {
			t.Errorf("unexpected Alpine operation: %s", op)
		}
	}
}

func TestAlpineRootMailOperations(t *testing.T) {
	for _, op := range []string{"mail.webmail", "mail.ssl", "mail.status", "mail.records", "mail.enable", "mail.disable", "mail.domainadd", "mail.domaindel", "mail.boxadd", "mail.boxpasswd", "mail.boxquota", "mail.boxdel", "mail.aliasset", "mail.aliasdel"} {
		if !alpineRootOperation(op) {
			t.Errorf("blocked supported mail operation: %s", op)
		}
	}
}

func TestAlpineRootUpdateOperations(t *testing.T) {
	for _, op := range []string{"panel.update", "panel.updatecheck"} {
		if !alpineRootOperation(op) {
			t.Errorf("blocked supported update operation: %s", op)
		}
	}
	if alpineRootOperation("panel.uninstall") {
		t.Fatal("unported uninstall must remain blocked")
	}
}

func TestAlpineRootPageSpeedOperation(t *testing.T) {
 if !alpineRootOperation("site.speed") { t.Fatal("PageSpeed blocked") }
}
