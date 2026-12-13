package sddstatus

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/IGutierrezZ/axiom/v4/internal/multirole"
	"github.com/IGutierrezZ/axiom/v4/internal/pathquote"
)

// Issue #2547 (S1 of #2540): work units carry no structured target field, so
// the only honest signal that a task plan names an edit path outside its
// authorized roots is the prose itself. Detection is deliberately
// conservative: it inspects only backticked tokens inside markdown checkbox
// lines, and it flags a token only when it resolves to a path outside every
// authorized edit root. Different repositories are represented by their Git
// roots; targets inside the planning repository are narrowed to their
// containing edit roots; a target in no Git repository at all (#3504) is
// represented by its resolved directory. It catches the reported scenario
// (explicit `../sibling/...` and absolute paths); it cannot catch pure prose
// ("update the billing service"), and a context reference can raise a false
// block — acceptable because the consequence is an honest blocked status
// naming its exits, never silent authority. The one deterministic exit for a
// genuine read-only reference (#2934) is the `(read-only)` marker on the
// backticked path, which editTargetTokens honors per token without any prose
// inference.
//
// This derivation deliberately lives outside the #2515 runtime-readiness
// triple (RuntimeStatus.Complete/DecisionRequired/ActiveAttempt): edit
// authority is a property of the task plan, not of runtime execution, so
// TestOneReadinessPredicateHasNoRivalDerivations stays green by design.

var backtickedSpan = regexp.MustCompile("`([^`]+)`")

// readOnlyMarkerAfterToken is the one documented spelling of the read-only
// exit (#2934): `(read-only)` immediately after a backticked path, matched
// case-insensitively. It is token-scoped on purpose: a line that mixes a
// marked input with an unmarked path keeps the unmarked path as an edit
// target, so a marker anywhere on the line can never silence the consent
// gate for a target it does not annotate.
var readOnlyMarkerAfterToken = regexp.MustCompile(`(?i)^\s*\(read-only\)`)

// explicitPathContextMarker recognizes a line-level declared-path context
// (`Files:`, `Edit:`, `Touch:`) that authorizes an otherwise-inconclusive
// backticked token (no extension, does not yet exist) as an edit target.
// It is deliberately line-scoped, not token-scoped: an explicit marker names
// the whole line as a path declaration.
var explicitPathContextMarker = regexp.MustCompile(`(?i)\b(?:files?|edits?|touch(?:es)?)\s*:`)

// editTargetTokens is the one derivation of "which tokens on this line are
// edit targets": none when the line is not a checkbox, otherwise every
// path-like backticked token that is not itself annotated `(read-only)`.
// Both the edit-authority detector and the runtime-topology guard route
// through it so a read-only input never blocks either, and an unmarked
// sibling on the same line still does. workspaceRoot lets pathLikeToken tell
// a genuine repository path from prose that merely contains a slash (#4096,
// #4192, gp#598): a candidate must resolve to an existing path, look like a
// plausible new file, or sit in an explicit Files:/Edit:/Touch: declaration.
func editTargetTokens(line string, workspaceRoot string, rebase func(string) string) []string {
	if taskCheckbox.FindStringIndex(line) == nil {
		return nil
	}
	explicitContext := explicitPathContextMarker.MatchString(line)
	var tokens []string
	for _, span := range backtickedSpan.FindAllStringSubmatchIndex(line, -1) {
		token := line[span[2]:span[3]]
		if !pathLikeToken(token, workspaceRoot, explicitContext, rebase) || readOnlyMarkerAfterToken.MatchString(line[span[1]:]) {
			continue
		}
		tokens = append(tokens, token)
	}
	return tokens
}

// planCheckbox is one real checkbox of a task plan: its original line, which
// editTargetTokens and taskWorkUnitKey read, and what multirole.ScanTaskLines
// made of it.
type planCheckbox struct {
	raw  string
	task multirole.TaskLine
}

