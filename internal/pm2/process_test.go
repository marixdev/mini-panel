package pm2

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInventoryScopesProcessesAndHidesEnvironment(t *testing.T) {
	input := []byte(`[
		{"pm_id":0,"name":"web","pid":10,"pm2_env":{"pm_cwd":"/home/a/htdocs","namespace":"default","status":"online","SECRET":"hidden"}},
		{"pm_id":1,"name":"jobs","pid":11,"pm2_env":{"pm_cwd":"/home/a/htdocs/app","status":"online"}},
		{"pm_id":2,"name":"other","pid":12,"pm2_env":{"pm_cwd":"/home/a/htdocs-old","status":"online"}}
	]`)
	got, err := Inventory(input, "/home/a/htdocs")
	if err != nil || len(got) != 2 || got[0].PID != 10 || got[1].Name != "jobs" {
		t.Fatalf("Inventory = %+v, %v", got, err)
	}
	output, err := json.Marshal(got)
	if err != nil || strings.Contains(string(output), "hidden") {
		t.Fatalf("unexpected inventory JSON: %v", err)
	}
}
