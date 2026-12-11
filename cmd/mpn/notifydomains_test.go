package main

import (
	"strings"
	"testing"
	"time"
)

func TestDomainRemindersSendOncePerThresholdAndRenewal(t *testing.T) {
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	n := notifier{domainDates: map[string]time.Time{"example.com": now.Add(30 * 24 * time.Hour), "unknown.example": {}}}
	t1 := n.domainReminders(now, "vi", "test")
	if len(t1) != 1 || !strings.Contains(t1[0], "còn 30 ngày") {
		t.Fatalf("initial warning: %v", t1)
	}
	if repeat := n.domainReminders(now.Add(time.Hour), "vi", "test"); len(repeat) != 0 {
		t.Fatalf("repeated warning: %v", repeat)
	}
	if next := n.domainReminders(now.Add(23*24*time.Hour), "vi", "test"); len(next) != 1 || !strings.Contains(next[0], "còn 7 ngày") {
		t.Fatalf("seven day warning: %v", next)
	}
	n.domainDates["example.com"] = now.Add(365 * 24 * time.Hour)
	if renewed := n.domainReminders(now.Add(24*24*time.Hour), "vi", "test"); len(renewed) != 0 || len(n.state.DomainReminders) != 0 {
		t.Fatalf("renewed domain: %v, state %v", renewed, n.state.DomainReminders)
	}
}
