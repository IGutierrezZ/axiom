package integrations

import "github.com/IGutierrezZ/axiom/v3/internal/integrations/identitystore"

// IntegrationConnectOutcome es el resultado de una conexión correcta.
type IntegrationConnectOutcome struct {
	Identity   TrackerIdentity
	ResolvedAt string
	// Replaced es la identidad previa de la organización cuando la conexión la sustituye.
	Replaced *identitystore.Entry
}
