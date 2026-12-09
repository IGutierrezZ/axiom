package kickoff

import (
	"errors"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/IGutierrezZ/axiom/v4/internal/fileprim"
	"github.com/IGutierrezZ/axiom/v4/internal/state"
)

// GatesFileName is the append-only gate ledger's file name inside a change root.
const GatesFileName = "gates.yaml"

// GatesLockFileName es el cerrojo consultivo de gates.yaml en la carpeta del cambio: un fichero vacío
// que persiste tras liberarse (borrarlo rompería la exclusión entre procesos) y nunca se publica.
// `axiom branch done` no lo cuenta como árbol sucio (RF-BRA-18).
const GatesLockFileName = ".gates.lock"

// gateLockAcquireAttempts, gateLockRetryDelay and gateLockMaxRetryDelay bound
// how long AppendGate spins against a busy advisory lock before giving up.
// AcquireAuthorityFileLock is non-blocking (store_lock.go): a contended lock
// returns immediately, so the caller — not the primitive — owns retrying.
//
// The delay grows exponentially and carries jitter, rather than being a flat
// sleep. A flat delay makes every contender retry in lockstep, so the same
// goroutines keep colliding on the same tick and the budget drains without
// anyone making progress; that thundering herd is what exhausted a 200 × 2ms
// budget under twenty-way contention on a loaded CI machine. Backoff spreads
// the retries out, and jitter stops two contenders that started together from
// staying in phase.
const (
	gateLockAcquireAttempts = 200
	gateLockRetryDelay      = 2 * time.Millisecond
	gateLockMaxRetryDelay   = 100 * time.Millisecond
)

// Test seams over the fileprim primitives, mirroring the pattern
// seal.go (publishKickoff) and sddstatus/runtime_ledger.go already use.
var (
	acquireGateLedgerLock = fileprim.AcquireLock
	replaceGateLedgerFile = fileprim.ReplaceAtomic
	syncGateLedgerDir     = fileprim.SyncDirectory
	sleepBeforeLockRetry  = time.Sleep
	// randomInt63n is a seam so the jitter in gateLockRetryBackoff can be
	// pinned in tests; production uses the runtime's own source.
	randomInt63n = rand.Int63n
)

func gatesPath(changeRoot string) string {
	return filepath.Join(changeRoot, GatesFileName)
}

// LoadGates reads the append-only gate ledger for a change. An absent file
// is not an error: it means no gate decision has ever been recorded, so
// LoadGates returns an empty, but schema-tagged, ledger.
func LoadGates(changeRoot string) (GateLedger, error) {
	path := gatesPath(changeRoot)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return GateLedger{Schema: GateLedgerSchemaV1, Change: filepath.Base(changeRoot)}, nil
		}
		return GateLedger{}, fmt.Errorf("leer gates.yaml en %q: %w", path, err)
	}
	ledger, err := ParseGateLedger(data)
	if err != nil {
		return GateLedger{}, fmt.Errorf("gates.yaml invalido en %q: %w", path, err)
	}
	return ledger, nil
}

// AppendGate appends one decision to the change's gate ledger under an
// exclusive advisory lock, so concurrent recorders never lose a record. It
// never edits or removes an existing record (RF-GAT-06): rejection history
// is evidence, and this is the only writer of gates.yaml.
func AppendGate(changeRoot string, rec GateRecord) error {
	return AppendGateChecked(changeRoot, rec, nil)
}

