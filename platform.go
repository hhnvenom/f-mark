package main

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// defaultDataDir picks where the app keeps its copies when -dir is not given:
//   - inside a macOS .app bundle: ~/Documents/fmark (macOS runs unsigned
//     apps from a read-only location, so nothing can be written next to them)
//   - otherwise: fmark-data next to the executable, so the app is portable
//   - if that folder is not writable: ~/Documents/fmark
//
// legacyDir is where an earlier build kept files edited in place, to migrate.
func defaultDataDir() (dir, legacyDir string, err error) {
	exe, err := os.Executable()
	if err != nil {
		return "", "", err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	exeDir := filepath.Dir(exe)
	inBundle := strings.HasSuffix(filepath.ToSlash(exeDir), ".app/Contents/MacOS")
	if !inBundle && writable(exeDir) {
		dir := filepath.Join(exeDir, "fmark-data")
		return dir, exeDir, os.MkdirAll(dir, 0o755)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	dir = filepath.Join(home, "Documents", "fmark")
	return dir, "", os.MkdirAll(dir, 0o755)
}

func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".fmark-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

// openURL opens a web page or a folder with the system's default handler.
func openURL(target string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", target)
	case "windows":
		if strings.HasPrefix(target, "http") {
			cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", target)
		} else {
			cmd = exec.Command("explorer", target)
		}
	case "linux", "freebsd":
		cmd = exec.Command("xdg-open", target)
	default:
		return errors.New("không hỗ trợ mở trên hệ điều hành này")
	}
	return cmd.Start()
}
