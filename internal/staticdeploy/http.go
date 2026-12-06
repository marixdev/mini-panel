package staticdeploy

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"strings"
)

// Handler serves one site's upload endpoint. The token is supplied as a
// digest, so the server does not need to retain the original credential.
func (r *Releases) Handler(tokenHash [sha256.Size]byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Path != "/" {
			http.NotFound(w, req)
			return
		}
		if req.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		token, ok := strings.CutPrefix(req.Header.Get("Authorization"), "Bearer ")
		digest := sha256.Sum256([]byte(token))
		if !ok || token == "" || subtle.ConstantTimeCompare(digest[:], tokenHash[:]) != 1 {
			http.Error(w, "invalid deployment token", http.StatusForbidden)
			return
		}
		req.Body = http.MaxBytesReader(w, req.Body, r.limits.UploadBytes+1)
		release, existing, err := r.Deploy(req.Body, req.Header.Get("X-Artifact-SHA256"))
		if err != nil {
			// Extraction errors can include local filesystem paths.
			http.Error(w, "deployment rejected", http.StatusUnprocessableEntity)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		if !existing {
			w.WriteHeader(http.StatusCreated)
		}
		_ = json.NewEncoder(w).Encode(struct {
			Digest   string `json:"digest"`
			Existing bool   `json:"existing"`
		}{release, existing})
	})
}
