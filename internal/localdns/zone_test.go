package localdns

import (
	"strings"
	"testing"
)

func TestZoneChangeChecksRevisionAndRejectsInvalidRecords(t *testing.T) {
	state := State{}
	zone := Zone{Name: "Example.COM.", NS: "ns.example.net."}
	if err := state.Change(Change{Action: "create", Zone: zone}); err != nil {
		t.Fatal(err)
	}
	serial := state.Zones[0].Serial
	edit := Change{Action: "add", Zone: zone, Serial: serial, Record: Record{Name: "@", Type: "A", Value: "192.0.2.1", TTL: 600}}
	if err := state.Change(edit); err != nil {
		t.Fatal(err)
	}
	if err := state.Change(edit); err == nil {
		t.Fatal("a stale edit was accepted")
	}
	edit.Serial++
	edit.Record = Record{Name: "example.net.", Type: "TXT", Value: "outside"}
	if err := state.Change(edit); err == nil {
		t.Fatal("out-of-zone record was accepted")
	}
	if z, err := state.Zones[0].Text(); err != nil || !strings.Contains(z, "@ 600 IN A 192.0.2.1") {
		t.Fatalf("zone did not preserve the valid record: %v\n%s", err, z)
	}
}
