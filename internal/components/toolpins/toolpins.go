// Package toolpins fija las versiones y las huellas de las herramientas de terceros
// que Axiom instala: Engram y CodeGraph.
//
// Cada versión de Axiom lleva fijada la versión exacta con la que se probó. Subir
// cualquiera de las dos exige cambiar este fichero y publicar una nueva versión de
// Axiom: qué versión se instala la decide la versión de Axiom; cuándo se actualiza lo
// sigue decidiendo la persona (botón de Ecosistema o `axiom upgrade`).
//
// Cómo subir una versión:
//
//  1. Engram: cambiar Engram.Version y las huellas SHA-256 de cada archivo de la
//     release (`gh release download v<versión> -R Gentleman-Programming/engram
//     -p checksums.txt`; la clave es "<so>/<arquitectura>").
//  2. CodeGraph: cambiar CodeGraph.Version y CodeGraph.Integrity
//     (`npm view @colbymchenry/codegraph@<versión> dist.integrity`). Antes, comprobar
//     con `npm view @colbymchenry/codegraph@<versión> scripts` si la versión nueva
//     declara scripts de ciclo de vida: la instalación usa --ignore-scripts y dejaría
//     de funcionar si los necesitase.
//  3. Ejecutar las pruebas de este paquete y de communitytool/engram, y publicar Axiom.
//
// Las huellas son la fuente de verdad: el instalador nunca confía en la huella que
// publique el propio origen de la descarga.
package toolpins

import "strings"

// EngramPin fija la versión de Engram y la huella SHA-256 de su archivo por plataforma.
type EngramPin struct {
	// Version es la versión sin la «v» inicial.
	Version string
	// SHA256 asocia "<so>/<arquitectura>" con la huella hexadecimal del archivo de la
	// release (engram_<versión>_<so>_<arquitectura>.tar.gz o .zip en Windows).
	SHA256 map[string]string
}

// Digest devuelve la huella fijada para la plataforma, o false si no hay entrada.
func (p EngramPin) Digest(goos, goarch string) (string, bool) {
	digest, ok := p.SHA256[goos+"/"+goarch]
	return digest, ok && strings.TrimSpace(digest) != ""
}

// CodeGraphPin fija la versión de CodeGraph y la integridad de su paquete npm.
type CodeGraphPin struct {
	// Package es el nombre del paquete npm, sin versión.
	Package string
	// Version es la versión sin la «v» inicial.
	Version string
	// Integrity es el dist.integrity del paquete en formato SRI (sha512-<base64>).
	Integrity string
}

// Spec devuelve el paquete con su versión exacta, como lo entiende npm.
func (p CodeGraphPin) Spec() string { return p.Package + "@" + p.Version }

// Engram es la versión de Engram con la que se probó esta versión de Axiom.
// Huellas tomadas del checksums.txt de la release v3.7.2.
var Engram = EngramPin{
	Version: "3.7.2",
	SHA256: map[string]string{
		"darwin/amd64":  "d35623443a5d85e8f78338cda5d0bb73b2f7ec6217a57e4abb71904a3e0d6287",
		"darwin/arm64":  "f96e08db8f47ca49ebc034eba30e468db81eb56df98f9bf21a73366b510695e4",
		"linux/amd64":   "8db9d5db1c1574b8b830aac4ffbe86c024014aed6b9a3f0406ac3361a152cdf0",
		"linux/arm64":   "cdbbcb68d3e842d3e52e27edccef55e6fe98ce3cdbc90cd79894323b029efb50",
		"windows/amd64": "515a716ce966202058d4b9f310626fde72583cfc64ccefbf0dcc81456260089c",
		"windows/arm64": "01e4f5dab2f941cf810d1373e7c6998c014499bee9c2d5783e34da94c70ac7f2",
	},
}

// CodeGraph es la versión de CodeGraph con la que se probó esta versión de Axiom.
// Integridad tomada de `npm view @colbymchenry/codegraph@1.6.7 dist.integrity`.
var CodeGraph = CodeGraphPin{
	Package:   "@colbymchenry/codegraph",
	Version:   "1.6.7",
	Integrity: "sha512-A3k8VPDF8T5bpVHuLVzpWvBgl3Hh4avvWlFYo6jY7CAEZ7Qcx1fFVvN/aFkPAEIRpFlkr7fs0v3R6yHRx0bNgw==",
}
