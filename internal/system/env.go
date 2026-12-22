package system

import (
	"fmt"
	"os"
	"strings"
)

// Well-known environment variable names with Axiom canonical keys.
const (
	EnvChannelAxiom                     = "AXIOM_CHANNEL"
	EnvOpenCodeBackgroundSubagentsAxiom = "AXIOM_OPENCODE_BACKGROUND_SUBAGENTS"
	EnvStateDirAxiom                    = "AXIOM_STATE_DIR"
)

// RetiredChannelNotice devuelve el aviso para quien conserva AXIOM_CHANNEL: el canal
// beta se retiró y la variable ya no elige qué se instala. Devuelve "" cuando no está
// definida, está vacía o pide el único canal que queda (stable).
func RetiredChannelNotice() string {
	value := strings.TrimSpace(os.Getenv(EnvChannelAxiom))
	if value == "" || strings.EqualFold(value, "stable") {
		return ""
	}
	return fmt.Sprintf("%s=%s ya no tiene efecto: el canal beta se ha retirado y Axiom solo usa versiones publicadas. Elimina la variable para no ver este aviso.", EnvChannelAxiom, value)
}

// LookupEnv returns the value of the first present environment variable from the provided keys.
// It checks strictly the requested keys without falling back to legacy counterparts.
func LookupEnv(keys ...string) (string, bool) {
	for _, key := range keys {
		if key != "" {
			if val, ok := os.LookupEnv(key); ok {
				return val, true
			}
		}
	}
	return "", false
}

// Getenv returns the first non-empty value of the environment variables from the provided keys.
// It checks strictly the requested keys without falling back to legacy counterparts.
// If none is set, it returns the empty string.
func Getenv(keys ...string) string {
	for _, key := range keys {
		if key != "" {
			if val := os.Getenv(key); val != "" {
				return val
			}
		}
	}
	return ""
}
