//go:build portable

package main

import (
	_ "embed"
	"os"
	"path/filepath"
)

//go:embed package/MinGit.zip
var minGit []byte

//go:embed package/Relais.bundle
var releaseBundle []byte

func prepare(a *Server) error {
	root, e := os.UserCacheDir()
	if e != nil {
		return e
	}
	base := filepath.Join(root, "Relais")
	dir, e := installGit(base, minGit)
	if e != nil {
		return e
	}
	// Only affect the current process and commands it starts.
	if e = os.Setenv("PATH", filepath.Join(dir, "cmd")+string(os.PathListSeparator)+os.Getenv("PATH")); e != nil {
		return e
	}
	if _, e = git(a.home, "--version"); e != nil {
		return e
	}
	return a.seed(base, releaseBundle)
}
