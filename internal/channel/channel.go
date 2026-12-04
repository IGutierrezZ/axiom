// Package channel resuelve el canal de instalación (estable o beta) de la bandera --channel o de
// AXIOM_CHANNEL. Es una hoja: la usan la instalación de la CLI y el actualizador.
package channel

import (
	"fmt"
	"strings"

	"github.com/IGutierrezZ/axiom/v3/internal/system"
)

// InstallChannel es el canal de instalación de los componentes.
type InstallChannel string

const (
	ChannelStable InstallChannel = "stable"
	ChannelBeta   InstallChannel = "beta"

	ChannelAxiomEnvVar = "AXIOM_CHANNEL"
)

// ResolveInstallChannel devuelve el canal de la bandera o, sin ella, de AXIOM_CHANNEL; estable si
// no hay ninguno. `nightly` equivale a beta.
func ResolveInstallChannel(flagValue string) (InstallChannel, error) {
	raw := strings.TrimSpace(flagValue)
	if raw == "" {
		raw = strings.TrimSpace(system.Getenv(ChannelAxiomEnvVar))
	}
	if raw == "" {
		return ChannelStable, nil
	}

	switch InstallChannel(strings.ToLower(raw)) {
	case ChannelStable:
		return ChannelStable, nil
	case ChannelBeta, "nightly":
		return ChannelBeta, nil
	default:
		// refusal:by-design operator-knowledge: only the operator knows which channel they meant; the message already states the complete next action (use stable, beta, or nightly), and no runnable command can pick it for them
		return "", fmt.Errorf("unsupported channel %q (use stable, beta, or nightly)", raw)
	}
}

// IsBeta indica si el canal es beta.
func (c InstallChannel) IsBeta() bool {
	return c == ChannelBeta
}
