package vscode

import (
	"path/filepath"
	"testing"
)

// TestUserDirPerGOOS fija la carpeta User de cada sistema: el entorno (%APPDATA%,
// XDG_CONFIG_HOME) solo cuenta para el home real; cualquier otro home la contiene.
// backup.WithConfigRoots la usa como candidata a raíz de restauración.
func TestUserDirPerGOOS(t *testing.T) {
	base := t.TempDir()
	realHome := filepath.Join(base, "real")
	otherHome := filepath.Join(base, "other")
	appData := filepath.Join(base, "redirected", "Roaming")
	xdg := filepath.Join(base, "xdg")
	t.Setenv("HOME", realHome)
	t.Setenv("USERPROFILE", realHome)
	t.Setenv("APPDATA", appData)
	t.Setenv("XDG_CONFIG_HOME", xdg)

	for _, tc := range []struct {
		goos string
		home string
		want string
	}{
		{"windows", realHome, filepath.Join(appData, "Code", "User")},
		{"windows", otherHome, filepath.Join(otherHome, "AppData", "Roaming", "Code", "User")},
		{"linux", realHome, filepath.Join(xdg, "Code", "User")},
		{"linux", otherHome, filepath.Join(otherHome, ".config", "Code", "User")},
		{"darwin", realHome, filepath.Join(realHome, "Library", "Application Support", "Code", "User")},
	} {
		if got := UserDir(tc.home, tc.goos); got != tc.want {
			t.Errorf("UserDir(%q, %q) = %q, want %q", tc.home, tc.goos, got, tc.want)
		}
	}

	t.Setenv("APPDATA", filepath.Join("relative", "Roaming"))
	if got, want := UserDir(realHome, "windows"), filepath.Join(realHome, "AppData", "Roaming", "Code", "User"); got != want {
		t.Errorf("UserDir con APPDATA relativa = %q, want %q", got, want)
	}
}
