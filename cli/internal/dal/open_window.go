// SPDX-License-Identifier: Apache-2.0

package dal

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// appBrowser is a browser that opens a page in an app window: with no tabs,
// address bar or toolbar.
type appBrowser struct {
	name string
	// paths are where its program is, by operating system; a bare name is
	// looked up in PATH.
	paths map[string][]string
}

// listAppBrowsers returns the browsers that take --app, in the order they
// are tried.
func listAppBrowsers() []appBrowser {
	return []appBrowser{
		{name: "Google Chrome", paths: map[string][]string{
			"darwin":  {"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome", "~/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"},
			"linux":   {"google-chrome", "google-chrome-stable"},
			"windows": {`%ProgramFiles%\Google\Chrome\Application\chrome.exe`, `%ProgramFiles(x86)%\Google\Chrome\Application\chrome.exe`, `%LocalAppData%\Google\Chrome\Application\chrome.exe`},
		}},
		{name: "Microsoft Edge", paths: map[string][]string{
			"darwin":  {"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge"},
			"linux":   {"microsoft-edge", "microsoft-edge-stable"},
			"windows": {`%ProgramFiles(x86)%\Microsoft\Edge\Application\msedge.exe`, `%ProgramFiles%\Microsoft\Edge\Application\msedge.exe`},
		}},
		{name: "Chromium", paths: map[string][]string{
			"darwin": {"/Applications/Chromium.app/Contents/MacOS/Chromium"},
			"linux":  {"chromium", "chromium-browser"},
		}},
		{name: "Brave", paths: map[string][]string{
			"darwin":  {"/Applications/Brave Browser.app/Contents/MacOS/Brave Browser"},
			"linux":   {"brave-browser", "brave"},
			"windows": {`%ProgramFiles%\BraveSoftware\Brave-Browser\Application\brave.exe`},
		}},
	}
}

// findProgram returns the program at a path, expanding ~ and environment
// variables, or found in PATH when the path is a bare name.
func findProgram(p string) (string, bool) {
	if len(p) > 1 && p[:2] == "~/" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", false
		}
		p = filepath.Join(home, p[2:])
	}
	p = os.ExpandEnv(expandWindowsVars(p))
	if !filepath.IsAbs(p) {
		found, err := exec.LookPath(p)
		return found, err == nil
	}
	info, err := os.Stat(p)
	return p, err == nil && !info.IsDir()
}

// expandWindowsVars turns %NAME% into ${NAME}, for os.ExpandEnv.
func expandWindowsVars(p string) string {
	out := make([]byte, 0, len(p))
	for i := 0; i < len(p); i++ {
		if p[i] == '%' {
			if j := indexByteFrom(p, '%', i+1); j > i+1 {
				out = append(out, "${"+p[i+1:j]+"}"...)
				i = j
				continue
			}
		}
		out = append(out, p[i])
	}
	return string(out)
}

func indexByteFrom(s string, b byte, from int) int {
	for i := from; i < len(s); i++ {
		if s[i] == b {
			return i
		}
	}
	return -1
}

// start runs a program without waiting for it. A browser that runs already
// takes the page and its program ends at once; otherwise the browser runs
// on after of-lang. The goroutine only collects its exit, so no finished
// process is left behind.
func start(program string, args ...string) error {
	cmd := exec.Command(program, args...)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start %s: %w", program, err)
	}
	go func() {
		_ = cmd.Wait()
	}()
	return nil
}

func openWindow(url string) (string, error) {
	for _, b := range listAppBrowsers() {
		for _, p := range b.paths[runtime.GOOS] {
			program, ok := findProgram(p)
			if !ok {
				continue
			}
			if err := start(program, "--app="+url); err != nil {
				return "", err
			}
			return "a " + b.name + " app window", nil
		}
	}
	// No browser takes --app: the default browser opens the page in a tab.
	var err error
	switch runtime.GOOS {
	case "darwin":
		err = start("open", url)
	case "windows":
		err = start("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		err = start("xdg-open", url)
	}
	if err != nil {
		return "", err
	}
	return "the default browser", nil
}