// planCheckboxes reads a task plan's checkboxes with the single task analyzer
// the role barrier, the dashboard and `axiom sdd status` share (H-85), so a
// checkbox inside a fenced code block is an example and never an edit target
// (H-116).
func planCheckboxes(tasksText string) []planCheckbox {
	lines := strings.Split(tasksText, "\n")
	tasks := multirole.ScanTaskLines(tasksText)
	boxes := make([]planCheckbox, 0, len(tasks))
	for _, task := range tasks {
		boxes = append(boxes, planCheckbox{raw: lines[task.Line-1], task: task})
	}
	return boxes
}

// detectUnauthorizedEditRoots scans tasks text (both status paths have text;
// the Engram store has no tasks.md path) for path-like tokens in checkbox
// lines outside fenced code blocks, resolves each against workspaceRoot to its nearest existing
// ancestor, and reports every resolved edit root outside allowedEditRoots.
// Targets in a different Git repository are represented by that repository's
// Git root; targets sharing the planning repository are narrowed by
// sameRepositoryEditRoot. allowedEditRoots is a parameter so a later slice can
// extend it with persisted per-change grants without touching detection
// (#2540 S2-S4).
//
// base is the directory the relative task paths resolve against: the workspace
// root, or the worktree of the change or role that owns the plan (INC-25 D-14).
// rebase rewrites each resolved path before it is reduced to its Git root, so a
// path inside the main checkout of a repository `axiom branch ensure`
// registered lands in that repository's worktree; the identity (or nil) keeps
// the historical behaviour byte for byte.
func detectUnauthorizedEditRoots(tasksText string, base string, allowedEditRoots []string, rebase func(string) string) []string {
	if rebase == nil {
		rebase = identityRebase
	}
	planningGitRoot := gitRootOf(resolveExistingPath(base))
	allowed := make([]string, 0, len(allowedEditRoots))
	for _, root := range allowedEditRoots {
		root = filepath.Clean(root)
		if resolved, err := filepath.EvalSymlinks(root); err == nil {
			root = resolved
		}
		allowed = append(allowed, root)
	}

	unauthorized := map[string]bool{}
	for _, box := range planCheckboxes(tasksText) {
		for _, token := range editTargetTokens(box.raw, base, rebase) {
			resolved := token
			if !filepath.IsAbs(resolved) {
				resolved = filepath.Join(base, resolved)
			}
			resolved = resolveExistingPath(rebase(filepath.Clean(resolved)))
			target := gitRootOf(resolved)
			missing := target
			// #3504: a path in no Git repository is still outside every
			// allowed root when it is; name its resolved directory.
			if target == "" || target == planningGitRoot {
				missing = sameRepositoryEditRoot(resolved)
			}
			if withinAnyRoot(missing, allowed) {
				continue
			}
			unauthorized[missing] = true
		}
	}

	roots := make([]string, 0, len(unauthorized))
	for root := range unauthorized {
		roots = append(roots, root)
	}
	sort.Strings(roots)
	return roots
}

// sameRepositoryEditRoot narrows a target inside the planning repository to
// the smallest existing canonical directory the grant ledger can persist. A
// different repository remains represented by its Git root above.
func sameRepositoryEditRoot(path string) string {
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		return filepath.Dir(path)
	}
	return path
}

// shellOperatorMarkers are the substrings that turn a token containing
// whitespace into a shell command line: sequencing, pipes, redirection and
// command substitution. No path anchoring can rescue a token carrying one.
var shellOperatorMarkers = []string{"&&", "||", ";", "|", ">", "<", "$("}

// windowsAbsolutePrefix matches a drive-letter or UNC prefix, recognized on
// every platform so a task plan written on Windows reads the same anywhere.
var windowsAbsolutePrefix = regexp.MustCompile(`^(?:[A-Za-z]:[\\/]|\\\\)`)

