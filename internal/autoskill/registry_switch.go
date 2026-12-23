package autoskill

import "errors"

// registryModeEnabled es el único valor de RegistryMode que permite usar el registro.
const registryModeEnabled = "enabled"

// RegistryMode decide, al compilar, si este binario puede usar el registro público de
// autoskills. La versión pública conserva el valor por defecto; una distribución que no
// admita skills de fuentes no revisadas lo apaga con el enlazador:
//
//	-ldflags "-X github.com/IGutierrezZ/axiom/v4/internal/autoskill.RegistryMode=disabled"
//
// Falla cerrado: cualquier valor distinto de "enabled", también una errata o el vacío, lo
// apaga. Ninguna opción, variable de entorno ni fichero lo cambia: solo lo asignan el
// enlazador y las pruebas (TestSoloElInterruptorNombraRegistryMode).
var RegistryMode = registryModeEnabled

// ErrRegistryDisabled es el rechazo de toda operación que usaría el registro en un binario
// compilado con autoskills apagado.
var ErrRegistryDisabled = errors.New("autoskills está desactivado en esta versión de Axiom: se compiló sin acceso al registro público de skills y ninguna opción lo activa. Las skills instaladas y las propuestas que ya estén en el buzón siguen disponibles: consúltalas con `axiom skill list` y `axiom skill list --inbox`")

// RegistryEnabled dice si este binario puede usar el registro de autoskills.
func RegistryEnabled() bool {
	return RegistryMode == registryModeEnabled
}
