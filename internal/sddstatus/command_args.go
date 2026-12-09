package sddstatus

import (
	"fmt"
	"strings"
)

// CommandArgs son los argumentos de `axiom sdd status` y `axiom sdd continue`.
type CommandArgs struct {
	ChangeName          string
	CWD                 string
	JSON                bool
	IncludeInstructions bool
	Contract            string
}

// ParseCommandArgs analiza los argumentos. El cambio se indica en posición o con
// --change, como en `gate record`, `publish`, `kickoff seal` y `branch ensure`
// (H-43, RF-CLI-15); dos selectores con valores distintos son un error.
func ParseCommandArgs(args []string) (CommandArgs, error) {
	parsed := CommandArgs{Contract: StatusContractV2}
	selectChange := func(change string) error {
		if parsed.ChangeName != "" && parsed.ChangeName != change {
			return fmt.Errorf("conflicting change selectors %q and %q: name the change once, as in `axiom sdd status --change <change>`", parsed.ChangeName, change)
		}
		parsed.ChangeName = change
		return nil
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch arg {
		case "--change":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") || strings.TrimSpace(args[i+1]) == "" {
				return CommandArgs{}, fmt.Errorf("--change requires a value: run `axiom sdd status --change <change>`")
			}
			i++
			if err := selectChange(args[i]); err != nil {
				return CommandArgs{}, err
			}
		case "--json":
			parsed.JSON = true
		case "--instructions":
			parsed.IncludeInstructions = true
		case "--cwd":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return CommandArgs{}, fmt.Errorf("--cwd requires a value")
			}
			parsed.CWD = args[i+1]
			i++
		case "--contract":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return CommandArgs{}, fmt.Errorf("--contract requires a value")
			}
			parsed.Contract = args[i+1]
			i++
			if err := validateStatusContract(parsed.Contract); err != nil {
				return CommandArgs{}, err
			}
		default:
			if strings.HasPrefix(arg, "--contract=") {
				parsed.Contract = strings.TrimPrefix(arg, "--contract=")
				if err := validateStatusContract(parsed.Contract); err != nil {
					return CommandArgs{}, err
				}
				continue
			}
			if value, ok := strings.CutPrefix(arg, "--change="); ok {
				if strings.TrimSpace(value) == "" {
					return CommandArgs{}, fmt.Errorf("--change requires a value: run `axiom sdd status --change <change>`")
				}
				if err := selectChange(value); err != nil {
					return CommandArgs{}, err
				}
				continue
			}
			if strings.HasPrefix(arg, "-") {
				return CommandArgs{}, fmt.Errorf("unknown sdd-status argument %q", arg)
			}
			if parsed.ChangeName == "" {
				parsed.ChangeName = arg
			} else if parsed.ChangeName != arg {
				return CommandArgs{}, fmt.Errorf("unexpected sdd-status argument %q", arg)
			}
		}
	}
	return parsed, nil
}

func validateStatusContract(contract string) error {
	if contract == StatusContractV2 || contract == AxiomStatusContractV2 || contract == AxiomStatusContractV1 {
		return nil
	}
	return fmt.Errorf("unsupported sdd-status contract %q. Start a fresh implementation state and rerun `axiom sdd status --contract axiom.sdd-status/v2`.", contract)
}

// withCandidateChanges anota en un estado select-change los cambios entre los que
// elegir: status no elige por su cuenta, pero los proyecta en un campo propio
// para que el consumidor no tenga que extraerlos de los motivos (H-43, RF-CLI-15).
func withCandidateChanges(status Status, changes []string) Status {
	status.CandidateChanges = append([]string(nil), changes...)
	return status
}
