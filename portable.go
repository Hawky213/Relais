package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const minGitDigest = "e9a9cad9be796c049d2bf709aadb728d85615011675b8e0c67548bda66f30d28"

// Extract only the pinned Windows package, in a new folder. Publish it by a
// directory rename so a failed first launch cannot leave a half-working Git.
func installGit(base string, payload []byte) (string, error) {
	dir := filepath.Join(base, "MinGit-2.56.1.2")
	exe := filepath.Join(dir, "cmd", "git.exe")
	if info, err := os.Stat(exe); err == nil && info.Mode().IsRegular() {
		return dir, nil
	}
	if fmt.Sprintf("%x", sha256.Sum256(payload)) != minGitDigest {
		return "", errors.New("Archive Git incorrecte. Télécharge à nouveau Relais.")
	}
	z, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(base, 0700); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(base, "Git-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	for _, item := range z.File {
		if !filepath.IsLocal(item.Name) || item.Mode()&os.ModeSymlink != 0 {
			return "", errors.New("Entrée Git non valide")
		}
		path := filepath.Join(tmp, item.Name)
		if item.FileInfo().IsDir() {
			if err = os.MkdirAll(path, 0700); err != nil {
				return "", err
			}
			continue
		}
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return "", err
		}
		if err = copyEntry(path, item); err != nil {
			return "", err
		}
	}
	for _, file := range []string{"cmd/git.exe", "ucrt64/bin/git-credential-manager.exe", "etc/gitconfig", "LICENSE.txt"} {
		if _, err = os.Stat(filepath.Join(tmp, file)); err != nil {
			return "", err
		}
	}
	if err = os.Rename(tmp, dir); err != nil {
		if _, second := os.Stat(exe); second != nil {
			return "", err
		}
	}
	return dir, nil
}
func copyEntry(path string, f *zip.File) error {
	in, err := f.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	return errors.Join(err, out.Close())
}

// Never replace an existing project or reconnect one removed by the user.
func (a *Server) seed(base string, bundle []byte) error {
	if a.Initialized {
		return nil
	}
	for _, p := range a.Projects {
		if strings.EqualFold(filepath.Base(p.Path), "Relais") {
			a.Initialized = true
			return a.persist()
		}
	}
	dir := filepath.Join(base, "Projets", "Relais")
	if _, e := os.Lstat(dir); !os.IsNotExist(e) {
		if e != nil {
			return e
		}
		a.Initialized = true
		return a.persist()
	}
	if e := os.MkdirAll(filepath.Dir(dir), 0700); e != nil {
		return e
	}
	staging, e := os.MkdirTemp(base, "Import-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(staging)
	src := filepath.Join(staging, "Relais.bundle")
	if e = os.WriteFile(src, bundle, 0600); e != nil {
		return e
	}
	work := filepath.Join(staging, "projet")
	if _, e = git(staging, "clone", "--branch", "main", "--", filepath.ToSlash(src), filepath.ToSlash(work)); e != nil {
		return e
	}
	if _, e = git(work, "remote", "remove", "origin"); e != nil {
		return e
	}
	if _, e = git(work, "fsck", "--no-progress"); e != nil {
		return e
	}
	if e = os.Rename(work, dir); e != nil {
		return e
	}
	a.Initialized = true
	return a.register(Request{Action: "add"}, dir)
}
