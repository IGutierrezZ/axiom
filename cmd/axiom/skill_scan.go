package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/IGutierrezZ/axiom/v4/internal/autoskill"
)

// skillScanHelpLine es la línea de `skill scan` en la ayuda global: con autoskills apagado al
// compilar dice que la orden no está disponible.
func skillScanHelpLine() string {
	if !autoskill.RegistryEnabled() {
		return "  skill scan           No disponible: esta versión de Axiom se compiló con autoskills desactivado"
	}
	return "  skill scan           Detecta el stack de todos los repositorios y propone skills del catálogo de autoskills en el buzón"
}

// emptyInboxHint es el aviso de `skill list --inbox` con el buzón vacío; solo recomienda
// escanear cuando este binario puede hacerlo.
func emptyInboxHint() string {
	if !autoskill.RegistryEnabled() {
		return "El buzón está vacío. Esta versión de Axiom se compiló con autoskills desactivado y no propone skills nuevas."
	}
	return "El buzón está vacío. Ejecuta 'axiom skill scan' para detectar directrices."
}

// runSkillScan detecta el stack del proyecto y propone skills del registro de autoskills.
// Devuelve el código de salida del proceso.
func runSkillScan(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("skill scan", flag.ExitOnError)
	pathFlag := fs.String("path", ".", "Ruta a la carpeta maestra del espacio de trabajo")
	roleFlag := fs.String("role", "", "Filtrar escaneo por un rol específico")
	offlineFlag := fs.Bool("offline", false, "Operar sin consultar la red, leyendo el registro solo de la caché local")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintf(stdout, "Error al analizar banderas: %v\n", err)
		return 1
	}

	if !autoskill.RegistryEnabled() {
		fmt.Fprintf(stderr, "Error: %v\n", autoskill.ErrRegistryDisabled)
		return 1
	}

	baseDir, err := filepath.Abs(*pathFlag)
	if err != nil {
		fmt.Fprintf(stdout, "Error obteniendo ruta absoluta: %v\n", err)
		return 1
	}

	manager := autoskill.NewManager(baseDir, nil, nil)
	fmt.Fprintln(stdout, "================================================================================")
	fmt.Fprintln(stdout, "       Axiom — Escaneo de Autoskills (stack → catálogo de skills)")
	fmt.Fprintln(stdout, "================================================================================")
	fmt.Fprintf(stdout, "  Espacio de Trabajo: %s\n", baseDir)
	if *roleFlag != "" {
		fmt.Fprintf(stdout, "  Rol objetivo:       %s\n", *roleFlag)
	}
	modeStr := "Online (Registro midudev/autoskills)"
	if *offlineFlag {
		modeStr = "Offline (Caché del registro)"
	}
	fmt.Fprintf(stdout, "  Modo:               %s\n", modeStr)
	fmt.Fprintln(stdout, "  Analizando dependencias y configuraciones de todos los repositorios del proyecto...")
	fmt.Fprintln(stdout, "--------------------------------------------------------------------------------")

	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	report, err := manager.Scan(ctx, *roleFlag, *offlineFlag)
	if err != nil {
		fmt.Fprintf(stdout, "\nError ejecutando escaneo: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "  Tecnologías Detectadas: %s\n", strings.Join(report.DetectedTechnologies, ", "))
	fmt.Fprintf(stdout, "  Nuevas Skills Propuestas: %d (%d de midudev auditado)\n",
		len(report.SkillsProposed), report.RegistrySkillsCount)
	fmt.Fprintf(stdout, "  Total en Buzón Transitorio: %d\n", report.TotalInInbox)

	if len(report.SkillsProposed) > 0 {
		fmt.Fprintln(stdout, "\nPropuestas añadidas al buzón (.axiom/skills/inbox/):")
		for _, p := range report.SkillsProposed {
			verifiedStr := "[SHA-256 VERIFICADO]"
			if !p.Metadata.Verified {
				verifiedStr = "[SIN VERIFICAR]"
			}
			fmt.Fprintf(stdout, "  • %-30s | Origen: %-8s | %s | %s\n",
				p.Metadata.Name, p.Metadata.Origin, verifiedStr, p.Metadata.Justification)
		}
		fmt.Fprintln(stdout, "\nPara revisar y aprobar una skill:")
		fmt.Fprintln(stdout, "  axiom skill approve <nombre>")
	} else {
		fmt.Fprintln(stdout, "\nNo se detectaron nuevas directrices para añadir al buzón.")
	}
	fmt.Fprintln(stdout, "================================================================================")
	return 0
}
