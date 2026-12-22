package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func state(t *testing.T, p Project) State { t.Helper(); s, e := current(p); must(t, e); return s }
func write(t *testing.T, p Project, name, value string) {
	must(t, os.WriteFile(filepath.Join(p.Path, name), []byte(value), 0600))
}
func TestTwoPC(t *testing.T) {
	home := t.TempDir()
	repo := filepath.Join(home, "origin.git")
	_, e := git(home, "init", "--bare", "-b", "main", repo)
	must(t, e)
	clone := func(name string) Project {
		p := Project{Path: filepath.Join(home, name), Remote: repo, Example: true}
		_, e := git(home, "clone", repo, p.Path)
		must(t, e)
		return p
	}
	a := clone("PC fixe")
	write(t, a, "code.py", "one")
	must(t, save(state(t, a), "v1", "PC 1"))
	must(t, syncRepo(a, true))
	first := state(t, a).Head
	b := clone("Portable")
	write(t, b, "code.py", "two")
	must(t, save(state(t, b), "v2", "PC 2"))
	must(t, syncRepo(b, true))
	write(t, a, "code.py", "pending")
	if syncRepo(a, false) == nil {
		t.Fatal("dirty pull")
	}
	write(t, a, "code.py", "one")
	must(t, syncRepo(a, false))
	if state(t, a).Head != state(t, b).Head {
		t.Fatal("heads")
	}
	must(t, restore(state(t, a), first, "PC 1"))
	data, e := os.ReadFile(filepath.Join(a.Path, "code.py"))
	must(t, e)
	if string(data) != "one" || len(state(t, a).Log) != 3 {
		t.Fatal("restore")
	}
	must(t, syncRepo(a, true))
	must(t, syncRepo(b, false))
	for i, p := range []Project{a, b} {
		write(t, p, "code.py", string(rune('a'+i)))
		must(t, save(state(t, p), "diverge", "PC"))
	}
	must(t, syncRepo(b, true))
	prev := state(t, a)
	if syncRepo(a, true) == nil || syncRepo(a, false) == nil || !reflect.DeepEqual(prev.Log, state(t, a).Log) {
		t.Fatal("conflict")
	}
}
func TestLocal(t *testing.T) {
	a := &Server{home: t.TempDir(), Config: Config{Device: "Test"}}
	dir := t.TempDir()
	must(t, a.add(Request{Path: dir}))
	p := a.Projects[0]
	write(t, p, ".env", "example")
	write(t, p, "main.rs", "fn main() {}")
	if len(state(t, p).Files) != 1 {
		t.Fatal("exclude")
	}
	must(t, save(state(t, p), "test", "PC"))
	write(t, p, "credentials.json", "{}")
	if save(state(t, p), "test", "PC") == nil {
		t.Fatal("secret")
	}
	if a.run(Request{Action: "push", Path: p.Path, Head: "stale"}) == nil {
		t.Fatal("stale edit")
	}
	if a.run(Request{Action: "connect", Path: p.Path, URL: "https://example.com/project"}) == nil {
		t.Fatal("remote")
	}
	must(t, a.run(Request{Action: "remove", Path: p.Path}))
	if _, e := os.Stat(filepath.Join(p.Path, "main.rs")); e != nil {
		t.Fatal("removed file")
	}
}
func TestDemo(t *testing.T) {
	a := &Server{home: t.TempDir(), checked: map[string]int64{}}
	out := a.handle(Request{Action: "demo"})
	if out.Error != "" || len(out.Projects) != 4 || out.Projects[2].Behind != 1 {
		t.Fatal(out)
	}
}

func TestOfflineAndRecovery(t *testing.T) {
	home := t.TempDir()
	repo := filepath.Join(home, "remote.git")
	_, e := git(home, "init", "--bare", "-b", "main", repo)
	must(t, e)
	p := Project{Path: filepath.Join(home, "Projet été"), Remote: repo, Example: true}
	_, e = git(home, "clone", repo, p.Path)
	must(t, e)
	a := &Server{home: home, Config: Config{Device: "PC", Projects: []Project{p}}, checked: map[string]int64{}}
	write(t, p, "code[1].js", "un")
	must(t, os.Rename(repo, repo+".offline"))
	s := state(t, p)
	if a.run(Request{Path: p.Path, Action: "push", Files: s.Files, Value: "hors ligne"}) == nil {
		t.Fatal("unconfirmed push")
	}
	s = state(t, p)
	if s.Head == "" || s.Ahead != 1 || len(s.Files) != 0 {
		t.Fatal("missing offline snapshot")
	}
	must(t, os.Rename(repo+".offline", repo))
	must(t, a.run(Request{Path: p.Path, Action: "push", Head: s.Head}))
	if state(t, p).Ahead != 0 {
		t.Fatal("not published")
	}
	must(t, os.Rename(filepath.Join(p.Path, "code[1].js"), filepath.Join(p.Path, "code2.js")))
	must(t, save(state(t, p), "déplacement", "PC"))
	must(t, restore(state(t, p), s.Head, "PC"))
	if _, e = os.Stat(filepath.Join(p.Path, "code2.js")); !os.IsNotExist(e) {
		t.Fatal("extra file after restore")
	}
}

func TestSecretHistory(t *testing.T) {
	home := t.TempDir()
	repo := filepath.Join(home, "remote.git")
	_, e := git(home, "init", "--bare", "-b", "main", repo)
	must(t, e)
	p := Project{Path: filepath.Join(home, "projet"), Remote: repo, Example: true}
	_, e = git(home, "clone", repo, p.Path)
	must(t, e)
	write(t, p, ".env", "EXAMPLE=true")
	_, e = git(p.Path, "add", "-f", ".env")
	must(t, e)
	_, e = git(p.Path, append(identity("PC"), "commit", "-m", "ancienne version")...)
	must(t, e)
	_, e = git(p.Path, "rm", ".env")
	must(t, e)
	_, e = git(p.Path, append(identity("PC"), "commit", "-m", "suppression")...)
	must(t, e)
	if syncRepo(p, true) == nil {
		t.Fatal("secret in history")
	}
	remote, e := git(p.Path, "ls-remote", "origin")
	must(t, e)
	if remote != "" {
		t.Fatal("unexpected remote commit")
	}
}
