package main

import (
	"errors"
	"os"
	"path/filepath"
	"time"
)

func (a *Server) demo() error {
	for _, p := range a.Projects {
		if p.Example {
			return errors.New("Les exemples sont déjà chargés.")
		}
	}
	base, e := os.MkdirTemp(a.home, "Exemples-")
	if e != nil {
		return e
	}
	for i, name := range []string{"Orbit Studio", "Atlas API", "Forma UI", "Notes CLI"} {
		remote := filepath.Join(base, "depots", name+".git")
		dir := filepath.Join(base, name)
		if _, e = git(base, "init", "--bare", "-b", "main", remote); e != nil {
			return e
		}
		if _, e = git(base, "clone", remote, dir); e != nil {
			return e
		}
		p := Project{dir, remote, i < 2, true}
		change := func(location, file, body, title, pc string) error {
			if err := os.WriteFile(filepath.Join(location, file), []byte(body+"\n"), 0600); err != nil {
				return err
			}
			st, err := current(Project{Path: location})
			if err != nil {
				return err
			}
			return save(st, title, pc)
		}
		if e = change(dir, "README.md", "# "+name, "Création du projet", "PC fixe"); e != nil {
			return e
		}
		file := []string{"index.html", "server.py", "theme.css", "main.go"}[i]
		body := []string{"<h1>Orbit Studio</h1>", "print('Atlas')", "body { color: #202125 }", "package main\nfunc main() { println(123) }"}[i]
		if e = change(dir, file, body, []string{"Nouvelle page d’accueil", "Ajout du serveur", "Palette de couleurs", "Création de la commande"}[i], "PC fixe"); e != nil {
			return e
		}
		if e = syncRepo(p, true); e != nil {
			return e
		}
		if i == 0 {
			if e = os.WriteFile(filepath.Join(dir, "style.css"), []byte("body { margin: 0 }\n"), 0600); e != nil {
				return e
			}
			if e = os.WriteFile(filepath.Join(dir, file), []byte(body+"\n<footer>Orbit</footer>"), 0600); e != nil {
				return e
			}
		}
		if i == 2 {
			other := filepath.Join(base, "portable")
			if _, e = git(base, "clone", remote, other); e != nil {
				return e
			}
			if e = change(other, file, "body { color: navy }", "Réglage du contraste", "Portable"); e != nil {
				return e
			}
			if e = syncRepo(Project{Path: other, Remote: remote, Example: true}, true); e != nil {
				return e
			}
			if e = fetch(p, false); e != nil {
				return e
			}
		}
		a.Projects = append(a.Projects, p)
		a.checked[p.Path] = time.Now().Unix()
	}
	return a.persist()
}
