package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPackagedGit(t *testing.T) {
	b, e := os.ReadFile("package/MinGit.zip")
	if os.IsNotExist(e) {
		t.Skip("MinGit absent en développement")
	}
	must(t, e)
	base := t.TempDir()
	if _, e = installGit(base, []byte("wrong")); e == nil {
		t.Fatal("invalid MinGit accepted")
	}
	dir, e := installGit(base, b)
	must(t, e)
	again, e := installGit(base, b)
	must(t, e)
	if again != dir {
		t.Fatal("reinstall")
	}
}

func TestFirstLaunch(t *testing.T) {
	b, e := os.ReadFile("package/Relais.bundle")
	if os.IsNotExist(e) {
		t.Skip("archive de distribution absente")
	}
	must(t, e)
	base := t.TempDir()
	a := &Server{home: base, Config: Config{Device: "Bureau"}}
	must(t, a.seed(base, b))
	if len(a.Projects) != 1 {
		t.Fatal("project not registered")
	}
	p := a.Projects[0]
	if remote, e := git(p.Path, "remote"); remote != "" || e != nil {
		t.Fatal("leftover remote", remote, e)
	}
	s := state(t, p)
	if s.Head == "" || len(s.Files) > 0 {
		t.Fatal("invalid source checkout", s.Files)
	}
	write(t, p, "fichier-perso", "ne pas remplacer")
	must(t, a.run(Request{Action: "remove", Path: p.Path}))
	a = &Server{home: base}
	must(t, a.load())
	must(t, a.seed(base, b))
	if len(a.Projects) != 0 {
		t.Fatal("re-added removed project")
	}
	_, e = os.Stat(filepath.Join(p.Path, "fichier-perso"))
	must(t, e)
}

func TestRegisterOnBothComputers(t *testing.T) {
	for _, name := range []string{"Bureau", "Portable"} {
		base := t.TempDir()
		project := filepath.Join(base, "Mon projet")
		must(t, os.Mkdir(project, 0700))
		a := &Server{home: base, Config: Config{Device: name}}
		must(t, a.ensureProject(project))
		other := &Server{home: base}
		must(t, other.load())
		must(t, other.ensureProject(project))
		if len(other.Projects) != 1 || other.Device != name {
			t.Fatal("configuration perdue")
		}
		if other.Projects[0].Remote != "" {
			t.Fatal("remote créé sans consentement")
		}
	}
}
