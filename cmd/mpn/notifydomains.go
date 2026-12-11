package main

import (
	"context"
	"fmt"
	"sort"
	"time"

	"mpn/internal/domainreg"
	"mpn/internal/notify"
	"mpn/internal/store"
)

// Registration queries run separately from the notifier's one-minute heartbeat.
func (n *notifier) watchDomainDates(ctx context.Context) {
	tick := time.NewTicker(6 * time.Hour)
	defer tick.Stop()
	for {
		if dates := n.lookupDomainDates(ctx); dates != nil {
			n.mu.Lock()
			n.domainDates = dates
			n.mu.Unlock()
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (n *notifier) lookupDomainDates(ctx context.Context) map[string]time.Time {
	db, err := store.Open(n.db)
	if err != nil {
		return nil
	}
	sites, err := db.ListSites()
	db.Close()
	if err != nil {
		return nil
	}
	dates := make(map[string]time.Time)
	for _, row := range sites {
		for _, host := range row.Hostnames {
			if ctx.Err() != nil {
				return nil
			}
			domain, err := domainreg.Domain(host)
			if err != nil {
				continue
			}
			if _, checked := dates[domain]; checked {
				continue
			}
			var expiry time.Time
			if registration, err := domainreg.Lookup(ctx, domain); err == nil {
				expiry, _ = time.Parse(time.RFC3339, registration.Expires)
			}
			dates[domain] = expiry
		}
	}
	return dates
}

// domainReminders emits one message per threshold and registration period. n.mu is held.
func (n *notifier) domainReminders(now time.Time, lang, name string) []string {
	if n.domainDates == nil {
		return nil
	}
	if n.state.DomainReminders == nil {
		n.state.DomainReminders = make(map[string]string)
	}
	for domain := range n.state.DomainReminders {
		if _, present := n.domainDates[domain]; !present {
			delete(n.state.DomainReminders, domain)
		}
	}
	domains := make([]string, 0, len(n.domainDates))
	for domain := range n.domainDates {
		domains = append(domains, domain)
	}
	sort.Strings(domains)
	var messages []string
	for _, domain := range domains {
		expiry := n.domainDates[domain]
		if expiry.IsZero() {
			continue
		}
		days := domainreg.DaysRemaining(now, expiry)
		stage := 0
		switch {
		case days == 0:
			stage = 4
		case days <= 1:
			stage = 3
		case days <= 7:
			stage = 2
		case days <= domainreg.WarningDays:
			stage = 1
		}
		if stage == 0 {
			delete(n.state.DomainReminders, domain)
			continue
		}
		key := fmt.Sprintf("%d:%d", expiry.Unix(), stage)
		if key == n.state.DomainReminders[domain] {
			continue
		}
		n.state.DomainReminders[domain] = key
		date := expiry.UTC().Format("2006-01-02")
		if days == 0 {
			messages = append(messages, notify.Msg(lang, "domain.expired", notify.Escape(name), notify.Escape(domain), date))
		} else {
			messages = append(messages, notify.Msg(lang, "domain.soon", notify.Escape(name), notify.Escape(domain), days, date))
		}
	}
	return messages
}
