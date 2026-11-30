package communitytool

import (
	"crypto/sha512"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/components/toolpins"
)

// codeGraphMaxPackageBytes acota el tamaño del paquete que se descarga con pnpm. El
// paquete real es un envoltorio de unos pocos kilobytes: el binario nativo va en
// paquetes opcionales por plataforma.
const codeGraphMaxPackageBytes = 64 << 20

var (
	// codeGraphPin es la versión de CodeGraph y la integridad que fija Axiom. Variable
	// de paquete solo para sustituirla en las pruebas.
	codeGraphPin = toolpins.CodeGraph

	// codeGraphFetchPackage deja en destDir el paquete fijado y devuelve su ruta. Variable
	// de paquete para que las pruebas no usen la red ni npm.
	codeGraphFetchPackage = defaultCodeGraphFetchPackage

	codeGraphRegistryBaseURL = "https://registry.npmjs.org"
	codeGraphHTTPClient      = &http.Client{Timeout: 2 * time.Minute}
)

// codeGraphTarballName es el nombre que da `npm pack` al paquete fijado: el ámbito
// pierde la arroba y la barra se convierte en guion.
func codeGraphTarballName(pin toolpins.CodeGraphPin) string {
	name := strings.ReplaceAll(strings.TrimPrefix(pin.Package, "@"), "/", "-")
	return name + "-" + pin.Version + ".tgz"
}

// defaultCodeGraphFetchPackage obtiene el paquete exacto fijado, sin instalarlo. Con
// npm usa `npm pack`, que respeta el registro y el proxy configurados. pnpm no puede
// empaquetar un paquete remoto, así que se descarga el tarball del registro público.
func defaultCodeGraphFetchPackage(packageManager string, runner Runner, destDir string) (string, error) {
	pin := codeGraphPin
	path := filepath.Join(destDir, codeGraphTarballName(pin))
	if packageManager == "npm" {
		if err := runner.Run("npm", "pack", pin.Spec(), "--pack-destination", destDir); err != nil {
			return "", fmt.Errorf("npm pack %s: %w", pin.Spec(), err)
		}
		return path, nil
	}

	url := fmt.Sprintf("%s/%s/-/%s-%s.tgz", strings.TrimRight(codeGraphRegistryBaseURL, "/"), pin.Package, pin.Package[strings.LastIndex(pin.Package, "/")+1:], pin.Version)
	resp, err := codeGraphHTTPClient.Get(url)
	if err != nil {
		return "", fmt.Errorf("descargar %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("descargar %s: HTTP %d", url, resp.StatusCode)
	}
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer out.Close()
	if _, err := io.Copy(out, io.LimitReader(resp.Body, codeGraphMaxPackageBytes+1)); err != nil {
		return "", fmt.Errorf("escribir %s: %w", path, err)
	}
	if info, err := out.Stat(); err == nil && info.Size() > codeGraphMaxPackageBytes {
		return "", fmt.Errorf("el paquete de CodeGraph supera %d bytes", codeGraphMaxPackageBytes)
	}
	return path, nil
}

// verifyCodeGraphPackage comprueba que el fichero tenga la integridad fijada por Axiom
// (SRI sha512). Falla cerrada: una integridad que no sea sha512 o una diferencia de un
// solo byte impiden la instalación.
func verifyCodeGraphPackage(path, integrity string) error {
	const prefix = "sha512-"
	if !strings.HasPrefix(integrity, prefix) {
		return fmt.Errorf("la integridad fijada de CodeGraph no está en formato %s<base64>", prefix)
	}
	want, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(integrity, prefix))
	if err != nil || len(want) != sha512.Size {
		return fmt.Errorf("la integridad fijada de CodeGraph no es un sha512 válido")
	}
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("abrir el paquete de CodeGraph: %w", err)
	}
	defer file.Close()
	hash := sha512.New()
	if _, err := io.Copy(hash, file); err != nil {
		return fmt.Errorf("leer el paquete de CodeGraph: %w", err)
	}
	if subtle.ConstantTimeCompare(hash.Sum(nil), want) != 1 {
		return fmt.Errorf("la integridad del paquete de CodeGraph no coincide con la fijada por Axiom (%s): no se instala", integrity)
	}
	return nil
}

// codeGraphInstallCommand es la orden de instalación global del paquete local ya
// verificado. --ignore-scripts es seguro porque ni el paquete fijado ni sus paquetes
// opcionales por plataforma declaran scripts de ciclo de vida (se comprueba al subir la
// versión; véase internal/components/toolpins).
func codeGraphInstallCommand(packageManager, packagePath string) []string {
	if packageManager == "pnpm" {
		return []string{"pnpm", "add", "-g", "--ignore-scripts", packagePath}
	}
	return []string{"npm", "install", "-g", "--ignore-scripts", packagePath}
}

// fetchVerifiedCodeGraphPackage obtiene el paquete fijado en destDir y lo verifica. No
// devuelve ruta alguna si algo falla.
func fetchVerifiedCodeGraphPackage(packageManager string, runner Runner, destDir string) (string, error) {
	path, err := codeGraphFetchPackage(packageManager, runner, destDir)
	if err != nil {
		return "", err
	}
	if err := verifyCodeGraphPackage(path, codeGraphPin.Integrity); err != nil {
		return "", err
	}
	return path, nil
}
