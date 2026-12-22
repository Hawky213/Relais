package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

//go:embed dist/*
var assets embed.FS

type Config struct {
	Initialized bool
	Device      string
	Projects    []Project
}
type Server struct {
	sync.Mutex
	Config
	home    string
	checked map[string]int64
}
type Request struct {
	Action, Path, URL, Value, Head string
	Files                          []Change
}

// Optional HTTPS hint provided by a personal build. Never used as a remote
// until the user has explicitly confirmed the address in the connection form.
var suggestedRemote string

type Response struct {
	SuggestedRemote            string
	Device, Folder, Error, Git string
	Projects                   []State
}

func (a *Server) persist() error {
	b, e := json.MarshalIndent(a.Config, "", "  ")
	if e != nil {
		return e
	}
	path := filepath.Join(a.home, "projets.json")
	if e = os.WriteFile(path+".new", b, 0600); e != nil {
		return e
	}
	return os.Rename(path+".new", path)
}
func (a *Server) add(q Request) error {
	dir := filepath.Clean(q.Path)
	if !filepath.IsAbs(dir) || filepath.Dir(dir) == dir {
		return errors.New("Choisis un dossier de projet avec son chemin complet.")
	}
	for _, p := range a.Projects {
		if strings.EqualFold(p.Path, dir) {
			return errors.New("Ce projet est déjà présent.")
		}
	}
	if q.URL != "" && !github.MatchString(q.URL) {
		return errors.New("Utilise une adresse de type https://github.com/compte/projet.git")
	}
	if q.Action == "clone" {
		if q.URL == "" {
			return errors.New("Indique l’adresse du dépôt.")
		}
		if _, e := git(a.home, "clone", "--", q.URL, dir); e != nil {
			return e
		}
	}
	if info, e := os.Stat(dir); e != nil || !info.IsDir() {
		return errors.New("Ce dossier est introuvable.")
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); os.IsNotExist(err) {
		if _, e := git(dir, "rev-parse", "--show-toplevel"); e == nil {
			return errors.New("Ce dossier appartient déjà à un projet Git. Choisis sa racine.")
		}
		if _, e := git(dir, "init", "-b", "main"); e != nil {
			return e
		}
	} else if q.Action != "clone" {
		return a.register(q, dir)
	}
	{
		f, e := os.OpenFile(filepath.Join(dir, ".git", "info", "exclude"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
		if e != nil {
			return e
		}
		_, e = f.WriteString(exclusions)
		f.Close()
		if e != nil {
			return e
		}
	}
	return a.register(q, dir)
}
func (a *Server) register(q Request, dir string) error {
	remote, _ := git(dir, "remote", "get-url", "origin")
	if remote != "" && q.URL != "" && remote != q.URL {
		return errors.New("Le dossier a déjà une autre adresse origin. Importe-le sans ajouter d’adresse.")
	}
	if remote == "" && q.URL != "" {
		if _, e := git(dir, "remote", "add", "origin", q.URL); e != nil {
			return e
		}
		remote = q.URL
	}
	if !github.MatchString(remote) {
		remote = ""
	}
	p := Project{Path: dir, Remote: remote}
	if _, e := current(p); e != nil {
		return e
	}
	a.Projects = append(a.Projects, p)
	if q.Action == "clone" {
		a.checked[dir] = time.Now().Unix()
	}
	return a.persist()
}
func (a *Server) run(q Request) error {
	switch q.Action {
	case "list":
		return nil
	case "add", "clone":
		return a.add(q)
	case "demo":
		return a.demo()
	case "settings":
		name := strings.TrimSpace(q.Value)
		if name == "" || len(name) > 60 || strings.ContainsAny(name, "<>\r\n") {
			return errors.New("Nom d’ordinateur invalide.")
		}
		a.Device = name
		return a.persist()
	case "start", "refresh":
		var failures []string
		for _, p := range a.Projects {
			if p.Remote == "" {
				continue
			}
			delete(a.checked, p.Path)
			if e := fetch(p, q.Action == "start"); e != nil {
				failures = append(failures, filepath.Base(p.Path))
				continue
			}
			a.checked[p.Path] = time.Now().Unix()
		}
		if len(failures) > 0 {
			return errors.New("Dépôt non vérifié. Contrôle ta connexion et ton accès GitHub pour " + strings.Join(failures, ", ") + ".")
		}
		return nil
	}
	for i, p := range a.Projects {
		if p.Path != q.Path {
			continue
		}
		switch q.Action {
		case "remove":
			a.Projects = append(a.Projects[:i], a.Projects[i+1:]...)
			return a.persist()
		case "star":
			a.Projects[i].Star = !p.Star
			return a.persist()
		case "open", "code":
			return openFolder(p.Path, q.Action == "code")
		case "connect":
			if p.Remote != "" || !github.MatchString(q.URL) {
				return errors.New("Adresse GitHub HTTPS invalide ou dépôt déjà relié.")
			}
			if _, e := git(p.Path, "remote", "add", "origin", q.URL); e != nil {
				return e
			}
			a.Projects[i].Remote = q.URL
			return a.persist()
		}
		s, e := current(p)
		if e != nil {
			return e
		}
		if q.Head != s.Head || !reflect.DeepEqual(q.Files, s.Files) {
			return errors.New("Le projet a changé. Relis la liste des fichiers.")
		}
		switch q.Action {
		case "commit", "push":
			if len(s.Files) > 0 || q.Action == "commit" {
				if e = save(s, q.Value, a.Device); e != nil {
					return e
				}
			}
			if q.Action == "commit" {
				return nil
			}
			fallthrough
		case "pull":
			delete(a.checked, p.Path)
			if e = syncRepo(p, q.Action == "push"); e != nil {
				if q.Action == "push" && len(s.Files) > 0 {
					return fmt.Errorf("Version enregistrée sur ce PC. Envoi non confirmé. %w", e)
				}
				return e
			}
			a.checked[p.Path] = time.Now().Unix()
			return nil
		case "restore":
			return restore(s, q.Value, a.Device)
		}
	}
	return errors.New("Projet ou action introuvable.")
}
func (a *Server) handle(q Request) Response {
	a.Lock()
	defer a.Unlock()
	out := Response{}
	if github.MatchString(suggestedRemote) {
		out.SuggestedRemote = suggestedRemote
	}
	if e := a.load(); e != nil {
		return Response{Error: e.Error()}
	}
	if q.Action == "browse" {
		folder, e := browse()
		out.Folder = folder
		if e != nil {
			out.Error = e.Error()
		}
		return out
	}
	if _, e := exec.LookPath("git"); e != nil {
		out.Error = "Installe Git pour Windows puis relance Relais."
	} else {
		out.Git, _ = git(a.home, "--version")
		if e := a.run(q); e != nil {
			out.Error = e.Error()
		}
	}
	out.Device = a.Device
	for _, p := range a.Projects {
		s, e := current(p)
		if e != nil {
			s.Problem = e.Error()
		}
		s.Checked = a.checked[p.Path]
		out.Projects = append(out.Projects, s)
	}
	return out
}
func (a *Server) load() error {
	b, e := os.ReadFile(filepath.Join(a.home, "projets.json"))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var cfg Config
	if e = json.Unmarshal(b, &cfg); e != nil {
		return e
	}
	a.Config = cfg
	return nil
}
func (a *Server) ensureProject(dir string) error {
	dir = filepath.Clean(dir)
	for _, p := range a.Projects {
		if strings.EqualFold(p.Path, dir) {
			_, e := current(p)
			return e
		}
	}
	return a.add(Request{Action: "add", Path: dir})
}
func main() {
	if e := startApp(); e != nil {
		showProblem(e.Error())
		os.Exit(1)
	}
}
func startApp() error {
	base, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	home := filepath.Join(base, "Relais")
	if e = os.MkdirAll(home, 0700); e != nil {
		return e
	}
	hostname, _ := os.Hostname()
	a := &Server{home: home, Config: Config{Device: hostname}, checked: map[string]int64{}}
	if e = a.load(); e != nil {
		return e
	}
	if e = prepare(a); e != nil {
		return e
	}
	if len(os.Args) == 3 && os.Args[1] == "--enregistrer" {
		return a.ensureProject(os.Args[2])
	}
	if len(os.Args) == 2 {
		if fi, err := os.Stat(os.Args[1]); err == nil && fi.IsDir() {
			if e = a.ensureProject(os.Args[1]); e != nil {
				return e
			}
		}
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	host := ln.Addr().String()
	origin := "http://" + host
	token := hex.EncodeToString(randBytes())
	static, _ := fs.Sub(assets, "dist")
	files := http.FileServerFS(static)
	var last atomic.Int64
	touch := func() { last.Store(time.Now().Unix()) }
	touch()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'; object-src 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Host != host {
			http.Error(w, "Accès refusé", 403)
			return
		}
		if r.URL.Path != "/api" {
			files.ServeHTTP(w, r)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("X-Relais") != token {
			http.Error(w, "Accès refusé", 403)
			return
		}
		var q Request
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(&q) != nil {
			http.Error(w, "Requête incorrecte", 400)
			return
		}
		touch()
		w.Header().Set("Content-Type", "application/json")
		if q.Action == "ping" {
			fmt.Fprint(w, "{}")
			return
		}
		json.NewEncoder(w).Encode(a.handle(q))
		touch()
	})
	link := origin + "/#" + token
	if os.Getenv("RELAIS_HEADLESS") == "1" {
		fmt.Println(link)
	} else if e = openApp(link); e != nil {
		return e
	}
	go func() {
		for range time.Tick(time.Minute) {
			if time.Now().Unix()-last.Load() > 240 && a.TryLock() {
				os.Exit(0)
			}
		}
	}()
	server := http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second}
	return server.Serve(ln)
}
func randBytes() []byte { b := make([]byte, 32); rand.Read(b); return b }
