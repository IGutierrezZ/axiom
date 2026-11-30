//go:build windows

package dashboard

// checkSecretPerms no comprueba nada en Windows: el fichero hereda la ACL del perfil del usuario.
func checkSecretPerms(string) error { return nil }
