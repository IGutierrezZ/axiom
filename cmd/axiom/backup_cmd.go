package main

import (
	"fmt"
	"io"

	"github.com/IGutierrezZ/axiom/v3/internal/backup"
)

// runBackup ejecuta `axiom backup`: lista los respaldos registrados, del más reciente al más antiguo.
func runBackup(args []string, stdout io.Writer) {
	manifests := backup.ListManifests()
	if len(manifests) == 0 {
		fmt.Fprintln(stdout, "No hay respaldos registrados en ~/.axiom/backups/")
		return
	}
	fmt.Fprintf(stdout, "Respaldos registrados (%d):\n", len(manifests))
	for _, m := range manifests {
		desc := m.Description
		if desc == "" {
			desc = "Sin descripción"
		}
		pin := ""
		if m.Pinned {
			pin = " [PIN]"
		}
		fmt.Fprintf(stdout, " - %s (%s)%s: %s\n", m.ID, m.CreatedAt.Format("2006-01-02 15:04:05"), pin, desc)
	}
}
