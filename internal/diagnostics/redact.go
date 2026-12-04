package diagnostics

import (
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// redacted sustituye en el paquete cada valor secreto.
const redacted = "[redactado]"

// secretPatterns reconocen secretos en texto libre (ui.log, detalles del doctor y
// el axiom.yaml ya redactado por claves). El grupo 1, si existe, se conserva.
var secretPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(\bbearer\s+)[A-Za-z0-9._~+/=-]+`),
	regexp.MustCompile(`(?i)([a-z0-9_-]*(?:token|secret|password|passwd|apikey|api_key|api-key)["']?\s*[:=]\s*["']?)[^\s"'&,;]+`),
	regexp.MustCompile(`(?i)(\bpat["']?\s*[:=]\s*["']?)[^\s"'&,;]+`),
	regexp.MustCompile(`(?i)([?&](?:code|token|key|secret)=)[^&\s"']+`),
	regexp.MustCompile(`()\b(?:ghp|gho|ghu|ghs|ghr)_[A-Za-z0-9]{20,}`),
	regexp.MustCompile(`()\bgithub_pat_[A-Za-z0-9_]{20,}`),
}

// sensitiveKeyWords son las palabras que hacen secreta una clave de axiom.yaml.
var sensitiveKeyWords = map[string]bool{
	"secret": true, "secrets": true, "token": true, "tokens": true, "password": true,
	"passwd": true, "pat": true, "apikey": true, "credential": true, "credentials": true,
}

// redactor anonimiza el texto del paquete: el HOME pasa a `~` y los secretos a
// [redactado].
type redactor struct {
	home []*regexp.Regexp
}

// newRedactor prepara la sustitución del HOME en sus formas habituales: tal cual,
// con barras normales y con las barras invertidas dobles de un JSON. Un HOME vacío o
// que es la raíz del sistema no se sustituye.
func newRedactor(home string) redactor {
	var r redactor
	home = filepath.Clean(home)
	if home == "" || home == "." || filepath.Dir(home) == home {
		return r
	}
	seen := map[string]bool{}
	for _, form := range []string{strings.ReplaceAll(home, `\`, `\\`), home, filepath.ToSlash(home)} {
		if seen[form] {
			continue
		}
		seen[form] = true
		// El límite de palabra evita sustituir el prefijo de otra carpeta
		// (C:\Users\ana no debe convertir C:\Users\anabel en ~bel).
		pattern := `(?i)` + regexp.QuoteMeta(form)
		if last := form[len(form)-1]; last == '_' || last >= '0' && last <= '9' || last|0x20 >= 'a' && last|0x20 <= 'z' {
			pattern += `\b`
		}
		r.home = append(r.home, regexp.MustCompile(pattern))
	}
	return r
}

// text anonimiza un texto libre.
func (r redactor) text(s string) string {
	for _, re := range r.home {
		s = re.ReplaceAllLiteralString(s, "~")
	}
	for _, re := range secretPatterns {
		s = re.ReplaceAllString(s, "${1}"+redacted)
	}
	return s
}

// report anonimiza una copia del informe.
func (r redactor) report(in Report) Report {
	out := in
	out.Project = r.text(in.Project)
	out.Checks = make([]Check, len(in.Checks))
	for i, c := range in.Checks {
		c.Details = r.text(c.Details)
		c.Recommendation = r.text(c.Recommendation)
		out.Checks[i] = c
	}
	return out
}

// config anonimiza un axiom.yaml: los valores de las claves secretas pasan a
// [redactado] y el resto del texto pasa por text. Devuelve false si el YAML no se
// puede analizar: entonces no debe incluirse, porque la redacción por claves no lo ve.
func (r redactor) config(data []byte) ([]byte, bool) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, false
	}
	redactSensitiveValues(&doc)
	out, err := yaml.Marshal(&doc)
	if err != nil {
		return nil, false
	}
	return []byte(r.text(string(out))), true
}

// redactSensitiveValues recorre el YAML y sustituye el valor de cada clave secreta,
// sea un escalar, una lista o un mapa.
func redactSensitiveValues(n *yaml.Node) {
	if n.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(n.Content); i += 2 {
			if sensitiveKey(n.Content[i].Value) {
				*n.Content[i+1] = yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: redacted}
				continue
			}
			redactSensitiveValues(n.Content[i+1])
		}
		return
	}
	for _, child := range n.Content {
		redactSensitiveValues(child)
	}
}

// sensitiveKey dice si una clave nombra un secreto: una de sus palabras (separadas
// por `_`, `-`, `.` o espacios) es un secreto, o contiene token, secret, password o
// api_key (así entran también `accessToken` o `clientSecret`).
func sensitiveKey(key string) bool {
	key = strings.ToLower(key)
	for _, word := range strings.FieldsFunc(key, func(r rune) bool { return r == '_' || r == '-' || r == '.' || r == ' ' }) {
		if sensitiveKeyWords[word] {
			return true
		}
	}
	for _, part := range []string{"token", "secret", "password", "api_key", "api-key", "apikey"} {
		if strings.Contains(key, part) {
			return true
		}
	}
	return false
}
