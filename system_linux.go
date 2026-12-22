package main

import (
	"errors"
	"os/exec"
)

func quiet(c *exec.Cmd)      {}
func openApp(u string) error { return exec.Command("xdg-open", u).Start() }
func browse() (string, error) {
	return "", errors.New("Saisis un chemin absolu. Le sélecteur de dossier est réservé à Windows.")
}
func openFolder(dir string, code bool) error {
	if code {
		return exec.Command("code", dir).Start()
	}
	return openApp(dir)
}

func showProblem(message string) { println(message) }
