package update

import (
	"strings"
	"testing"
)

// install.sh con AXIOM_VERSION instala esa release en lugar de la última, sin
// consultar la API de GitHub y con la misma verificación (firma, comentario de
// confianza y checksum). Corre con el curl y el minisign falsos de
// install_script_signature_test.go: nada se descarga ni se instala de verdad.
func TestInstallScriptInstallsTheRequestedVersion(t *testing.T) {
	t.Run("versión anterior a la última", func(t *testing.T) {
		r := newFakeRelease(t)
		r.write("tag", "v9.9.9", 0o644) // la última release que anunciaría la API
		out, code := r.run("REQUESTED_VERSION=v1.2.3\ninstall_binary", true)
		r.assertInstalled(out, code)
		log := r.read("curl.log")
		if strings.Contains(log, "api.github.com") {
			t.Errorf("consultó la API de GitHub con una versión pedida:\n%s", log)
		}
		if !strings.Contains(log, "/releases/download/"+fakeReleaseTag+"/"+fakeReleaseArchive) {
			t.Errorf("no descargó el archivo de la versión pedida:\n%s", log)
		}
		if !strings.Contains(out, "Signature of checksums.txt verified with minisign") {
			t.Errorf("falta la confirmación de la firma\n%s", out)
		}
	})
	t.Run("misma verificación de la firma", func(t *testing.T) {
		r := newFakeRelease(t)
		r.write("comment", "repo=IGutierrezZ/axiom;tag=v9.9.9", 0o644)
		out, code := r.run("REQUESTED_VERSION=v1.2.3\ninstall_binary", true)
		r.assertRefused(out, code, "belongs to another release")
	})
	t.Run("versión sin release", func(t *testing.T) {
		r := newFakeRelease(t)
		out, code := r.run("REQUESTED_VERSION=v1.2.4\ninstall_binary", true)
		r.assertRefused(out, code, "Failed to download")
	})
	for name, value := range map[string]string{
		"sin la v":            "1.2.3",
		"prerrelease":         "v1.2.3-rc.1",
		"dos cifras":          "v1.2",
		"cero a la izquierda": "v1.02.3",
	} {
		t.Run("rechaza "+name, func(t *testing.T) {
			r := newFakeRelease(t)
			out, code := r.run("AXIOM_VERSION="+value+" main --method binary", true)
			r.assertRefused(out, code, "AXIOM_VERSION='"+value+"' no es una etiqueta estable exacta")
			if log := r.read("curl.log"); log != "" {
				t.Errorf("descargó antes de rechazar la versión:\n%s", log)
			}
		})
	}
	for name, args := range map[string]string{
		"--method go": "--method go",
	} {
		t.Run("rechaza con "+name, func(t *testing.T) {
			r := newFakeRelease(t)
			out, code := r.run("AXIOM_VERSION=v1.2.3 main "+args, true)
			r.assertRefused(out, code, "AXIOM_VERSION solo se aplica al binario publicado")
			if log := r.read("curl.log"); log != "" {
				t.Errorf("descargó antes de rechazar la combinación:\n%s", log)
			}
		})
	}
	t.Run("AXIOM_CHANNEL=beta se ignora con un aviso", func(t *testing.T) {
		r := newFakeRelease(t)
		out, code := r.run("detect_platform() { :; }\nAXIOM_CHANNEL=beta AXIOM_VERSION=v1.2.3 main --dir \"$2\"", true)
		r.assertInstalled(out, code)
		if !strings.Contains(out, "AXIOM_CHANNEL=beta ya no tiene efecto") || strings.Contains(out, "go install") {
			t.Errorf("debe avisar e instalar el binario publicado\n%s", out)
		}
	})
	t.Run("--channel es una opción desconocida", func(t *testing.T) {
		r := newFakeRelease(t)
		out, code := r.run("main --channel beta", true)
		r.assertRefused(out, code, "Unknown option: --channel")
	})
}
