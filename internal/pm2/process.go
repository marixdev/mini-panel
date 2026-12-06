// Package pm2 describes the public subset of PM2 process inventory.
package pm2

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
)

// Process deliberately excludes the environment and arguments reported by PM2.
type Process struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	Namespace string `json:"namespace"`
	PID       int    `json:"pid"`
	Status    string `json:"status"`
}

// Inventory returns processes whose configured working directory belongs to
// the specified website. The PM2 command must run as the owning site account.
func Inventory(data []byte, root string) ([]Process, error) {
	if !filepath.IsAbs(root) || filepath.Clean(root) == string(filepath.Separator) {
		return nil, errors.New("invalid website root")
	}
	var entries []struct {
		ID   int    `json:"pm_id"`
		Name string `json:"name"`
		PID  int    `json:"pid"`
		Env  struct {
			CWD       string `json:"pm_cwd"`
			Namespace string `json:"namespace"`
			Status    string `json:"status"`
		} `json:"pm2_env"`
	}
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, errors.New("invalid PM2 process inventory")
	}
	result := make([]Process, 0, len(entries))
	for _, entry := range entries {
		if !filepath.IsAbs(entry.Env.CWD) {
			continue
		}
		rel, err := filepath.Rel(root, entry.Env.CWD)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		result = append(result, Process{
			ID: entry.ID, Name: entry.Name, Namespace: entry.Env.Namespace,
			PID: entry.PID, Status: entry.Env.Status,
		})
	}
	return result, nil
}
