package main

import (
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func quiet(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func openApp(u string) error {
	for _, base := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		exe := filepath.Join(os.Getenv(base), "Microsoft", "Edge", "Application", "msedge.exe")
		if filepath.IsAbs(exe) && exec.Command(exe, "--app="+u, "--window-size=1300,860").Start() == nil {
			return nil
		}
	}
	return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u).Start()
}
func browse() (string, error) {
	c := exec.Command("powershell.exe", "-NoProfile", "-STA", "-Command", `[Console]::OutputEncoding=[Text.UTF8Encoding]::new(); Add-Type -AssemblyName System.Windows.Forms; $d=New-Object Windows.Forms.FolderBrowserDialog; $d.Description='Relais'; if($d.ShowDialog() -eq 'OK'){$d.SelectedPath}`)
	quiet(c)
	b, e := c.Output()
	return strings.TrimSpace(string(b)), e
}
func openFolder(dir string, code bool) error {
	if code {
		u := url.URL{Scheme: "vscode", Host: "file", Path: "/" + filepath.ToSlash(dir)}
		return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u.String()).Start()
	}
	return exec.Command("explorer.exe", dir).Start()
}

func showProblem(message string) {
	if len(os.Args) > 1 && os.Args[1] == "--enregistrer" {
		println(message)
		return
	}
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", `Add-Type -AssemblyName System.Windows.Forms; [Windows.Forms.MessageBox]::Show($env:RELAIS_PROBLEM, 'Relais')`)
	cmd.Env = append(os.Environ(), "RELAIS_PROBLEM="+message)
	quiet(cmd)
	_ = cmd.Run()
}
