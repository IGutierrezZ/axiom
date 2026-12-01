//go:build !windows

package dashboard

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

// checkSecretPerms rechaza un directorio o un fichero del secreto que no sea del usuario actual o
// que otros puedan alterar o leer: el directorio no puede ser escribible por grupo u otros y el
// fichero no puede tener ningún permiso de grupo ni de otros. Lo que no existe aún se admite.
func checkSecretPerms(file string) error {
	dir := filepath.Dir(file)
	if info, err := os.Lstat(dir); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%s no es un directorio", dir)
		}
		if err := ownedByMe(dir, info); err != nil {
			return err
		}
		if info.Mode().Perm()&0o022 != 0 {
			return fmt.Errorf("el directorio %s admite escritura de grupo u otros (%o): ejecuta `chmod 700 %s`", dir, info.Mode().Perm(), dir)
		}
	}
	if info, err := os.Lstat(file); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s no es un fichero regular", file)
		}
		if err := ownedByMe(file, info); err != nil {
			return err
		}
		if info.Mode().Perm()&0o077 != 0 {
			return fmt.Errorf("el secreto %s tiene permisos de grupo u otros (%o): ejecuta `chmod 600 %s`", file, info.Mode().Perm(), file)
		}
	}
	return nil
}

func ownedByMe(path string, info os.FileInfo) error {
	st, ok := info.Sys().(*syscall.Stat_t)
	if ok && int(st.Uid) != os.Getuid() {
		return fmt.Errorf("%s no pertenece al usuario actual", path)
	}
	return nil
}
