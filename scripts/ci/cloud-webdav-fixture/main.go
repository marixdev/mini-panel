package main

import (
	"log"
	"net/http"
	"os"

	"golang.org/x/net/webdav"
)

func main() {
	if err := os.MkdirAll("/tmp/cloud-remote", 0700); err != nil {
		log.Fatal(err)
	}
	h := &webdav.Handler{FileSystem: webdav.Dir("/tmp/cloud-remote"), LockSystem: webdav.NewMemLS()}
	log.Fatal(http.ListenAndServe("127.0.0.1:18089", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "fixture" || pass != "lab-password" {
			w.Header().Set("WWW-Authenticate", `Basic realm="lab"`)
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		h.ServeHTTP(w, r)
	})))
}
