package azuredevops

import "testing"

// H-66: la descripción guardada se compara por contenido, no por bytes.
func TestSameHTMLContent(t *testing.T) {
	for _, tc := range []struct {
		name string
		a, b string
		same bool
	}{
		{"idénticos", "<h2>a</h2>", "<h2>a</h2>", true},
		{"saltos entre etiquetas", "<h2>a</h2>\n<p>b</p>\n", "<h2>a</h2><p>b</p>", true},
		{"entidades", "<p>it&#39;s &#34;x&#34; &amp; &lt;y&gt;</p>", `<p>it's "x" &amp; &lt;y&gt;</p>`, true},
		{"espacio duro", "<p>a&#160;b</p>", "<p>a&nbsp;b</p>", true},
		{"mayúsculas, atributos y br", `<P>a<br/>b</P>`, `<p class="x">a<br>b</p>`, true},
		{"envoltorio div", "<p>a</p><p>b</p>", "<div><p>a</p><div><p>b</p></div></div>", true},
		{"comentarios", "<p>a</p><!-- nota -->", "<p>a</p>", true},
		{"texto distinto", "<p>a</p>", "<p>b</p>", false},
		{"etiqueta distinta", "<h2>a</h2>", "<h3>a</h3>", false},
		{"texto escapado frente a etiqueta", "<p>&lt;b&gt;x</p>", "<p><b>x</p>", false},
		{"bloque añadido", "<p>a</p>", "<p>a</p><p>b</p>", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := sameHTMLContent(tc.a, tc.b); got != tc.same {
				t.Fatalf("sameHTMLContent(%q, %q) = %v, se esperaba %v", tc.a, tc.b, got, tc.same)
			}
		})
	}
}