// AppendGateChecked is AppendGate with one extra step: when check is not nil it
// runs against the ledger exactly as it stands UNDER the exclusive lock, right
// before the record is appended, and a non-nil error aborts the append with
// nothing written. The error is returned as check produced it, so the caller
// can tell its own refusal apart from an I/O failure.
//
// It exists for the decisions that depend on the ledger's current content, such
// as handing off a gate that must still be pending (RF-GAT-09): a check made
// before taking the lock would let two concurrent recorders both pass it, and
// the second approval, hidden behind the first one, would be invisible.
func AppendGateChecked(changeRoot string, rec GateRecord, check func(GateLedger) error) error {
	if err := rec.Validate(); err != nil {
		return err
	}

	// Best-effort (H-22): el cerrojo queda fuera de git; un fallo al escribir info/exclude no impide
	// registrar la decisión.
	_ = state.EnsureGatesLockIgnored(changeRoot, GatesLockFileName)
	lockPath := filepath.Join(changeRoot, GatesLockFileName)
	lock, err := acquireGateLedgerLockWithRetry(lockPath)
	if err != nil {
		return fmt.Errorf("adquirir cerrojo de gates.yaml en %q: %w", lockPath, err)
	}
	defer func() { _ = lock.Release() }()

	ledger, err := LoadGates(changeRoot)
	if err != nil {
		return err
	}
	if check != nil {
		if err := check(ledger); err != nil {
			return err
		}
	}
	if ledger.Schema == "" {
		ledger.Schema = GateLedgerSchemaV1
	}
	if ledger.Change == "" {
		ledger.Change = filepath.Base(changeRoot)
	}
	ledger.Records = append(ledger.Records, rec)

	payload, err := yaml.Marshal(ledger)
	if err != nil {
		return fmt.Errorf("serializar gates.yaml: %w", err)
	}

	temporary, err := os.CreateTemp(changeRoot, ".gates-*.yaml")
	if err != nil {
		return fmt.Errorf("crear publicacion temporal de gates.yaml: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	if _, err := temporary.Write(payload); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("escribir publicacion temporal de gates.yaml: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("cerrar publicacion temporal de gates.yaml: %w", err)
	}

	if err := replaceGateLedgerFile(temporaryPath, gatesPath(changeRoot)); err != nil {
		return fmt.Errorf("publicar gates.yaml: %w", err)
	}
	if err := syncGateLedgerDir(changeRoot); err != nil {
		return fmt.Errorf("sincronizar directorio de gates.yaml: %w", err)
	}
	return nil
}

// acquireGateLedgerLockWithRetry retries a busy (but not otherwise broken)
// advisory lock a bounded number of times. Any error other than contention
// is returned immediately: contention is the only condition this function
// treats as "try again shortly".
func acquireGateLedgerLockWithRetry(lockPath string) (*fileprim.Lock, error) {
	var lastErr error
	for attempt := 0; attempt < gateLockAcquireAttempts; attempt++ {
		lock, err := acquireGateLedgerLock(lockPath)
		if err == nil {
			return lock, nil
		}
		if !errors.Is(err, fileprim.ErrLockContended) {
			return nil, err
		}
		lastErr = err
		sleepBeforeLockRetry(gateLockRetryBackoff(attempt))
	}
	return nil, fmt.Errorf("cerrojo de gates.yaml ocupado tras %d intentos: %w", gateLockAcquireAttempts, lastErr)
}

// gateLockRetryBackoff returns how long to wait before retry number attempt
// (zero-based): the base delay doubled per attempt, capped, then reduced by a
// random fraction of itself. Jitter subtracts rather than adds so the cap is
// a real ceiling on the wait. The result is never below the base delay, so a
// retry always yields the processor instead of spinning hot.
func gateLockRetryBackoff(attempt int) time.Duration {
	delay := gateLockRetryDelay
	for i := 0; i < attempt && delay < gateLockMaxRetryDelay; i++ {
		delay *= 2
	}
	if delay > gateLockMaxRetryDelay {
		delay = gateLockMaxRetryDelay
	}
	if delay <= gateLockRetryDelay {
		return gateLockRetryDelay
	}
	jittered := delay - time.Duration(randomInt63n(int64(delay-gateLockRetryDelay)))
	if jittered < gateLockRetryDelay {
		return gateLockRetryDelay
	}
	return jittered
}
