// Package files serves files from a base directory.
package files

import (
	"net/http"
	"os"
	"path/filepath"
)

// Serve writes the file named by the "name" query parameter.
func Serve(base string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		name := r.URL.Query().Get("name")
		data, err := os.ReadFile(filepath.Join(base, name))
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		_, _ = w.Write(data)
	}
}
