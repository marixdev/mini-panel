package main

import "testing"

func TestAlpineRootLocalDNSOperations(t *testing.T) {
 for _, op := range []string{"localdns.status","localdns.enable","localdns.disable","localdns.change","localdns.agent-enroll"} {
  if !alpineRootOperation(op) { t.Errorf("blocked supported Local DNS operation: %s",op) }
 }
 for _, op := range []string{"localdns.unknown","mail.enable","site.vhost","localdns.agent-revoke"} {
  if alpineRootOperation(op) { t.Errorf("unexpected Alpine operation: %s",op) }
 }
}
