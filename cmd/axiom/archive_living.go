package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/livingdoc"
)

// `axiom archive list` y `axiom archive show`: lectura de la spec viva en consola. Las dos
// órdenes leen el mismo catálogo que el panel y, como él, muestran los documentos tipados
// de cada capacidad (H-140, RF-LDO-07 y RF-LDO-08).

func runArchiveList(args []string) {
	if code := archiveListCommand(args, os.Stdout); code != 0 {
		os.Exit(code)
	}
}

func runArchiveShow(args []string) {
	if code := archiveShowCommand(args, os.Stdout); code != 0 {
		os.Exit(code)
	}
}

// parseArchiveReadFlags analiza las opciones con la semántica de flag.ExitOnError sin
// terminar el proceso: -h devuelve 0 y una opción desconocida, 2. Las opciones pueden ir
// antes o después de los posicionales (H-188, como H-175 en `project add`), que devuelve en
// orden; más de maxArgs es un uso incorrecto y también devuelve 2.
func parseArchiveReadFlags(fs *flag.FlagSet, args []string, out io.Writer, maxArgs int) ([]string, int, bool) {
	fs.SetOutput(out)
	positionals, err := parseFlagsAroundPositionals(fs, args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil, 0, false
		}
		return nil, 2, false
	}
	if len(positionals) > maxArgs {
		fmt.Fprintf(out, "[ERROR] %s: argumento inesperado %q; ejecuta `axiom %s --help`.\n", fs.Name(), positionals[maxArgs], fs.Name())
		return nil, 2, false
	}
	return positionals, 0, true
}

// archiveListCommand es el cuerpo de `axiom archive list` con la salida inyectada. La
// columna DOCUMENTOS aparece solo cuando alguna capacidad lista documentos tipados: sin
// ellos la tabla es la de siempre.
func archiveListCommand(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("archive list", flag.ContinueOnError)
	pathFlag := fs.String("path", ".", "Ruta a la carpeta raíz del workspace")
	if _, code, ok := parseArchiveReadFlags(fs, args, out, 0); !ok {
		return code
	}

	baseDir, err := filepath.Abs(*pathFlag)
	if err != nil {
		fmt.Fprintf(out, "Error resolviendo ruta: %v\n", err)
		return 1
	}

	svc := livingdoc.NewService(baseDir, nil, nil)
	catalog, err := svc.GetCatalog(context.Background())
	if err != nil {
		fmt.Fprintf(out, "[ERROR] Fallo al obtener catálogo de especificaciones vivas: %v\n", err)
		return 1
	}

	// Avisos no bloqueantes de la lectura, entre ellos el de la ubicación antigua
	// divergente (Q14, RF-PLH-10).
	for _, warning := range catalog.Warnings {
		fmt.Fprintf(out, "[AVISO] %s\n", warning)
	}

	if len(catalog.Specs) == 0 {
		fmt.Fprintln(out, "\nNo se encontraron especificaciones vivas en openspec/specs/.")
		fmt.Fprintln(out, "Ejecuta 'axiom archive coldstart' para generarlas.")
		return 0
	}

	withDocuments := false
	for _, d := range catalog.Specs {
		if len(d.Documents) > 0 {
			withDocuments = true
			break
		}
	}

	fmt.Fprintf(out, "\nCatálogo Maestro de Especificaciones Vivas (%d dominios, %d requisitos totales):\n", len(catalog.Specs), catalog.TotalRequirements)
	if !withDocuments {
		fmt.Fprintf(out, "%-25s %-12s %-12s %s\n", "DOMINIO", "REQUISITOS", "ESCENARIOS", "TÍTULO")
		fmt.Fprintln(out, strings.Repeat("-", 75))
		for _, d := range catalog.Specs {
			fmt.Fprintf(out, "%-25s %-12d %-12d %s\n", d.Domain, len(d.Requirements), d.TotalScenarios, d.Title)
		}
		fmt.Fprintln(out)
		return 0
	}
	fmt.Fprintf(out, "%-25s %-12s %-12s %-30s %s\n", "DOMINIO", "REQUISITOS", "ESCENARIOS", "DOCUMENTOS", "TÍTULO")
	fmt.Fprintln(out, strings.Repeat("-", 106))
	for _, d := range catalog.Specs {
		fmt.Fprintf(out, "%-25s %-12d %-12d %-30s %s\n", d.Domain, len(d.Requirements), d.TotalScenarios, documentTypesLabel(d.Documents), d.Title)
	}
	fmt.Fprintln(out)
	return 0
}

// documentTypesLabel enumera los tipos de los documentos de una capacidad, o un guion.
func documentTypesLabel(docs []livingdoc.SpecDocument) string {
	if len(docs) == 0 {
		return "-"
	}
	types := make([]string, 0, len(docs))
	for _, d := range docs {
		types = append(types, d.Type)
	}
	return strings.Join(types, ", ")
}

// archiveShowCommand es el cuerpo de `axiom archive show` con la salida inyectada: los
// avisos del detalle, la cabecera, el contenido de spec.md y, tras él, cada documento
// tipado con su título, su ruta, sus entradas y su Markdown.
func archiveShowCommand(args []string, out io.Writer) int {
	fs := flag.NewFlagSet("archive show", flag.ContinueOnError)
	domainFlag := fs.String("domain", "", "Dominio de la especificación viva (ej. living-documentation, multi-role-governance)")
	pathFlag := fs.String("path", ".", "Ruta a la carpeta raíz del workspace")
	positionals, code, ok := parseArchiveReadFlags(fs, args, out, 1)
	if !ok {
		return code
	}

	domain := *domainFlag
	if domain == "" && len(positionals) > 0 {
		domain = positionals[0]
	}

	if domain == "" {
		fmt.Fprintln(out, "[ERROR] Debes especificar un dominio con --domain <nombre> o como argumento posicional.")
		return 1
	}

	baseDir, err := filepath.Abs(*pathFlag)
	if err != nil {
		fmt.Fprintf(out, "Error resolviendo ruta: %v\n", err)
		return 1
	}

	svc := livingdoc.NewService(baseDir, nil, nil)
	entry, content, err := svc.GetSpecDetail(domain)
	if err != nil {
		fmt.Fprintf(out, "[ERROR] %v\n", err)
		return 1
	}

	for _, warning := range entry.Warnings {
		fmt.Fprintf(out, "[AVISO] %s\n", warning)
	}
	fmt.Fprintf(out, "\n=== ESPECIFICACIÓN VIVA: %s ===\n", entry.Title)
	fmt.Fprintf(out, "Dominio: %s | Requisitos Activos: %d | Escenarios: %d | Modificado: %s\n", entry.Domain, len(entry.Requirements), entry.TotalScenarios, entry.LastModified.Format("2006-01-02 15:04:05"))
	if len(entry.Documents) > 0 {
		fmt.Fprintf(out, "Documentos tipados: %s\n", documentTypesLabel(entry.Documents))
	}
	fmt.Fprintln(out)
	if content != "" {
		fmt.Fprintln(out, content)
	}
	for _, doc := range entry.Documents {
		fmt.Fprintf(out, "\n=== %s · %s · %s ===\n\n", doc.Title, doc.Path, entriesLabel(len(doc.Entries)))
		fmt.Fprintln(out, strings.TrimRight(doc.Content, "\r\n"))
	}
	return 0
}

// entriesLabel es «1 entrada» o «N entradas».
func entriesLabel(n int) string {
	if n == 1 {
		return "1 entrada"
	}
	return fmt.Sprintf("%d entradas", n)
}
