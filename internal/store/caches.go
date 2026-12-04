package store

import (
	"fmt"
	"time"
)

// SiteCache is a website's own Redis or Memcached server and the memory it may use.
type SiteCache struct {
	Site     string `json:"site"`
	Kind     string `json:"kind"` // redis or memcached
	MemoryMB int    `json:"memory_mb"`
}

// SetSiteCache turns a site's cache on with the given memory, or changes the memory of one that is on.
func (s *Store) SetSiteCache(site, kind string, memoryMB int) error {
	res, err := s.db.Exec(`INSERT INTO site_caches (site_id, kind, memory_mb, created_at) SELECT id, ?, ?, ? FROM sites WHERE name = ?
ON CONFLICT(site_id, kind) DO UPDATE SET memory_mb = excluded.memory_mb`, kind, memoryMB, time.Now().Unix(), site)
	if err != nil {
		return wrap(err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return fmt.Errorf("site %q: %w", site, ErrNotFound)
	}
	return nil
}

// DeleteSiteCache turns a site's cache off. It is not an error when it was off.
func (s *Store) DeleteSiteCache(site, kind string) error {
	_, err := s.db.Exec(`DELETE FROM site_caches WHERE kind = ? AND site_id = (SELECT id FROM sites WHERE name = ?)`, kind, site)
	return err
}

// ListSiteCaches returns the caches of one site, or of every site when site is empty, ordered by site and kind.
func (s *Store) ListSiteCaches(site string) ([]SiteCache, error) {
	q := `SELECT s.name, c.kind, c.memory_mb FROM site_caches c JOIN sites s ON s.id = c.site_id`
	args := []any{}
	if site != "" {
		q += ` WHERE s.name = ?`
		args = append(args, site)
	}
	rows, err := s.db.Query(q+` ORDER BY s.name, c.kind`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SiteCache{}
	for rows.Next() {
		var c SiteCache
		if err := rows.Scan(&c.Site, &c.Kind, &c.MemoryMB); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}
