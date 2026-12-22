package localdns

import (
	"strings"
	"testing"
)

func TestDNSCatalogMembershipAndRevocation(t *testing.T) {
	var state State
	agent, created, err := state.EnrollAgent("192.0.2.2")
	if err != nil || !created {
		t.Fatalf("enroll: %v", err)
	}
	if same, created, err := state.EnrollAgent("::ffff:192.0.2.2"); err != nil || created || same != agent {
		t.Fatalf("duplicate enrollment did not return the same identity: %v", err)
	}
	state.Zones = []Zone{
		{Name: "first.test", Secondary: "192.0.2.2"},
		{Name: "unrelated.test", Secondary: "192.0.2.5"},
	}
	text := state.CatalogText("192.0.2.2", agent)
	if !strings.Contains(text, "PTR first.test.") || strings.Contains(text, "unrelated.test") {
		t.Fatalf("unexpected catalog members: %s", text)
	}
	config, err := (Enrollment{Catalog: agent.Name, Secret: agent.Secret, Primary: "192.0.2.1"}).AgentConfig("/var/cache/bind", "")
	if err != nil || !strings.Contains(config, "catalog-zones") || !strings.Contains(config, "recursion no") {
		t.Fatal("secondary configuration failed")
	}
	if !state.RevokeAgent("192.0.2.2") || state.Zones[0].Secondary != "" || state.Zones[1].Secondary != "192.0.2.5" {
		t.Fatal("revocation did not remove the agent's access")
	}
}
