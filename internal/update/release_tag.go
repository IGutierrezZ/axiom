package update

import "regexp"

// StableReleaseTagPattern es la etiqueta estable exacta que firma el pipeline de
// release (vX.Y.Z, sin ceros a la izquierda ni sufijos), la misma que exigen
// install.sh e install.ps1. La comparten `axiom upgrade --to` y el panel.
var StableReleaseTagPattern = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)