// pathAnchorPrefixes are the leading spellings that declare a token a path
// rather than prose: the home directory and the current and parent
// directories, in both separator styles.
var pathAnchorPrefixes = []string{"~/", "./", "../", `~\`, `.\`, `..\`}

// spacedTokenIsPath decides whether a backticked token that contains
// whitespace can still be a filesystem path. Real workspaces live in folders
// such as `Repos EMT/api/x.go`, but the same shape also carries command lines
// (`go test ./...`, `scripts/x.sh --update`) and HTTP routes (`GET
// /api/health`), so a token with whitespace is a path only when nothing marks
// it a command and something anchors it as a path:
//
//   - a word starting with `-` is a flag, and any shell operator is a command
//     line, so both reject outright, even under an explicit Files: context;
//   - otherwise it must be absolute (drive letter, UNC or `/`), start with
//     `~/`, `./` or `../`, have a first separator-delimited segment that exists
//     under workspaceRoot, or sit in an explicit Files:/Edit:/Touch:
//     declaration.
//
// Tokens without whitespace never reach this function.
func spacedTokenIsPath(token string, workspaceRoot string, explicitContext bool) bool {
	for _, word := range strings.Fields(token) {
		if strings.HasPrefix(word, "-") {
			return false
		}
	}
	for _, marker := range shellOperatorMarkers {
		if strings.Contains(token, marker) {
			return false
		}
	}
	if explicitContext || isRootedToken(token) || windowsAbsolutePrefix.MatchString(token) {
		return true
	}
	for _, prefix := range pathAnchorPrefixes {
		if strings.HasPrefix(token, prefix) {
			return true
		}
	}
	return firstSegmentExists(token, workspaceRoot)
}

// firstSegmentExists reports whether the first separator-delimited segment of
// a relative token names an existing entry under workspaceRoot, which is what
// ties a spaced relative path such as `Repos EMT/api/x.go` to the workspace.
func firstSegmentExists(token string, workspaceRoot string) bool {
	separator := strings.IndexAny(token, `/\`)
	if separator <= 0 {
		return false
	}
	_, err := os.Lstat(filepath.Join(workspaceRoot, token[:separator]))
	return err == nil
}

// pathLikeToken reports whether one backticked token reads as a genuine
// filesystem edit path rather than prose that merely contains a slash.
//
// A URL scheme always means prose, never a path, and a token without any
// separator is never a path either. A token with whitespace is a path only
// when spacedTokenIsPath says so (a space in a folder name is legitimate; a
// command line or an HTTP method plus route is not). Past that, the
// affirmative signals run FIRST: an explicit Files:/Edit:/Touch: declaration
// on the line, or the token (or its parent directory) already existing under
// workspaceRoot, settle the question outright — a real target must never be
// dropped by a shape-based exclusion just because it also happens to look
// route-ish or glob-ish (a real absolute directory with no extension, or an
// explicitly declared wildcard, still counts). Only when neither affirmative
// signal holds do the two shape-based exclusions apply: a glob wildcard
// (`*`, `?`, or an unbalanced/character-class `[...]`) reads as an
// import-specifier or ignore glob, not a literal path (#4096's
// `!../../i18n/*`) — except a `[...]` that is a clean, whole directory
// segment of an otherwise extensioned path is a framework dynamic-route
// name (`src/app/[id]/page.tsx`), not a glob; and a leading `/` with no file
// extension reads as a URL route, not an absolute filesystem path (#4192's
// bare `/`, gp#598's `/api/health`).
func pathLikeToken(token string, workspaceRoot string, explicitContext bool, rebase func(string) string) bool {
	if strings.Contains(token, "://") {
		return false
	}
	if strings.ContainsAny(token, " \t") && !spacedTokenIsPath(token, workspaceRoot, explicitContext) {
		return false
	}
	if !strings.ContainsRune(token, '/') && !strings.ContainsRune(token, filepath.Separator) {
		return false
	}
	if explicitContext || candidatePathExists(token, workspaceRoot, rebase) {
		return true
	}
	if looksLikeGlobPattern(token) {
		return false
	}
	if strings.HasPrefix(token, "/") && filepath.Ext(token) == "" {
		return false
	}
	return filepath.Ext(token) != ""
}

// bracketedPathSegment matches a whole path segment that is nothing but a
// `[...]` run (no nested slash or bracket) — a framework dynamic-route
// directory name, e.g. `[id]` or `[...slug]`, not a glob character class.
var bracketedPathSegment = regexp.MustCompile(`^\[[^/\[\]]+\]$`)

// looksLikeGlobPattern reports whether token carries a wildcard that reads as
// an import-specifier or ignore glob rather than a literal path. `*` and `?`
// are unconditional glob signals. A `[`/`]` run only counts when it is not a
// clean, whole bracketed directory segment of an otherwise extensioned path —
// which rules out real dynamic-route files like `src/app/[id]/page.tsx`.
func looksLikeGlobPattern(token string) bool {
	if strings.ContainsAny(token, "*?") {
		return true
	}
	if !strings.ContainsAny(token, "[]") {
		return false
	}
	if filepath.Ext(token) == "" {
		return true
	}
	for _, segment := range strings.Split(token, "/") {
		if strings.ContainsAny(segment, "[]") && !bracketedPathSegment.MatchString(segment) {
			return true
		}
	}
	return false
}

// isRootedToken reports whether token is already an absolute path rather
// than one that should be resolved against workspaceRoot. filepath.IsAbs
// alone is not enough: on Windows it requires a volume name, so a bare
// POSIX-style route literal like `/` or `/api/health` reads as relative and
// gets joined onto workspaceRoot — which trivially exists — misclassifying
// the route literal as a real edit path (#4192).
func isRootedToken(token string) bool {
	return filepath.IsAbs(token) || strings.HasPrefix(token, "/")
}

// candidatePathExists reports whether token, resolved against workspaceRoot
// when relative, already exists on disk — either the path itself or its
// containing directory (a plausible new file location). The bare filesystem
// root never counts: every absolute token trivially resolves under it, so
// treating it as "existing" would readmit #4192's bare `/` route literal.
// rebase (nil for none) is the relocation the detector applies afterwards: a
// `<repository>/...` path of a multirepo (H-177) exists in that repository, not
// under workspaceRoot, so the relocated path is checked too (H-191).
func candidatePathExists(token string, workspaceRoot string, rebase func(string) string) bool {
	resolved := token
	if !isRootedToken(resolved) {
		resolved = filepath.Join(workspaceRoot, resolved)
	}
	resolved = filepath.Clean(resolved)
	if resolved == string(filepath.Separator) {
		return false
	}
	if pathOrParentExists(resolved) {
		return true
	}
	return rebase != nil && !isRootedToken(token) && pathOrParentExists(rebase(resolved))
}

// pathOrParentExists reports whether path, or the directory that would hold it,
// exists.
func pathOrParentExists(path string) bool {
	if _, err := os.Lstat(path); err == nil {
		return true
	}
	info, err := os.Stat(filepath.Dir(path))
	return err == nil && info.IsDir()
}

// resolveExistingPath walks up to the nearest existing ancestor (task prose
// routinely names files that do not exist yet, like `../service-a/...`) and
// then evaluates symlinks so root comparisons happen on the paths the
// filesystem knows.
func resolveExistingPath(path string) string {
	current := path
	for {
		if _, err := os.Lstat(current); err == nil {
			break
		}
		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}
	if resolved, err := filepath.EvalSymlinks(current); err == nil {
		return resolved
	}
	return current
}

// gitRootOf walks up from path to the nearest directory containing a `.git`
// entry (a directory for ordinary repositories, a file for worktrees). An
// empty result means the path belongs to no repository; the edit-authority
// detector then names the resolved directory itself (#3504), while the
// runtime-topology guard has no common directory to compare and skips it.
func gitRootOf(path string) string {
	current := path
	if info, err := os.Stat(current); err != nil || !info.IsDir() {
		current = filepath.Dir(current)
	}
	for {
		if _, err := os.Lstat(filepath.Join(current, ".git")); err == nil {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return ""
		}
		current = parent
	}
}

func withinAnyRoot(target string, roots []string) bool {
	for _, root := range roots {
		if target == root || strings.HasPrefix(target, root+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// editAuthorityBlockedReason names each unauthorized edit root and the three
// exits: keep the plan inside the authorized edit roots, grant authority for
// the named paths, or mark a genuine read-only input with `(read-only)`.
//
// files names the plan files that carry those targets; none means the shared
// tasks.md. The token stays in English; the text is in Spanish (H-193).
func editAuthorityBlockedReason(roots []string, files ...string) string {
	quoted := make([]string, 0, len(roots))
	for _, root := range roots {
		quoted = append(quoted, pathquote.Quote(root))
	}
	plans, verb := planFilesLabel(files)
	return fmt.Sprintf(
		"blocked(edit_authority_missing): %s %s rutas de edición fuera de las raíces de edición autorizadas: %s; edita %s para que cada unidad de trabajo quede dentro de las raíces autorizadas, concede a este cambio autoridad de edición sobre esas rutas o marca una entrada de solo lectura con (read-only) justo después de su ruta entre comillas invertidas",
		plans, verb, strings.Join(quoted, ", "), plans,
	)
}

// planFilesLabel renders the plan files a diagnostic names and the verb that
// agrees with them: "tasks.md apunta a" for the shared plan (also when files is
// empty) and "tasks.a.md, tasks.b.md apuntan a" for per-role plans.
func planFilesLabel(files []string) (label, verb string) {
	if len(files) == 0 {
		return "tasks.md", "apunta a"
	}
	if len(files) == 1 {
		return files[0], "apunta a"
	}
	return fileList(files), "apuntan a"
}

// taskWorkUnitPrefix captures a checkbox line's own leading task number (the
// whole-number part before an optional `.sub` suffix, e.g. "1" from "1.1" or
// from a flat "2."), so lines sharing a phase number are one work unit.
var taskWorkUnitPrefix = regexp.MustCompile(`^\s*(?:[-*]|\d+[.)])\s+\[[ xX]\]\s*(\d+)(?:\.\d+)*\b`)

// taskWorkUnitKey extracts a checkbox line's leading work-unit number. ok is
// false when the line carries no leading number, and the caller then
// conservatively keeps that line in scope rather than guessing.
func taskWorkUnitKey(line string) (unit int, ok bool) {
	match := taskWorkUnitPrefix.FindStringSubmatch(line)
	if match == nil {
		return 0, false
	}
	n, err := strconv.Atoi(match[1])
	if err != nil {
		return 0, false
	}
	return n, true
}

// detectUnauthorizedEditRootsForCurrentWorkUnit scopes detection to the
// current work unit (#4103): a later work unit's own external targets must
// not block a distinct, currently-actionable work unit. "Current" is the
// lowest-numbered work unit that still has a pending checkbox; completed
// tasks are always in scope (their edits already happened), and a line whose
// task number cannot be parsed is conservatively kept in scope — matching
// detectUnauthorizedEditRoots's own whole-plan behavior when no work-unit
// structure can be found at all. It returns the in-scope (blocking) roots
// separately from the future work units' own roots, which are informational
// only.
func detectUnauthorizedEditRootsForCurrentWorkUnit(tasksText, base string, allowedEditRoots []string, rebase func(string) string) (blocking []string, future []string) {
	// Only the plan's real checkboxes count (H-116): an example inside a fenced
	// code block neither picks the current work unit nor names an edit target.
	boxes := planCheckboxes(tasksText)

	currentUnit, hasCurrent := 0, false
	for _, box := range boxes {
		if box.task.Checked {
			continue
		}
		unit, ok := taskWorkUnitKey(box.raw)
		if !ok {
			continue
		}
		if !hasCurrent || unit < currentUnit {
			currentUnit, hasCurrent = unit, true
		}
	}

	var inScope, outOfScope []string
	for _, box := range boxes {
		belongsToLaterUnit := false
		if hasCurrent && !box.task.Checked {
			if unit, ok := taskWorkUnitKey(box.raw); ok && unit != currentUnit {
				belongsToLaterUnit = true
			}
		}
		if belongsToLaterUnit {
			outOfScope = append(outOfScope, box.raw)
		} else {
			inScope = append(inScope, box.raw)
		}
	}

	blocking = detectUnauthorizedEditRoots(strings.Join(inScope, "\n"), base, allowedEditRoots, rebase)
	if len(outOfScope) == 0 {
		return blocking, nil
	}
	blockingSet := make(map[string]bool, len(blocking))
	for _, root := range blocking {
		blockingSet[root] = true
	}
	for _, root := range detectUnauthorizedEditRoots(strings.Join(outOfScope, "\n"), base, allowedEditRoots, rebase) {
		if !blockingSet[root] {
			future = append(future, root)
		}
	}
	return blocking, future
}

// futureEditRootsNote reports a later work unit's own unauthorized edit
// targets without blocking the current work unit (#4103). It is an informational
// diagnostic, so it travels on the non-blocking `notes` channel (#4372): it
// carries no `blocked(...)` reason code, never flips applyState, and — since a
// non-empty `blockedReasons` is a gate in every consumer contract — must never
// reach that gated field. It exists purely so a human sees the future authority
// need before reaching that work unit.
func futureEditRootsNote(roots []string, files ...string) string {
	quoted := make([]string, 0, len(roots))
	for _, root := range roots {
		quoted = append(quoted, pathquote.Quote(root))
	}
	plans := "tasks.md"
	if len(files) > 0 {
		plans = fileList(files)
	}
	return fmt.Sprintf(
		"note(future_edit_roots): una unidad de trabajo posterior de %s apunta a rutas de edición fuera de las raíces de edición autorizadas: %s; no bloquea la unidad de trabajo actual y no hace falta nada hasta llegar a esa unidad",
		plans, strings.Join(quoted, ", "),
	)
}

// applyEditAuthorityBlock forces applyState blocked before dependencies and
// nextRecommended derive from it, so a plan whose work units the sdd-apply
// outside-root guard would refuse never reports ready/apply. It runs only
// when apply would otherwise be ready: completed work needs no forward edit
// authority, and planning-blocked changes already carry their own reasons.
// It also returns the unauthorized edit roots so the caller can raise the typed
// consent question naming exactly them (#2563, S4b of #2540). Detection is
// scoped to the current work unit (#4103): a future work unit's own
// unauthorized roots are reported through the non-blocking notes channel (#4372),
// never as a blocker.
//
// Each plan resolves its relative paths against its own base (the worktree of
// the change or of its role, INC-25 D-14) and falls back to workspaceRoot when
// it has none; rebase relocates the paths of registered repositories' main
// checkouts into their worktrees. Identity rebase and plans without a base keep
// the behaviour from before the increment.
func applyEditAuthorityBlock(applyState ApplyState, reasons *blockerReasons, plans []planText, workspaceRoot, displayRoot string, allowedEditRoots []string, rebase func(string) string) (ApplyState, []string) {
	if applyState != ApplyReady {
		return applyState, nil
	}
	// H-177: in a multirepo a `..` or absolute path is rejected before any
	// authority is weighed, so no consent envelope can ever grant it.
	if reason := nonPortablePlansReason(plans); reason != "" {
		reasons.genuine = append(reasons.genuine, reason)
		return ApplyBlocked, nil
	}
	// Roles apply in parallel, each in its own repository, so the current work
	// unit is evaluated per plan file and the unauthorized roots are united: one
	// consent envelope then covers every active role. A single plan (the shared
	// tasks.md) takes this same path with one iteration and is unchanged.
	var roots, futureRoots, blockingFiles, futureFiles []string
	for _, plan := range plans {
		blocking, future := detectUnauthorizedEditRootsForCurrentWorkUnit(plan.text, plan.baseOr(workspaceRoot), allowedEditRoots, plan.rebaseThen(rebase))
		if len(blocking) != 0 {
			roots = append(roots, blocking...)
			blockingFiles = append(blockingFiles, plan.name)
		}
		if len(future) != 0 {
			futureRoots = append(futureRoots, future...)
			futureFiles = append(futureFiles, plan.name)
		}
	}
	roots = uniqueSorted(roots)
	// A root that blocks the current work unit of one role is not also "future".
	blockingSet := make(map[string]bool, len(roots))
	for _, root := range roots {
		blockingSet[root] = true
	}
	var pureFuture []string
	for _, root := range uniqueSorted(futureRoots) {
		if !blockingSet[root] {
			pureFuture = append(pureFuture, root)
		}
	}
	if len(pureFuture) != 0 {
		reasons.notes = append(reasons.notes, futureEditRootsNote(displayPaths(displayRoot, pureFuture), planFileNames(plans, futureFiles)...))
	}
	if len(roots) == 0 {
		return applyState, nil
	}
	reasons.genuine = append(reasons.genuine, editAuthorityBlockedReason(displayPaths(displayRoot, roots), planFileNames(plans, blockingFiles)...))
	return ApplyBlocked, roots
}

// displayPaths son las raíces tal como las nombra un motivo para la persona (H-192): relativas a la
// carpeta maestra (displayRoot; en un multirepo, la que contiene los repositorios y sus worktrees) y
// con «/» las que están dentro de ella, absolutas las demás. Las raíces que
// devuelve el detector y que lleva el sobre de consentimiento siguen absolutas: se ejecutan.
func displayPaths(displayRoot string, paths []string) []string {
	bases := []string{filepath.Clean(displayRoot)}
	if resolved, err := filepath.EvalSymlinks(displayRoot); err == nil && resolved != bases[0] {
		bases = append(bases, resolved)
	}
	shown := make([]string, 0, len(paths))
	for _, path := range paths {
		shown = append(shown, displayPath(bases, path))
	}
	return shown
}

// displayPath es path relativa a la primera de bases que la contiene, o path si ninguna la contiene.
func displayPath(bases []string, path string) string {
	for _, base := range bases {
		if workspaceRootless(base) {
			continue
		}
		rel, err := filepath.Rel(base, path)
		if err != nil || rel == "." || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		return filepath.ToSlash(rel)
	}
	return path
}

// workspaceRootless dice si base no sirve de raíz: vacía o la raíz del sistema de ficheros.
func workspaceRootless(base string) bool {
	return base == "" || base == "." || filepath.Dir(base) == base
}

// nonPortablePlansReason is the `blocked(task_path_not_portable)` reason for the
// multirepo plans that name `..` or absolute paths, or "" when none does.
func nonPortablePlansReason(plans []planText) string {
	var paths, files, repositories []string
	for _, plan := range plans {
		if len(plan.repositories) == 0 {
			continue
		}
		if found := NonPortableTaskPaths(plan.text); len(found) != 0 {
			paths = append(paths, found...)
			files = append(files, plan.name)
			repositories = plan.repositories
		}
	}
	if len(paths) == 0 {
		return ""
	}
	return taskPathNotPortableReason(paths, files, repositories)
}

// rebaseThen applies the plan's own repository rebase (H-177) and then the
// shared one; a plan without its own rebase uses the shared one alone.
func (plan planText) rebaseThen(shared func(string) string) func(string) string {
	if shared == nil {
		shared = identityRebase
	}
	if plan.rebase == nil {
		return shared
	}
	return func(path string) string { return shared(plan.rebase(path)) }
}

// planFileNames returns the plan files to name in a diagnostic: nothing for the
// shared tasks.md (so the historical wording applies) and the contributing
// files for per-role plans.
func planFileNames(plans []planText, contributing []string) []string {
	if len(plans) < 2 && (len(plans) == 0 || plans[0].name == "tasks.md") {
		return nil
	}
	return contributing
}
