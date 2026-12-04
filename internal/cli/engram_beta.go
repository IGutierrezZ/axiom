package cli

import (
	"fmt"
	"path/filepath"
	"runtime"
	"strings"
)

// Instalación de engram en el canal beta: se compila desde la rama main con `go install` y se
// antepone al PATH el directorio donde lo deja go.

func goInstallBinDirFromGoEnv() (string, error) {
	values, err := goEnv("GOBIN", "GOPATH")
	if err != nil {
		return "", err
	}
	if gobin := strings.TrimSpace(values["GOBIN"]); gobin != "" {
		return gobin, nil
	}
	if gopath := strings.TrimSpace(values["GOPATH"]); gopath != "" {
		return filepath.Join(gopath, "bin"), nil
	}
	return "", fmt.Errorf("go env returned empty GOBIN and GOPATH")
}

const engramBetaGoInstallPackage = "github.com/Gentleman-Programming/engram/cmd/engram@main"

func installBetaEngramFromMain() (string, error) {
	if err := runCommand("go", "install", engramBetaGoInstallPackage); err != nil {
		return "", err
	}

	binDir, err := goInstallBinDirFromGoEnv()
	if err != nil {
		return "", fmt.Errorf("resolve go install bin dir: %w", err)
	}

	binaryName := "engram"
	if runtime.GOOS == "windows" {
		binaryName += ".exe"
	}
	binaryPath := filepath.Join(binDir, binaryName)
	if err := prependToPath(binDir); err != nil {
		return "", err
	}
	return binaryPath, nil
}
