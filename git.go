package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Project struct {
	Path, Remote  string
	Star, Example bool
}
type Change struct{ Kind, File string }
type Version struct{ ID, Title, Date, Device string }
type State struct {
	Project
	Name, Branch, Problem, Head string
	Checked                     int64
	Ahead, Behind               int
	Files                       []Change
	Log                         []Version
}

var github = regexp.MustCompile(`^https://github\.com/[a-zA-Z0-9-]+/[a-zA-Z0-9_][a-zA-Z0-9_.-]*$`)
var secret = regexp.MustCompile(`(?i)(^|/)(\.env(\..*)?|.*\.(key|pem|pfx|p12)|id_(rsa|ed25519|dsa|ecdsa)|credentials\.json|\.npmrc|\.pypirc|\.netrc)$`)

const exclusions = `
# Relais
.env
.env.*
*.key
*.pem
*.pfx
*.p12
.npmrc
.netrc
node_modules/
.venv/
__pycache__/
target/
dist/
`

func git(dir string, args ...string) (string, error) {
	return gitInput(dir, "", args...)
}
func gitInput(dir, input string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.quotepath=false", "-c", "color.ui=false", "-c", "core.fsmonitor=false"}, args...)...)
	cmd.Dir = dir
	if input != "" {
		cmd.Stdin = strings.NewReader(input)
	}
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0", "GIT_MERGE_AUTOEDIT=no")
	quiet(cmd)
	var out, stderr bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &stderr
	if e := cmd.Run(); e != nil {
		if ctx.Err() != nil {
			return "", errors.New("Délai dépassé. Vérifie ta connexion et actualise le projet.")
		}
		s := strings.TrimSpace(stderr.String())
		if s == "" {
			s = e.Error()
		}
		if len(s) > 700 {
			s = s[:700]
		}
		return "", errors.New(s)
	}
	return strings.TrimRight(out.String(), "\r\n"), nil
}
func identity(device string) []string {
	return []string{"-c", "user.name=" + device, "-c", "user.email=relais@localhost"}
}
func current(p Project) (State, error) {
	s := State{Project: p, Name: filepath.Base(p.Path)}
	root, e := git(p.Path, "rev-parse", "--show-toplevel")
	if e != nil {
		return s, errors.New("Dépôt introuvable. Vérifie le dossier et Git.")
	}
	abs, e := filepath.EvalSymlinks(p.Path)
	if e != nil || !strings.EqualFold(filepath.Clean(root), abs) {
		return s, errors.New("Sélectionne la racine du dépôt.")
	}
	s.Branch, e = git(p.Path, "symbolic-ref", "--quiet", "--short", "HEAD")
	if e != nil {
		return s, errors.New("Aucune branche active. Reviens sur ta branche dans Git.")
	}
	gitDir, err := git(p.Path, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return s, err
	}
	for _, file := range []string{"MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-apply", "rebase-merge", "BISECT_LOG"} {
		loc := filepath.Join(gitDir, file)
		if _, err = os.Stat(loc); err == nil {
			return s, errors.New("Termine l’opération Git en cours avant de continuer.")
		}
	}
	raw, e := git(p.Path, "status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all")
	if e != nil {
		return s, e
	}
	for _, line := range strings.Split(raw, "\x00") {
		if len(line) > 3 {
			s.Files = append(s.Files, Change{strings.TrimSpace(line[:2]), line[3:]})
		}
	}
	s.Head, _ = git(p.Path, "rev-parse", "--verify", "HEAD")
	if s.Head != "" {
		raw, e = git(p.Path, "log", "-80", "-z", "--format=%H%x00%s%x00%cI%x00%cn")
		if e != nil {
			return s, e
		}
		cols := strings.Split(raw, "\x00")
		for len(cols) >= 4 {
			s.Log = append(s.Log, Version{cols[0], cols[1], cols[2], cols[3]})
			cols = cols[4:]
		}
	}
	if p.Remote != "" {
		if e = verifyRemote(p); e != nil {
			return s, e
		}
		ref := "refs/remotes/origin/" + s.Branch
		if _, e = git(p.Path, "rev-parse", "--verify", ref); e == nil {
			if s.Head == "" {
				return s, errors.New("Branche locale vide. Clone le dépôt dans un nouveau dossier.")
			}
			counts, e := git(p.Path, "rev-list", "--left-right", "--count", "HEAD..."+ref)
			if e != nil {
				return s, e
			}
			if _, e = fmt.Sscan(counts, &s.Ahead, &s.Behind); e != nil {
				return s, e
			}
		} else if s.Head != "" {
			n, e := git(p.Path, "rev-list", "--count", "HEAD")
			if e != nil {
				return s, e
			}
			fmt.Sscan(n, &s.Ahead)
		}
	}
	return s, nil
}
func verifyRemote(p Project) error {
	if p.Remote == "" || (!p.Example && !github.MatchString(p.Remote)) {
		return errors.New("Connecte un dépôt GitHub en HTTPS.")
	}
	for _, mode := range [][]string{{}, {"--push"}} {
		u, e := git(p.Path, append(append([]string{"remote", "get-url", "--all"}, mode...), "origin")...)
		if p.Example && filepath.IsAbs(u) && strings.EqualFold(filepath.Clean(u), filepath.Clean(p.Remote)) && !strings.Contains(u, "\n") {
			continue
		}
		if e != nil || u != p.Remote {
			return errors.New("L’adresse du dépôt a changé. Retire le projet de la liste puis importe-le à nouveau.")
		}
	}
	return nil
}
func fetch(p Project, automatic bool) error {
	if e := verifyRemote(p); e != nil {
		return e
	}
	args := []string{"fetch", "--no-tags", "--prune", "--no-recurse-submodules", "origin", "+refs/heads/*:refs/remotes/origin/*"}
	if automatic {
		args = append([]string{"-c", "credential.interactive=false"}, args...)
	}
	_, e := git(p.Path, args...)
	return e
}
func validateFiles(dir string, files []string) error {
	for _, f := range files {
		if secret.MatchString(f) {
			return fmt.Errorf("Fichier potentiellement sensible bloqué : %s. Vérifie le dépôt et les exclusions.", f)
		}
		if st, err := os.Lstat(filepath.Join(dir, f)); err == nil && st.Size() >= 100*1024*1024 {
			return fmt.Errorf("Fichier de 100 Mio ou plus : %s. Retire-le de la sélection Git.", f)
		}
	}
	return nil
}
func save(s State, title, device string) error {
	if len(s.Files) == 0 || strings.TrimSpace(title) == "" {
		return errors.New("Indique un nom de version et modifie au moins un fichier.")
	}
	var names []string
	for _, f := range s.Files {
		if strings.HasSuffix(f.File, "/") {
			return errors.New("Projet Git imbriqué détecté. Ajoute ce projet séparément et exclus-le dans le .gitignore du dossier parent.")
		}
		if f.Kind != "D" {
			names = append(names, f.File)
		}
		if len(f.Kind) > 1 && f.Kind != "??" {
			return errors.New("Index partiel ou conflit détecté. Termine cette opération dans Git.")
		}
	}
	if e := validateFiles(s.Path, names); e != nil {
		return e
	}
	// Only stage paths that were listed in the confirmation dialog.
	var paths []string
	index, e := git(s.Path, "ls-files", "-z")
	if e != nil {
		return e
	}
	tracked := map[string]bool{}
	for _, f := range strings.Split(index, "\x00") {
		tracked[f] = true
	}
	for _, f := range s.Files {
		// A deletion already staged has no matching path in the index.
		if f.Kind != "D" || tracked[f.File] {
			paths = append(paths, f.File)
		}
	}
	if len(paths) > 0 {
		if _, e := gitInput(s.Path, strings.Join(paths, "\x00")+"\x00", "--literal-pathspecs", "add", "-A", "--pathspec-from-file=-", "--pathspec-file-nul"); e != nil {
			return e
		}
	}
	staged, e := git(s.Path, "ls-files", "-z")
	if e != nil {
		return e
	}
	if e = validateFiles(s.Path, strings.Split(staged, "\x00")); e != nil {
		return e
	}
	_, e = git(s.Path, append(identity(device), "commit", "-m", title)...)
	return e
}
func syncRepo(p Project, push bool) error {
	if e := fetch(p, false); e != nil {
		return e
	}
	s, e := current(p)
	if e != nil {
		return e
	}
	if s.Behind > 0 && s.Ahead > 0 {
		return errors.New("Les deux PC ont créé des versions différentes. Les deux historiques sont préservés. Résous la divergence dans Git ou VS Code.")
	}
	if push {
		if s.Behind > 0 {
			return errors.New("Récupère les nouvelles versions avant d’envoyer.")
		}
		if s.Head == "" {
			return errors.New("Crée une première version.")
		}
		remoteRef := "refs/heads/" + s.Branch
		// Check all newly published snapshots, including files deleted before the latest commit.
		rev := s.Head
		ref := "refs/remotes/origin/" + s.Branch
		if _, err := git(p.Path, "rev-parse", "--verify", ref); err == nil {
			rev = ref + ".." + s.Head
		}
		changed, e := git(p.Path, "log", "--format=", "--name-only", "--no-renames", "--diff-filter=AMT", "-m", "-z", rev)
		if e != nil {
			return e
		}
		if e = validateFiles(p.Path, strings.Split(changed, "\x00")); e != nil {
			return e
		}
		if _, e = git(p.Path, "-c", "push.followTags=false", "push", "--no-recurse-submodules", "origin", s.Head+":"+remoteRef); e != nil {
			return e
		}
		result, e := git(p.Path, "ls-remote", "--heads", "origin", remoteRef)
		if e != nil || !strings.HasPrefix(result, s.Head+"\t") {
			return errors.New("Envoi non confirmé. Actualise pour vérifier le dépôt.")
		}
		return fetch(p, false)
	}
	if len(s.Files) > 0 {
		return errors.New("Enregistre tes modifications locales avant de récupérer les versions.")
	}
	if s.Behind == 0 {
		return nil
	}
	_, e = git(p.Path, "merge", "--ff-only", "--no-overwrite-ignore", "refs/remotes/origin/"+s.Branch)
	return e
}
func restore(s State, id, device string) error {
	if len(s.Files) > 0 {
		return errors.New("Enregistre tes modifications avant la restauration.")
	}
	var target Version
	for _, v := range s.Log {
		if v.ID == id {
			target = v
		}
	}
	if target.ID == "" || id == s.Head {
		return errors.New("Sélectionne une version antérieure.")
	}
	next, e := git(s.Path, append(identity(device), "commit-tree", id+"^{tree}", "-p", s.Head, "-m", "Restauration · "+target.Title)...)
	if e != nil {
		return e
	}
	_, e = git(s.Path, "merge", "--ff-only", "--no-overwrite-ignore", next)
	return e
}
