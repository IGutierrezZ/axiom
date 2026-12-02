package hub

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/IGutierrezZ/axiom/v3/internal/fileprim"
)

// El bloqueo de fichero de workspaces.json no espera en el sistema operativo: se reintenta un
// número acotado de veces. Las mutaciones del hub son lecturas y escrituras de un JSON pequeño,
// así que la espera crece rápido hasta el techo y el jitter evita que dos procesos que empiezan
// a la vez sigan en fase. El tope total ronda los 20 s, por encima de cualquier mutación real.
const (
	hubLockAcquireAttempts = 200
	hubLockRetryDelay      = 2 * time.Millisecond
	hubLockMaxRetryDelay   = 100 * time.Millisecond
)

// withWriteLock ejecuta fn con el registro bloqueado para escribir: el mutex del proceso ordena
// las goroutines del mismo gestor y el bloqueo de fichero `workspaces.json.lock` ordena los
// procesos (la CLI y el panel). fn lee, modifica y escribe el registro dentro del bloqueo, de
// modo que ninguna mutación se pierde por coincidir con otra.
func (m *Manager) withWriteLock(fn func() error) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	lock, err := acquireHubLockWithRetry(m.configPath + ".lock")
	if err != nil {
		return fmt.Errorf("no se pudo bloquear %s para modificarlo: %w", m.configPath, err)
	}
	defer func() { _ = lock.Release() }()

	return fn()
}

// acquireHubLockWithRetry toma el bloqueo de fichero y, solo si otro proceso lo tiene, lo
// reintenta con espera creciente. Cualquier otro error se devuelve en el acto.
func acquireHubLockWithRetry(lockPath string) (*fileprim.Lock, error) {
	var lastErr error
	for attempt := 0; attempt < hubLockAcquireAttempts; attempt++ {
		lock, err := fileprim.AcquireLock(lockPath)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, fileprim.ErrLockContended) {
			return nil, err
		}
		lastErr = err
		time.Sleep(hubLockRetryBackoff(attempt))
	}
	return nil, fmt.Errorf("otro proceso de Axiom lo mantiene bloqueado tras %d intentos: %w", hubLockAcquireAttempts, lastErr)
}

// hubLockRetryBackoff es la espera antes del reintento attempt (desde cero): la base doblada en
// cada intento, con techo, y reducida en una fracción aleatoria de sí misma. Nunca baja de la
// base, de modo que un reintento siempre cede el procesador.
func hubLockRetryBackoff(attempt int) time.Duration {
	delay := hubLockRetryDelay
	for i := 0; i < attempt && delay < hubLockMaxRetryDelay; i++ {
		delay *= 2
	}
	if delay > hubLockMaxRetryDelay {
		delay = hubLockMaxRetryDelay
	}
	if delay <= hubLockRetryDelay {
		return hubLockRetryDelay
	}
	return delay - time.Duration(rand.Int63n(int64(delay-hubLockRetryDelay)))
}
