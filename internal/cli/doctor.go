package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	toml "github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"

	"github.com/yoshpy-dev/ralph/internal/config"
	"github.com/yoshpy-dev/ralph/internal/org"
	"github.com/yoshpy-dev/ralph/internal/org/driver"
	"github.com/yoshpy-dev/ralph/internal/scaffold"
	"github.com/yoshpy-dev/ralph/internal/upgrade"
)

func newDoctorCmd() *cobra.Command {
	var probeModels, strict bool
	var stateDir string
	cmd := &cobra.Command{
		Use:   "doctor",
		Short: "Check environment and project setup",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDoctorStateDir(".", probeModels, strict, stateDir, cmd.Flags().Changed("state-dir"))
		},
	}
	cmd.Flags().BoolVar(&probeModels, "probe-models", false,
		"probe each distinct driver and model of [org.role_models] by launching a minimal CLI invocation per pair, "+
			"without --model for a model of \"\" (slower; requires claude/codex on PATH)")
	cmd.Flags().BoolVar(&strict, "strict", false,
		"fail (exit 1) on FR-9 scaffold-integrity violations (core file hashes, managed block health, "+
			"settings.json owned keys, conflict markers, manifest/disk consistency — plus the meta-failures "+
			"that make any of those checks impossible to run: an unparseable manifest, an ownership-planning "+
			"error such as an unreadable tracked file, or a per-check computation error (e.g. an unreadable "+
			"block surface, an invalid-JSON settings.json)); without --strict the "+
			"same findings are printed as warnings and doctor's exit code is unaffected. --strict only elevates "+
			"these scaffold checks — every other doctor check (e.g. missing claude/codex CLI) keeps its "+
			"existing pass/warn/fail semantics. Note: (b) managed blocks and (c) settings.json owned keys "+
			"compare disk content against the CURRENT BINARY's embedded templates, so after upgrading the "+
			"ralph binary itself, run ralph upgrade first, then doctor --strict — otherwise a pending, "+
			"not-yet-applied template update fails --strict even though nothing is actually broken. (a) core "+
			"file hashes deliberately tolerates that same pending-update state (FR-4) and does not flag it; "+
			"this asymmetry between (a) and (b)/(c) is intentional, not a bug")
	cmd.Flags().StringVar(&stateDir, "state-dir", "",
		"org state directory the merge guarantee check caches its result in (default: the ledger ralph resolves -- "+
			"[org].state_dir in ralph.local.toml, else the main worktree's .harness/state/org)")
	return cmd
}

type checkResult struct {
	Name   string `json:"name"`
	Status string `json:"status"` // pass, info, warn, fail
	Detail string `json:"detail,omitempty"`
}

// runDoctor is the pre-org-runtime entry point, preserved so existing
// callers/tests that don't know about --probe-models keep working unchanged.
// It never runs model-pool probes (equivalent to --probe-models=false).
func runDoctor(targetDir string) error {
	return runDoctorOpts(targetDir, false)
}

// runDoctorOpts is runDoctor plus the --probe-models opt-in: when true, each
// distinct driver and model of [org.role_models] is probed via
// internal/org/driver.ProbeModel (Check 12). Model probes launch one CLI
// invocation per pair, so they stay opt-in and off by default. Beyond them,
// the checks that spawn subprocesses are the --version probes (Checks 1 and
// 2) and the merge guarantee (Check 11c): `git rev-parse` to find the org
// state dir (unless --state-dir names
// it; also to find the personal ralph.local.toml whose [org].state_dir may
// name it), then, under one 20 s deadline, `git remote get-url origin`,
// `ssh -G <host>` for an ssh origin whose host is a plain host name (in a
// process group of its own, bounded by 5 s of that deadline), and up to four
// `gh api` calls, with no gh call when gh is not on PATH; a SIGINT, SIGTERM,
// or SIGHUP while these three run stops them, ssh -G's whole process group
// included (doctorMergeGuaranteeSignalContext), and doctor then runs no
// later check. The Node
// toolchain (Check 14) runs `git ls-files` (up to 10 s, toolchain.LsFilesTimeout)
// and, when the directory has a Node marker, one login shell as its probe
// (`$SHELL -lc`, or `/bin/sh -lc`; up to 20 s, doctorNodeTimeout). With
// claude in [org].driver_pool, the state of a claude seat (Check 8c) runs
// `claude agents --json` once, after herdr, lsof, and ps have found the herdr
// server's CLAUDE_CONFIG_DIR, all under one deadline of 3 s
// (doctorClaudeAgentsTimeout).
//
// Signature/behavior preserved exactly (never runs under --strict, always
// strict=false) so pre-existing callers/tests that predate FR-9 doctor
// --strict (docs/specs/2026-08-17-overlay-scaffold-v2.md) keep working
// unchanged, mirroring how runDoctor itself wraps this function.
// runDoctorFull is the --strict-aware superset.
func runDoctorOpts(targetDir string, probeModels bool) error {
	return runDoctorFull(targetDir, probeModels, false)
}

// runDoctorFull is runDoctorOpts plus the --strict opt-in (FR-9, Phase 5):
// when true, violations found by checkScaffoldIntegrity's five FR-9
// sub-checks are reported as "fail" (and therefore flip doctor's exit code)
// instead of "warn". strict never affects any other check.
func runDoctorFull(targetDir string, probeModels, strict bool) error {
	return runDoctorStateDir(targetDir, probeModels, strict, "", false)
}

// runDoctorStateDir is runDoctorFull plus --state-dir, which newDoctorCmd
// calls directly: when stateDirSet, stateDir is the org state dir the merge
// guarantee (Check 11c) is cached in, the way --state-dir names the ledger
// for the org verbs, so neither git nor the personal ralph.local.toml is
// read to find it. stateDir never affects any other check.
func runDoctorStateDir(targetDir string, probeModels, strict bool, stateDir string, stateDirSet bool) error {
	cfg, cfgErr := config.Load(filepath.Join(targetDir, "ralph.toml"))
	if cfgErr != nil {
		// With an error config.Load may return a Config holding the values
		// it read before the error, so the checks below use Default(), as
		// the warn line says (plan 2026-11-01-org-ledger-gaps, D3).
		cfg = config.Default()
	}
	var results []checkResult

	if cfgErr != nil && !errors.Is(cfgErr, fs.ErrNotExist) {
		results = append(results, checkResult{
			Name:   "ralph.toml",
			Status: "warn",
			Detail: fmt.Sprintf("parse error: %v — using defaults", cfgErr),
		})
	}

	// Checks 1 and 2: Claude Code CLI and Codex. Both are probed before
	// either line is decided, because doctor needs only one of them unless
	// [doctor].require_*_cli says otherwise -- see checkAgentCLIs.
	claudeResult, codexResult := checkAgentCLIs(cfg)
	results = append(results, claudeResult, codexResult)

	// Check 3: Codex hook wiring ([features] hooks; hooks.json schema + dispatcher routing; stale config.toml [hooks] table).
	results = append(results, checkCodexEffectiveConfig(targetDir))

	// Check 3b: whether codex approved those hooks. Static read of the
	// hooks.json codex reads for targetDir (the main checkout's from a linked
	// worktree) and [hooks.state] of the user's codex config.toml, only when
	// codex is in [org].driver_pool; warns when a hook has no approval or is
	// turned off, since codex skips it in a seat -- see checkCodexHookTrust
	// (issue #310).
	results = append(results, checkCodexHookTrust(cfg.Org, targetDir, doctorCodexSandboxEnv))

	// Check 4: Hooks integrity.
	results = append(results, checkHooks(targetDir))

	// Check 5: Manifest version.
	results = append(results, checkManifestVersion(targetDir))

	// Check 6: Language pack verify.sh (checks project's installed packs via manifest).
	results = append(results, checkInstalledPacks(targetDir)...)

	// Check 7: Go availability.
	results = append(results, checkGo(cfg))

	// Check 8: herdr availability (org runtime driver adapter).
	herdrResult := checkHerdrAvailable()
	results = append(results, herdrResult)

	// Check 8b: codex/claude shell aliases that add seat-launch flags (static
	// rc scan). Only org seats are affected, so nothing warns unless herdr is
	// present; with herdr, codex findings and claude --permission-mode
	// findings warn, and a claude --model finding stays informational. An
	// alias a HERDR_PANE_ID test keeps out of herdr's panes is informational
	// whatever its flags -- see checkShellAliases and
	// docs/recipes/codex-seat-permissions.md.
	results = append(results, checkShellAliases(doctorShellAliasEnv, herdrResult.Status == "pass"))

	// Check 8c: whether `claude agents --json` answers, from which ralph org
	// send, resume, and status --live read a claude seat's own state. Only
	// when claude is in [org].driver_pool is there a line; warn when it does
	// not answer, since those verbs then go by herdr and the screen alone,
	// never fail -- see checkClaudeAgents (issue #386).
	results = append(results, checkClaudeAgents(cfg.Org)...)

	// Check 9: agmsg availability (org runtime driver adapter).
	results = append(results, checkAgmsgAvailable(driver.ResolveAgmsgHome(cfg.Org.AgmsgHome)))

	// Check 9b: variables ralph no longer reads (RALPH_ORG_AGMSG_HOME,
	// RALPH_ORG_STATE_DIR, and the standard flow's four of retiredEnvs)
	// still set in the environment. Only then is there a line, one per
	// variable -- see checkRetiredEnv.
	results = append(results, checkRetiredEnv(os.Getenv)...)

	// Check 10: [org] envelope summary (each role's driver and model,
	// max_seats, permission default).
	results = append(results, checkOrgEnvelope(cfg))

	// Check 10b: [org.role_models] / [org.permissions.roles] keys that still
	// use a renamed role's old name. config.Load accepts them and nothing
	// reads them, so this is the only place an operator hears about it
	// before `ralph org spawn` refuses.
	results = append(results, checkOrgRetiredRoleKeys(cfg))

	// Check 10c: [org].model_pool and [org.roles], which ralph no longer
	// reads, still set in ralph.toml or ralph.local.toml (one warn per file
	// and key). config.Load records them and goes on; spawn, start, and
	// director start refuse while [org.roles] is set.
	results = append(results, checkOrgLegacyModelKeys(cfg)...)

	// Check 10d: [org.role_models] entries whose driver is not in
	// [org].driver_pool (one warn per role). config.Load does not check
	// this (plan 2026-11-05-org-role-models, D9); launching such a role
	// without --driver and --model is refused.
	results = append(results, checkOrgRoleModelDrivers(cfg)...)

	// Check 11: the codex slugs of [org.role_models] vs codex's local
	// models_cache.json. Always runs unconditionally (no flag) -- it is a
	// single local file read, never spawns a process, unlike Check 12 below.
	results = append(results, checkCodexModelSlugs(cfg))

	// Check 11b: codex sandbox vs agmsg's message store. Static read of the
	// user's codex config.toml plus the project's [org] envelope (driver_pool,
	// permissions roles/default); warns when a role that could actually run
	// under workspace-write exists but no writable root covers the agmsg
	// store -- see checkCodexAgmsgWritableRoot and
	// docs/recipes/codex-seat-permissions.md. projectDir is targetDir made
	// absolute ("" when that fails) so the warn can tell whether the store
	// itself lies inside the project (issue #170).
	projectDir, projectDirErr := filepath.Abs(targetDir)
	if projectDirErr != nil {
		projectDir = ""
	}
	results = append(results, checkCodexAgmsgWritableRoot(cfg.Org, driver.ResolveAgmsgHome(cfg.Org.AgmsgHome), projectDir, doctorCodexSandboxEnv))

	// Check 11b-2: the network of codex seats under workspace-write, read
	// from the project's [org] envelope alone (driver_pool, codex_verified,
	// permissions roles/default, codex_network_access), with Check 11b's
	// predicates for whether such a seat can start. info while
	// codex_network_access is true, warn while it is false (a check that
	// needs the network fails inside those seats), never fail -- see
	// checkCodexSeatNetwork and docs/recipes/codex-seat-permissions.md.
	results = append(results, checkCodexSeatNetwork(cfg.Org))

	// Check 11c: the merge guarantee of origin's default branch (FR-7):
	// whether GitHub makes a PR's required checks pass on the latest default
	// branch before it merges, read with git and gh under one 20 s deadline
	// (no gh call when gh is not on PATH). pass for github_protection, warn
	// for pr_checks_only, info for unknown, never fail. The result is cached
	// in the org state dir (--state-dir when passed), only when that dir
	// already exists, for `ralph status` and `ralph org merge-order`; a
	// stale cache that can be neither replaced nor removed is warn too. An
	// org state dir that cannot be resolved (a broken personal
	// ralph.local.toml) adds a fail line before it, and the result is not
	// cached. A SIGINT, SIGTERM, or SIGHUP while the check runs stops it
	// (ssh -G's process group with it): doctor then runs no later check,
	// prints the lines so far, and returns an error -- see
	// checkMergeGuarantee.
	resolveMergeGuaranteeEnv := func(targetDir string) (org.MergeGuaranteeParams, string, error) {
		return doctorMergeGuaranteeEnv(targetDir, stateDir, stateDirSet)
	}
	mergeGuaranteeResults, mergeGuaranteeInterrupted := checkMergeGuarantee(context.Background(), targetDir, resolveMergeGuaranteeEnv)
	results = append(results, mergeGuaranteeResults...)
	if mergeGuaranteeInterrupted != nil {
		return printDoctorResults(results, &doctorInterrupt{
			check: mergeGuaranteeCheckName, doing: "read origin's repository", cause: mergeGuaranteeInterrupted})
	}

	// Check 12: optional [org.role_models] probes (--probe-models).
	if probeModels {
		results = append(results, checkOrgModelProbes(cfg, driver.ExecRunner{})...)
	}

	// Check 13: FR-9 scaffold integrity (core hashes, managed blocks,
	// settings.json owned keys, conflict markers, manifest/disk
	// consistency). Always runs (findings are warnings by default); strict
	// controls only whether a violation is reported as "fail". See
	// checkScaffoldIntegrity's doc comment for the no-manifest/legacy-manifest
	// short-circuits.
	results = append(results, checkScaffoldIntegrity(targetDir, strict)...)

	// Check 14: the Node toolchain (plan 2026-11-12-gate-tool-versions, D6,
	// issue #311): the Node and package-manager versions the repository asks
	// for (.node-version, .nvmrc, engines.node, packageManager) against what
	// a non-interactive login shell ($SHELL -lc) resolves, in each place the
	// gate measures. A repository with no Node marker runs no shell; its
	// lines are warn and info only, never fail. A SIGINT, SIGTERM, or SIGHUP
	// while its probe runs is a warn line too, and nodeInterrupted then makes
	// doctor return an error once every line is printed -- see
	// checkNodeToolchain.
	nodeResults, nodeInterrupted := checkNodeToolchain(targetDir)
	results = append(results, nodeResults...)
	var interrupt *doctorInterrupt
	if nodeInterrupted != nil {
		interrupt = &doctorInterrupt{check: nodeToolchainCheckName, doing: "measured the tools", cause: nodeInterrupted}
	}
	return printDoctorResults(results, interrupt)
}

// doctorInterrupt is a check a SIGINT, SIGTERM, or SIGHUP stopped
// (checkMergeGuarantee, checkNodeToolchain): its name, what it was doing,
// for doctor's error, and the cause its context ended with.
type doctorInterrupt struct {
	check, doing string
	cause        error
}

// printDoctorResults prints doctor's report of results and returns doctor's
// error. Without interrupt the error is nil when no line is fail, else one
// that counts the fail lines. With interrupt, a line tells the user to run
// doctor again, and the error says which check the signal stopped, wraps
// its cause, and counts the fail lines when there are any.
func printDoctorResults(results []checkResult, interrupt *doctorInterrupt) error {
	fmt.Println("ralph doctor")
	fmt.Println()

	allPass := true
	for _, r := range results {
		icon := "✓"
		switch r.Status {
		case "info":
			icon = "ℹ"
		case "warn":
			icon = "⚠"
		case "fail":
			icon = "✗"
			allPass = false
		}
		fmt.Printf("  %s %s: %s", icon, r.Name, r.Status)
		if r.Detail != "" {
			fmt.Printf(" — %s", r.Detail)
		}
		fmt.Println()
	}

	fmt.Println()
	if interrupt != nil {
		fmt.Printf("Interrupted: the %s check did not finish. Run ralph doctor again.\n", interrupt.check)
		if !allPass {
			fmt.Println("Some checks failed. Fix the issues above.")
			return fmt.Errorf("doctor: interrupted (%w) while the %s check %s; %d check(s) failed",
				interrupt.cause, interrupt.check, interrupt.doing, countFailed(results))
		}
		return fmt.Errorf("doctor: interrupted (%w) while the %s check %s", interrupt.cause, interrupt.check, interrupt.doing)
	}
	if allPass {
		fmt.Println("All checks passed.")
		return nil
	}
	fmt.Println("Some checks failed. Fix the issues above.")
	return fmt.Errorf("doctor: %d check(s) failed", countFailed(results))
}

func countFailed(results []checkResult) int {
	n := 0
	for _, r := range results {
		if r.Status == "fail" {
			n++
		}
	}
	return n
}

// doctorProbeTimeout bounds each `<bin> --version` that probeBinary runs.
// 5 s is the bound for users of ralph doctor; internal/cli's TestMain raises
// it for the package's stub binaries.
var doctorProbeTimeout = 5 * time.Second

// probeBinary runs `<bin> --version` to confirm the binary on PATH is actually
// callable. A bare exec.LookPath success is not enough — stale or broken
// shims (npm-installed CLIs that lost their entry script, version managers
// pointing at a removed install) appear on PATH but blow up at runtime,
// which lets `ralph doctor` report `pass` while every subsequent /implement or
// /cross-review fails.
//
// Bounded by doctorProbeTimeout (5 s for users) so a hung CLI cannot wedge
// `ralph doctor`; the timeout error names the bound it used.
// Returns the first non-empty line of the version output so multi-line
// banners do not break the doctor table layout.
func probeBinary(bin string) (version string, err error) {
	if _, lookErr := exec.LookPath(bin); lookErr != nil {
		return "", fmt.Errorf("%s not found in PATH: %w", bin, lookErr)
	}
	ctx, cancel := context.WithTimeout(context.Background(), doctorProbeTimeout)
	defer cancel()
	out, runErr := exec.CommandContext(ctx, bin, "--version").CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return "", fmt.Errorf("%s --version timed out after %s", bin, doctorProbeTimeout)
	}
	if runErr != nil {
		return "", fmt.Errorf("%s --version failed: %w", bin, runErr)
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		if trimmed := strings.TrimSpace(line); trimmed != "" {
			return trimmed, nil
		}
	}
	return "", fmt.Errorf("%s --version produced no output", bin)
}

// agentCLIProbe is what probeBinary returned for one agent CLI.
type agentCLIProbe struct {
	Version string
	Err     error
}

// checkAgentCLIs is Checks 1 and 2: it probes claude and codex once each,
// then decides both lines with agentCLIResults.
func checkAgentCLIs(cfg config.Config) (claude, codex checkResult) {
	var claudeProbe, codexProbe agentCLIProbe
	claudeProbe.Version, claudeProbe.Err = probeBinary("claude")
	codexProbe.Version, codexProbe.Err = probeBinary("codex")
	return agentCLIResults(cfg.Doctor, claudeProbe, codexProbe)
}

// agentCLIResults decides the "Claude Code CLI" and "Codex" lines from the
// two probes and [doctor]. ralph runs on either CLI, so one that is not
// usable fails only when its require_*_cli is true or when the other one is
// not usable either; otherwise it warns that the plan advisory and
// cross-review that call it will not run.
func agentCLIResults(doctor config.DoctorConfig, claude, codex agentCLIProbe) (claudeResult, codexResult checkResult) {
	claudeResult = agentCLIResult("Claude Code CLI", "claude", claude, doctor.RequireClaudeCLI, "codex", codex.Err == nil)
	codexResult = agentCLIResult("Codex", "codex", codex, doctor.RequireCodexCLI, "claude", claude.Err == nil)
	return claudeResult, codexResult
}

// agentCLIResult decides one line of agentCLIResults: probe and required
// are this CLI's, otherBin and otherUsable the other CLI's.
func agentCLIResult(name, bin string, probe agentCLIProbe, required bool, otherBin string, otherUsable bool) checkResult {
	r := checkResult{Name: name}
	switch {
	case probe.Err == nil:
		r.Status = "pass"
		r.Detail = probe.Version
	case required:
		r.Status = "fail"
		r.Detail = fmt.Sprintf("%s unusable: %v", bin, probe.Err)
	case otherUsable:
		r.Status = "warn"
		r.Detail = fmt.Sprintf("%s unusable (not required): %v — %s is usable, so ralph runs, but the plan advisory and cross-review that call %s will not run",
			bin, probe.Err, otherBin, bin)
	default:
		r.Status = "fail"
		r.Detail = fmt.Sprintf("%s unusable: %v — neither claude nor codex is usable, and ralph needs at least one of them", bin, probe.Err)
	}
	return r
}

// checkCodexEffectiveConfig confirms that Codex's project-level hook wiring
// is structurally sound. `.codex/hooks.json` is the source of truth for
// Codex hooks (live-fire evidence:
// docs/evidence/codex-hooks-livefire-slice1-2026-08-20.md — on the codex-cli
// release this was verified against, inline `.codex/config.toml`
// `[[hooks.*]]` entries never fired while the equivalent hooks.json entry
// did). This check therefore validates hooks.json's schema and dispatcher
// routing, and flags a config.toml that still carries `[hooks]`/
// `[[hooks.*]]` tables as a stale duplicate representation. We cannot probe
// Codex's project trust state from Go, so a structurally sound result still
// reminds the operator to confirm `codex trust .` via the .codex/README.md
// guidance, and points at the next check, checkCodexHookTrust, which
// compares the hooks with the approvals in codex's user config.
//
// This is an environment check (warn-level findings), not part of FR-9
// scaffold integrity. `--strict` never escalates these findings; the only
// `fail` this check produces is an unparseable `config.toml`.
func checkCodexEffectiveConfig(targetDir string) checkResult {
	r := checkResult{Name: "Codex effective config"}
	cfgPath := filepath.Join(targetDir, ".codex", "config.toml")
	data, err := os.ReadFile(cfgPath)
	if errors.Is(err, fs.ErrNotExist) {
		r.Status = "warn"
		r.Detail = ".codex/config.toml not found"
		return r
	}
	if err != nil {
		r.Status = "warn"
		r.Detail = fmt.Sprintf("could not read .codex/config.toml: %v", err)
		return r
	}

	var raw map[string]any
	if err := toml.Unmarshal(data, &raw); err != nil {
		r.Status = "fail"
		r.Detail = fmt.Sprintf("invalid .codex/config.toml: %v", err)
		return r
	}

	var findings []string

	// [features] hooks: an explicit `false` disables Codex project hooks
	// outright, worth a warn. An absent key is left lenient — the official
	// hooks doc does not specify a default when the key is omitted, so
	// doctor does not assume either value (leniency decision recorded in
	// docs/evidence/codex-hooks-livefire-slice1-2026-08-20.md). A present
	// but non-boolean value (e.g. a quoted "false") is a third, distinct
	// state — also a warn, since Codex may not enable hooks with a
	// malformed value and silently passing here would misreport
	// enablement.
	if features, ok := raw["features"].(map[string]any); ok {
		if hv, present := features["hooks"]; present {
			if b, isBool := hv.(bool); isBool {
				if !b {
					findings = append(findings, "[features] hooks = false — Codex project hooks are disabled")
				}
			} else {
				// Present but not a boolean (e.g. hooks = "false" typo):
				// distinct from the lenient absent-key case — Codex may
				// not enable hooks with a malformed value, so silently
				// passing here would misreport enablement (cross-review
				// AR#1, cycle 1,
				// docs/reports/cross-review-triage-codex-hooks-json-wiring.md).
				// No %T in the message: raw Go type names leak internals,
				// the same readability call validateCodexHooksJSON makes.
				findings = append(findings, "[features] hooks must be a boolean — a quoted or otherwise non-boolean value may leave hooks disabled; use `hooks = true`")
			}
		}
	}

	// A surviving config.toml [hooks]/[[hooks.*]] table is a stale
	// duplicate representation now that hooks.json is the source of truth.
	// Codex itself records hook trust under [hooks.state...], so a [hooks]
	// table whose only child key is "state" is not a stale duplicate.
	if hooksTable, ok := raw["hooks"].(map[string]any); ok && hasNonStateHooksKey(hooksTable) {
		findings = append(findings, "both representations exist; hooks.json is the source of truth — remove the config.toml [hooks] entries")
	}

	hooksJSONPath := filepath.Join(targetDir, ".codex", "hooks.json")
	hjData, err := os.ReadFile(hooksJSONPath)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		findings = append(findings, ".codex/hooks.json not found — Codex project hooks are not wired")
	case err != nil:
		findings = append(findings, fmt.Sprintf("could not read .codex/hooks.json: %v", err))
	default:
		findings = append(findings, validateCodexHooksJSON(hjData)...)
	}

	if len(findings) > 0 {
		r.Status = "warn"
		r.Detail = strings.Join(findings, "; ")
		return r
	}

	r.Status = "pass"
	r.Detail = "hooks.json wired; confirm `codex trust .` ran for this project (hook approvals: see Codex hook trust)"
	return r
}

// hasNonStateHooksKey reports whether a config.toml [hooks] table has any
// child key other than "state" (Codex's own trust record).
func hasNonStateHooksKey(hooksTable map[string]any) bool {
	for k := range hooksTable {
		if k != "state" {
			return true
		}
	}
	return false
}

// hookScriptBasenameRe extracts "*.sh" basenames out of a hooks.json command
// string, mirroring tests/test-hook-wiring.sh's
// check_no_direct_hook_scripts_in_hooks_json grep -oE pattern — used by
// validateCodexHooksJSON to flag a command that bypasses ralph-dispatch.sh
// by calling another hook script directly (C3-M1, cycle 3,
// docs/reports/self-review-2026-08-20-codex-hooks-json-wiring.md). Keeping
// this check in Go (not just the shell test) means a scaffolded project —
// which does not ship tests/ — still gets it from `ralph doctor`.
var hookScriptBasenameRe = regexp.MustCompile(`[A-Za-z0-9_.-]+\.sh`)

// codexShippedHookEvents is the set of Codex hooks.json events ralph ships
// dispatcher routing for (.codex/hooks.json + templates/base/.codex/hooks.json).
// validateCodexHooksJSON checks that each of these has at least one handler
// routed through ralph-dispatch.sh. Keep in sync with the shipped hooks.json
// event set (the codex-hooks-multi-event plan, docs/plans/) —
// SessionEnd/PreCompact are deliberately not included (see that plan's
// non-goals and docs/tech-debt/README.md).
// TestCodexShippedHookEventsMatchesShippedHooksJSON pins this list against
// the tracked templates/base/.codex/hooks.json event set.
var codexShippedHookEvents = []string{"PostToolUse", "PreToolUse", "SessionStart", "UserPromptSubmit"}

// dispatchEventArgRes holds one compiled regexp per codexShippedHookEvents
// entry, each requiring "ralph-dispatch.sh <event>" (optionally wrapped in a
// single matching quote, e.g. `"PostToolUse"` or `'PostToolUse'`, since both
// are legal shell and semantically identical to the unquoted form) with the
// event name immediately followed by a word boundary (a quote,
// non-alphanumeric/underscore character, or end of string). A per-event
// "routed" flag must confirm the dispatcher was invoked with the MATCHING
// event argument, not just referenced by basename — a PreToolUse entry
// whose command ends in "ralph-dispatch.sh PostToolUse" is a mis-wiring, not
// valid routing for PreToolUse, and the boundary check keeps
// "ralph-dispatch.sh PostToolUse" from falsely matching a command that
// actually invokes "ralph-dispatch.sh PostToolUseExtra".
var dispatchEventArgRes = func() map[string]*regexp.Regexp {
	res := make(map[string]*regexp.Regexp, len(codexShippedHookEvents))
	for _, ev := range codexShippedHookEvents {
		res[ev] = regexp.MustCompile(`ralph-dispatch\.sh\s+["']?` + regexp.QuoteMeta(ev) + `(?:["']|[^A-Za-z0-9_]|$)`)
	}
	return res
}()

// validateCodexHooksJSON checks hooksJSONData against the official Codex
// hooks.json schema (top-level "hooks" -> event-name keys -> matcher-group
// arrays -> {"type":"command","command":<string>} handlers), confirms that
// every event in codexShippedHookEvents has at least one handler routed
// through ralph-dispatch.sh AND invoked with that event's own name as the
// dispatcher argument (the layered .d dispatcher Claude Code also uses; see
// dispatchEventArgRes), and flags any command that references a *.sh script
// other than ralph-dispatch.sh directly (a dispatcher bypass — C3-M1). Every
// defect is reported as a distinct finding string; callers treat a
// non-empty result as a warn, never a fail — this mirrors
// checkCodexEffectiveConfig's warn-level environment-check contract (not
// part of FR-9 scaffold integrity, so never --strict-eligible).
func validateCodexHooksJSON(hooksJSONData []byte) []string {
	var doc map[string]any
	if err := json.Unmarshal(hooksJSONData, &doc); err != nil {
		return []string{fmt.Sprintf("invalid JSON in .codex/hooks.json: %v", err)}
	}

	hooksRaw, ok := doc["hooks"]
	if !ok {
		return []string{`hooks.json is missing the top-level "hooks" key (schema: {"hooks": {"<event>": [...]}})`}
	}
	events, ok := hooksRaw.(map[string]any)
	if !ok {
		return []string{`hooks.json "hooks" value must be an object keyed by event name`}
	}

	var findings []string
	// dispatcherRoutedByEvent is set to true, per shipped event, by the
	// dispatchEventArgRes match below; missing keys read as false via Go's
	// map zero-value semantics, so no pre-population loop is needed here.
	dispatcherRoutedByEvent := make(map[string]bool, len(codexShippedHookEvents))

	for eventName, groupsRaw := range events {
		groups, ok := groupsRaw.([]any)
		if !ok {
			findings = append(findings, fmt.Sprintf("hooks.json %q must be an array of matcher groups", eventName))
			continue
		}
		for i, groupRaw := range groups {
			group, ok := groupRaw.(map[string]any)
			if !ok {
				findings = append(findings, fmt.Sprintf("hooks.json %s[%d] must be an object with a \"hooks\" array", eventName, i))
				continue
			}
			// "matcher" is optional; when present it must be a string (a regex).
			if matcherRaw, present := group["matcher"]; present {
				if _, isString := matcherRaw.(string); !isString {
					findings = append(findings, fmt.Sprintf("hooks.json %s[%d].matcher must be a string", eventName, i))
				}
			}
			handlersRaw, ok := group["hooks"]
			if !ok {
				findings = append(findings, fmt.Sprintf("hooks.json %s[%d] is missing its \"hooks\" array", eventName, i))
				continue
			}
			handlers, ok := handlersRaw.([]any)
			if !ok {
				findings = append(findings, fmt.Sprintf("hooks.json %s[%d].hooks must be an array", eventName, i))
				continue
			}
			for j, handlerRaw := range handlers {
				handler, ok := handlerRaw.(map[string]any)
				if !ok {
					findings = append(findings, fmt.Sprintf("hooks.json %s[%d].hooks[%d] must be an object", eventName, i, j))
					continue
				}
				typeVal, hasType := handler["type"].(string)
				if !hasType || typeVal != "command" {
					findings = append(findings, fmt.Sprintf(`hooks.json %s[%d].hooks[%d] is missing "type": "command"`, eventName, i, j))
					continue
				}
				cmdRaw, hasCmd := handler["command"]
				if !hasCmd {
					findings = append(findings, fmt.Sprintf(`hooks.json %s[%d].hooks[%d] is missing "command"`, eventName, i, j))
					continue
				}
				cmdVal, isString := cmdRaw.(string)
				if !isString {
					kind := fmt.Sprintf("%T", cmdRaw)
					if _, isArr := cmdRaw.([]any); isArr {
						kind = "array"
					}
					findings = append(findings, fmt.Sprintf(`hooks.json %s[%d].hooks[%d] "command" must be a string (got %s)`, eventName, i, j, kind))
					continue
				}
				if cmdVal == "" {
					findings = append(findings, fmt.Sprintf(`hooks.json %s[%d].hooks[%d] "command" must not be empty`, eventName, i, j))
					continue
				}
				if re, shipped := dispatchEventArgRes[eventName]; shipped && re.MatchString(cmdVal) {
					dispatcherRoutedByEvent[eventName] = true
				}
				for _, name := range hookScriptBasenameRe.FindAllString(cmdVal, -1) {
					if name == "ralph-dispatch.sh" {
						continue
					}
					findings = append(findings, fmt.Sprintf(
						"hooks.json %s[%d].hooks[%d] \"command\" references %q directly instead of routing through ralph-dispatch.sh",
						eventName, i, j, name))
				}
			}
		}
	}

	for _, eventName := range codexShippedHookEvents {
		if !dispatcherRoutedByEvent[eventName] {
			findings = append(findings, fmt.Sprintf("hooks.json %s has no handler routed through ralph-dispatch.sh with the matching event argument", eventName))
		}
	}

	return findings
}

func checkHooks(targetDir string) checkResult {
	r := checkResult{Name: "Hooks integrity"}
	settingsPath := filepath.Join(targetDir, ".claude", "settings.json")
	data, err := os.ReadFile(settingsPath)
	if err != nil {
		r.Status = "warn"
		r.Detail = "settings.json not found"
		return r
	}

	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		r.Status = "fail"
		r.Detail = "invalid settings.json"
		return r
	}

	hooks, ok := settings["hooks"]
	if !ok {
		r.Status = "warn"
		r.Detail = "no hooks configured"
		return r
	}

	// Check that hook script files exist.
	hooksMap, ok := hooks.(map[string]any)
	if !ok {
		r.Status = "pass"
		return r
	}

	missing := 0
	for _, eventHooks := range hooksMap {
		eventList, ok := eventHooks.([]any)
		if !ok {
			continue
		}
		for _, eh := range eventList {
			ehMap, ok := eh.(map[string]any)
			if !ok {
				continue
			}
			hooksList, ok := ehMap["hooks"].([]any)
			if !ok {
				continue
			}
			for _, h := range hooksList {
				hMap, ok := h.(map[string]any)
				if !ok {
					continue
				}
				cmd, ok := hMap["command"].(string)
				if !ok {
					continue
				}
				// The command may carry arguments (e.g. "./path/to/script.sh
				// EventName"); only the first whitespace-separated token is
				// the executable, so stat that instead of the full string.
				fields := strings.Fields(cmd)
				if len(fields) == 0 {
					continue
				}
				exe := fields[0]
				if _, err := os.Stat(filepath.Join(targetDir, exe)); errors.Is(err, fs.ErrNotExist) {
					missing++
				}
			}
		}
	}

	if missing > 0 {
		r.Status = "fail"
		r.Detail = fmt.Sprintf("%d hook script(s) missing", missing)
	} else {
		r.Status = "pass"
	}
	return r
}

func checkManifestVersion(targetDir string) checkResult {
	r := checkResult{Name: "Manifest version"}
	manifestPath := filepath.Join(targetDir, ".ralph", "manifest.toml")
	m, err := scaffold.ReadManifest(manifestPath)
	if err != nil {
		r.Status = "warn"
		r.Detail = "no manifest found"
		return r
	}

	if m.Meta.Version == Version {
		r.Status = "pass"
		r.Detail = m.Meta.Version
	} else {
		r.Status = "warn"
		r.Detail = fmt.Sprintf("manifest %s ≠ CLI %s — run 'ralph upgrade'", m.Meta.Version, Version)
	}
	return r
}

// checkInstalledPacks checks packs that are actually installed in the project
// (detected from manifest), not just what's available in embedded templates.
func checkInstalledPacks(targetDir string) []checkResult {
	manifestPath := filepath.Join(targetDir, ".ralph", "manifest.toml")
	m, err := scaffold.ReadManifest(manifestPath)
	if err != nil {
		// No manifest — fall back to checking embedded packs.
		return checkEmbeddedPacks()
	}

	// Use Meta.Packs as the authoritative installed-pack list.
	// `ralph init` (init.go), `ralph pack add` (pack.go), and `ralph pack
	// remove` (pack_remove.go) maintain this field, so it reliably reflects
	// which packs are installed.
	// The previous approach walked PackFS and probed m.Files[pack-root-relative
	// path], but manifest keys are namespaced (e.g. "packs/languages/golang/…"),
	// so the lookup always missed and reported "none installed".
	if len(m.Meta.Packs) == 0 {
		return []checkResult{{Name: "Language packs", Status: "pass", Detail: "none installed"}}
	}

	var results []checkResult
	for _, p := range m.Meta.Packs {
		r := checkResult{Name: fmt.Sprintf("Pack: %s", p)}
		// verify.sh lives under packs/languages/<lang>/verify.sh on disk.
		// The previous code probed filepath.Join(targetDir, "verify.sh") (project
		// root), which always produced a misleading "not found on disk" warning.
		verifyPath := filepath.Join(targetDir, packRelDir(p), "verify.sh")
		packFS, pErr := scaffold.PackFS(p)
		if pErr != nil {
			r.Status = "warn"
			r.Detail = "pack not found in templates"
			results = append(results, r)
			continue
		}
		if _, fErr := packFS.Open("verify.sh"); fErr != nil {
			r.Status = "warn"
			r.Detail = "verify.sh missing in template"
		} else if _, sErr := os.Stat(verifyPath); errors.Is(sErr, fs.ErrNotExist) {
			r.Status = "warn"
			r.Detail = fmt.Sprintf("verify.sh not found on disk: %s", verifyPath)
		} else {
			r.Status = "pass"
		}
		results = append(results, r)
	}
	return results
}

// checkEmbeddedPacks is the fallback when no manifest exists.
func checkEmbeddedPacks() []checkResult {
	packs, err := scaffold.AvailablePacks()
	if err != nil {
		return []checkResult{{Name: "Language packs", Status: "warn", Detail: "could not list packs"}}
	}

	var results []checkResult
	for _, p := range packs {
		r := checkResult{Name: fmt.Sprintf("Pack: %s", p)}
		packFS, pErr := scaffold.PackFS(p)
		if pErr != nil {
			r.Status = "warn"
			r.Detail = "pack not found"
			results = append(results, r)
			continue
		}
		if _, fErr := packFS.Open("verify.sh"); fErr != nil {
			r.Status = "warn"
			r.Detail = "verify.sh missing"
		} else {
			r.Status = "pass"
		}
		results = append(results, r)
	}
	return results
}

func checkGo(cfg config.Config) checkResult {
	r := checkResult{Name: "Go"}
	_, err := exec.LookPath("go")
	if err != nil {
		if cfg.Doctor.RequireGo {
			r.Status = "fail"
			r.Detail = "go not found in PATH"
		} else {
			r.Status = "pass"
			r.Detail = "not required"
		}
	} else {
		r.Status = "pass"
	}
	return r
}

// checkHerdrAvailable reports whether the herdr CLI (org runtime seat driver)
// is on PATH. Absence is reported as "warn" so that an operator notices it
// before `ralph org` needs herdr, never as "fail": org runtime is purely
// additive (AC-9), and a project that never runs `ralph org` has no reason to
// install herdr. A warn, like an info, never changes runDoctorOpts' exit code
// (countFailed counts only "fail").
func checkHerdrAvailable() checkResult {
	r := checkResult{Name: "herdr"}
	if err := driver.HerdrAvailable(); err != nil {
		r.Status = "warn"
		r.Detail = "herdr not installed — org runtime seats unavailable (the standard flow is unaffected)"
		return r
	}
	r.Status = "pass"
	r.Detail = "available"
	return r
}

// agmsgTestedVersion is the agmsg script interface version this adapter
// (internal/org/driver/agmsg.go) was verified against. A different VERSION
// found at runtime is surfaced as an informational note only -- doctor never
// fails or warns on a version mismatch, since the script interface's actual
// stability is unknown for versions ralph hasn't been tested against.
const agmsgTestedVersion = "1.1.13"

// checkAgmsgAvailable is checkHerdrAvailable's counterpart for the agmsg
// script collection. Unlike herdr, agmsg is NOT a single binary on PATH --
// home is the resolved agmsg home directory (driver.ResolveAgmsgHome), and
// availability is decided by the presence of home's scripts/send.sh.
// Absence is a "warn" for the same reason as herdr's; a VERSION other than
// agmsgTestedVersion stays an "info" (see agmsgTestedVersion).
// checkAgmsgAvailable's Detail always names home explicitly (both the
// not-installed and available branches) -- tech-debt fix: this check used
// to discard driver.AgmsgAvailable's resolved home in favor of a fixed
// string, so a misconfigured `agmsg_home` gave no clue which directory
// doctor actually checked
// (docs/tech-debt/README.md, "checkAgmsgAvailable discards the resolved
// agmsg home from driver.AgmsgAvailable's error").
func checkAgmsgAvailable(home string) checkResult {
	r := checkResult{Name: "agmsg"}
	if err := driver.AgmsgAvailable(home); err != nil {
		r.Status = "warn"
		r.Detail = fmt.Sprintf("agmsg not installed at %s — org runtime seats unavailable (the standard flow is unaffected)", home)
		return r
	}
	r.Status = "pass"
	r.Detail = fmt.Sprintf("available at %s", home)
	version, err := driver.AgmsgVersion(home)
	if err != nil {
		return r
	}
	r.Detail = fmt.Sprintf("available at %s (version %s)", home, version)
	if version != agmsgTestedVersion {
		r.Status = "info"
		r.Detail = fmt.Sprintf("available at %s (version %s; tested against %s — behavior differences are possible)",
			home, version, agmsgTestedVersion)
	}
	return r
}

// legacyAgmsgHomeEnv is the variable that named the agmsg home before
// [org].agmsg_home and ralph.local.toml took its place (plan
// 2026-10-29-local-config-org, D8). ralph no longer reads it for the agmsg
// home; checkRetiredEnv is the only reader, and only to say so.
const legacyAgmsgHomeEnv = "RALPH_ORG_AGMSG_HOME"

// retiredEnv is an environment variable ralph no longer reads, with what
// `ralph doctor` says about it while it is still set (checkRetiredEnv).
type retiredEnv struct {
	name string
	// effect follows "but ralph no longer reads it" in the warn: what the
	// variable still does, or until when something still reads it, if
	// anything ("" for nothing).
	effect string
	// instead says where the value goes now.
	instead string
}

// retiredEnvs are the variables checkRetiredEnv warns about, in the order
// of doctor's lines: RALPH_ORG_AGMSG_HOME (plan 2026-10-29-local-config-org,
// D8), RALPH_ORG_STATE_DIR (plan 2026-10-30-org-state-dir-local, D5), the
// four the standard flow's skills read before [standard] and [reviewer] took
// their place (plan 2026-10-30-standard-flow-config, D7), and the five the
// project's scripts read before the local-only keys of [plan_visual],
// [standard], and [verify] took their place (plan
// 2026-10-30-script-local-config, D6). The two org directories take an
// absolute path or one that starts with "~/" (the only forms config.Load and
// config.LocalOrgStateDir accept there), so their lines name those forms;
// the standard-flow and script lines name none, since config.Load names the
// key when its value does not fit, except that the scan skip's says to write
// true only for the value 1, the only one its variable skipped the scan for,
// and nothing for any other (self-review L3 of plan
// 2026-10-30-script-local-config: written as it was, 0 or "yes" makes
// config.Load refuse the file, and true turns on a skip the variable never
// made).
var retiredEnvs = []retiredEnv{
	{name: legacyAgmsgHomeEnv,
		instead: "write the value in [org].agmsg_home of " + config.LocalConfigFileName +
			" (next to ralph.toml in the main worktree root, ignored by git), as an absolute path or one that starts with ~/"},
	{name: retiredOrgStateDirEnv,
		effect: ", and while " + retiredOrgStateDirRefusalCondition + ", the org verbs that change the ledger are refused",
		instead: "write the value in [org].state_dir of " + config.LocalConfigFileName +
			" (next to ralph.toml in the main worktree root, ignored by git), as an absolute path or one that starts with ~/, or pass --state-dir"},
	retiredSettingEnv("RALPH_STANDARD_MAX_PIPELINE_CYCLES", "[standard].max_pipeline_cycles",
		", or, to raise the cap of one task only, have /cross-review write cap in that task's "+
			".harness/state/standard-pipeline/cycle-count.json when it reaches the cap"),
	retiredSettingEnv("RALPH_CLAUDE_REVIEWER_MODEL", "[reviewer].claude_model", ""),
	retiredSettingEnv("RALPH_CODEX_REVIEWER_MODEL", "[reviewer].codex_model", ""),
	retiredSettingEnv("RALPH_CODEX_REASONING_EFFORT", "[reviewer].codex_effort", ""),
	retiredScriptEnv("RALPH_PLAN_VISUAL_BROWSER", "[plan_visual].browser", "plan-visual.sh", ""),
	retiredScriptEnv("RALPH_PLAN_VISUAL_OPENER", "[plan_visual].opener", "plan-visual.sh", ""),
	retiredScriptEnv("RALPH_XREVIEW_BASE", "[standard].base_branch", "xreview-helpers.sh", ""),
	retiredScriptEnv("RALPH_VERIFY_BASE", "[verify].base", "detect-changed-languages.sh", ""),
	retiredScriptEnv("RALPH_VERIFY_SKIP_BRANCH_SECRET_SCAN", "[verify].skip_branch_secret_scan", "run-verify.sh",
		", as true only if it is 1; any other value did not skip the scan, so write nothing (the key takes only true or false)"),
}

// retiredSettingEffect is the effect of the four standard-flow variables.
// The binary never read them; the project's skills and
// scripts/ralph-config.sh did, and the copies of a project not upgraded yet
// still do, falling back to their own defaults, not [reviewer], once the
// variable is unset (self-review L1 of plan
// 2026-10-30-standard-flow-config).
const retiredSettingEffect = ", once `ralph upgrade` has replaced the project's skills and scripts/ralph-config.sh, which read it until then"

// retiredSettingEnv is the retiredEnvs row of a variable whose value now
// goes in key of ralph.toml, or of ralph.local.toml for one machine; more
// follows that in the warn ("" for nothing).
func retiredSettingEnv(name, key, more string) retiredEnv {
	return retiredEnv{name: name, effect: retiredSettingEffect,
		instead: "write the value in " + key + " of ralph.toml, or of " + config.LocalConfigFileName +
			" (next to ralph.toml in the main worktree root, ignored by git) for this machine only" + more}
}

// retiredScriptEnv is the retiredEnvs row of a variable that the project's
// scripts/<script> read before key of ralph.local.toml took its place. The
// binary never read it; the copy of a project not upgraded yet still does,
// and the new one reads key with ralph_setting of scripts/ralph-config.sh,
// so the effect names both scripts. key is local-only
// (config.LocalOnlyKeys: Load refuses a ralph.toml that sets it), so the
// row names ralph.local.toml only; more follows that in the warn ("" for
// nothing).
func retiredScriptEnv(name, key, script, more string) retiredEnv {
	return retiredEnv{name: name,
		effect: ", once `ralph upgrade` has replaced the project's scripts/ralph-config.sh and scripts/" + script +
			", which reads it until then",
		instead: "write the value in " + key + " of " + config.LocalConfigFileName +
			" (next to ralph.toml in the main worktree root, ignored by git)" + more}
}

// checkRetiredEnv is `ralph doctor`'s migration hint for the retiredEnvs,
// read with getenv (os.Getenv in doctor): one warn for each variable set to
// a non-empty value, which names the value, says that ralph no longer reads
// it, and says where the value goes now; nothing for one that is empty or
// unset. Without the hint, a user who set RALPH_ORG_AGMSG_HOME would see
// the seats reach another agmsg with no word why, one who set
// RALPH_ORG_STATE_DIR would see another ledger, one who set a
// standard-flow variable would see the skills use the [standard] or
// [reviewer] value instead, and one who set a script variable would see the
// scripts use the ralph.local.toml value or the default instead. It never
// fails: none of the variables changes a value ralph uses.
func checkRetiredEnv(getenv func(string) string) []checkResult {
	var results []checkResult
	for _, v := range retiredEnvs {
		value := getenv(v.name)
		if value == "" {
			continue
		}
		results = append(results, checkResult{
			Name:   v.name,
			Status: "warn",
			Detail: fmt.Sprintf("set to %q, but ralph no longer reads it%s; %s, and unset %s", value, v.effect, v.instead, v.name),
		})
	}
	return results
}

// checkOrgEnvelope summarizes the loaded [org] envelope as an informational
// line: org.EnvelopeSummary, the same one line a leader's role prompt gets
// as {{ENVELOPE}} (each role's driver and model from [org.role_models],
// sorted by role, max_seats, and the permission default; plan
// 2026-11-05-org-role-models, spec FR-7). It never re-loads config — the
// caller already resolved cfg via config.Load, and a load/parse failure is
// already surfaced by the pre-existing "ralph.toml" check in runDoctorOpts,
// so this check does not duplicate that reporting.
func checkOrgEnvelope(cfg config.Config) checkResult {
	return checkResult{
		Name:   "Org envelope",
		Status: "info",
		Detail: org.EnvelopeSummary(cfg.Org),
	}
}

// checkOrgRetiredRoleKeys warns when [org.role_models] or
// [org.permissions.roles] still carries a renamed role's old name
// (org.RetiredRoleConfigKeys), naming each key and what to rename it to.
// Spawn refuses such a config -- a driver, model, or permission mode set
// under the old key would otherwise be silently ignored -- while status /
// stop / disband keep working, so this is a warning, not a failure. Like
// checkOrgEnvelope it reads the already-loaded cfg and never re-loads
// config. [org.roles] is checkOrgLegacyModelKeys' business: ralph no longer
// reads it under any role name.
func checkOrgRetiredRoleKeys(cfg config.Config) checkResult {
	r := checkResult{Name: "Org retired role keys", Status: "pass"}
	keys := org.RetiredRoleConfigKeys(cfg.Org)
	if len(keys) == 0 {
		return r
	}
	parts := make([]string, len(keys))
	for i, k := range keys {
		parts[i] = fmt.Sprintf("%s -> rename to %s", k.Key, k.RenameTo)
	}
	r.Status = "warn"
	r.Detail = "ralph.toml uses a renamed role's old name as a key, which is no longer read; " +
		"`ralph org spawn` refuses until it is renamed: " + strings.Join(parts, "; ")
	return r
}

// orgLegacyModelKeysCheckName and orgRoleModelDriversCheckName name the
// lines of checkOrgLegacyModelKeys and checkOrgRoleModelDrivers.
const (
	orgLegacyModelKeysCheckName  = "Org legacy model keys"
	orgRoleModelDriversCheckName = "Org role model drivers"
)

// checkOrgLegacyModelKeys warns about each key of the [org] envelope that
// ralph no longer reads and a file still sets: one warn per record of
// cfg.Org.LegacyModelKeys, which config.Load fills in the order it read the
// files (ralph.toml, then ralph.local.toml), naming the file and the key
// (plan 2026-11-05-org-role-models, D1; spec FR-6, FR-7).
// [org].model_pool changes nothing, so its warn says to remove it.
// [org.roles] no longer restricts a role's models, and spawn, start, and
// director start refuse while it is set (org.LegacyRolesErr), so its warn
// says both. With no record the check is one pass line, like
// checkOrgRetiredRoleKeys. It never fails: config.Load accepts such a file,
// and status, stop, and disband keep working.
func checkOrgLegacyModelKeys(cfg config.Config) []checkResult {
	if len(cfg.Org.LegacyModelKeys) == 0 {
		return []checkResult{{Name: orgLegacyModelKeysCheckName, Status: "pass"}}
	}
	results := make([]checkResult, 0, len(cfg.Org.LegacyModelKeys))
	for _, k := range cfg.Org.LegacyModelKeys {
		var detail string
		switch k.Key {
		case config.OrgLegacyModelPoolKey:
			detail = fmt.Sprintf("%s sets %s, which ralph no longer reads: [org.role_models] sets each role's driver and model; remove it",
				k.Path, k.Key)
		case config.OrgLegacyRolesKey:
			detail = fmt.Sprintf("%s sets %s, which ralph no longer reads and which no longer restricts a role's models; "+
				"`ralph org spawn`, `ralph org start`, and `ralph org director start` refuse while it is set: "+
				"remove it, or move each role's driver and model to [org.role_models]", k.Path, k.Key)
		default:
			detail = fmt.Sprintf("%s sets %s, which ralph no longer reads; remove it", k.Path, k.Key)
		}
		results = append(results, checkResult{Name: orgLegacyModelKeysCheckName, Status: "warn", Detail: detail})
	}
	return results
}

// checkOrgRoleModelDrivers warns about each [org.role_models] entry whose
// driver is not in [org].driver_pool: one warn per role, sorted by role,
// naming the role, its driver, and driver_pool (plan
// 2026-11-05-org-role-models, D9; spec FR-5, FR-7). config.Load does not
// check this, since which config's values a verb uses is decided after
// loading; a launch of such a role that takes the driver from the entry is
// refused naming the entry by Spawn (org.ValidateSpawnEnvelope) for a seat
// and by checkDirectorStart for a headless director. With no such entry the
// check is one pass line.
func checkOrgRoleModelDrivers(cfg config.Config) []checkResult {
	var results []checkResult
	for _, role := range slices.Sorted(maps.Keys(cfg.Org.RoleModels)) {
		entry := cfg.Org.RoleModels[role]
		if slices.Contains(cfg.Org.DriverPool, entry.Driver) {
			continue
		}
		results = append(results, checkResult{
			Name:   orgRoleModelDriversCheckName,
			Status: "warn",
			Detail: fmt.Sprintf("[org.role_models].%s runs on driver %q, which is not in [org].driver_pool %v, "+
				"so launching role %q without --driver and --model is refused: "+
				"add %s to driver_pool, change the entry, or pass both --driver and --model",
				role, entry.Driver, cfg.Org.DriverPool, role, entry.Driver),
		})
	}
	if len(results) == 0 {
		return []checkResult{{Name: orgRoleModelDriversCheckName, Status: "pass"}}
	}
	return results
}

// checkOrgModelProbes runs driver.ProbeModel for each distinct driver and
// model of [org.role_models] (spec FR-7), sorted by driver and then by
// model, and grouped by driver so a single missing CLI produces one skip
// line instead of one per model. A model of "" is probed without --model,
// the way a seat of that entry is launched. Each probe is bounded by a 30s
// context so a hung CLI cannot wedge `ralph doctor --probe-models`.
//
// codex `--model` support on `codex exec` is best-effort upstream (see
// driver.ProbeModel), so a codex probe failure is reported as "warn" with an
// explicit "advisory" label rather than being treated as a hard rejection.
func checkOrgModelProbes(cfg config.Config, runner driver.Runner) []checkResult {
	var results []checkResult

	byDriver := make(map[string][]string)
	for _, entry := range cfg.Org.RoleModels {
		if !slices.Contains(byDriver[entry.Driver], entry.Model) {
			byDriver[entry.Driver] = append(byDriver[entry.Driver], entry.Model)
		}
	}

	for _, drv := range slices.Sorted(maps.Keys(byDriver)) {
		models := byDriver[drv]
		slices.Sort(models)
		if _, err := exec.LookPath(drv); err != nil {
			results = append(results, checkResult{
				Name:   fmt.Sprintf("Org model probe (%s)", drv),
				Status: "info",
				Detail: fmt.Sprintf("%s not installed — skipping %d model probe(s)", drv, len(models)),
			})
			continue
		}
		for _, model := range models {
			results = append(results, probeOrgModel(runner, drv, model))
		}
	}
	return results
}

// probeOrgModel runs a single ProbeModel call under a bounded timeout and
// translates the result into a checkResult, whose name shows a model of ""
// as org.CLIDefaultModelText.
func probeOrgModel(runner driver.Runner, drv, model string) checkResult {
	r := checkResult{Name: fmt.Sprintf("Org model probe (%s/%s)", drv, org.ModelOrCLIDefault(model))}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := driver.ProbeModel(ctx, runner, drv, model); err != nil {
		r.Status = "warn"
		if drv == "codex" {
			r.Detail = fmt.Sprintf("advisory: codex --model support on exec is best-effort upstream; probe failed: %v", err)
		} else {
			r.Detail = fmt.Sprintf("probe failed: %v", err)
		}
		return r
	}
	r.Status = "pass"
	return r
}

// --- FR-9 scaffold integrity (docs/specs/2026-08-17-overlay-scaffold-v2.md,
// FR-9; Phase 5 plan Scope item 3) ---
//
// scaffoldViolationStatus maps a boolean violation outcome to the checkResult
// status every FR-9 sub-check below uses: a clean check is always "pass"; a
// violation is "fail" under --strict (elevates doctor's exit code) and
// "warn" otherwise (findings still print, exit code untouched) — this is
// the single place that encodes the --strict elevation boundary so it can
// never drift between the five sub-checks.
func scaffoldViolationStatus(violated, strict bool) string {
	switch {
	case !violated:
		return "pass"
	case strict:
		return "fail"
	default:
		return "warn"
	}
}

// checkScaffoldIntegrity runs the FR-9 scaffold-integrity checks: (a) core
// file hashes vs the embedded templates (fork paths excluded),
// (b) managed-block marker/content health, (c) settings.json ralph-owned
// key sync, (d) absence of unresolved conflict markers in tracked files, and
// (e) manifest/disk consistency.
//
// Two short-circuits keep this additive over pre-FR-9 doctor behavior:
//   - No manifest at all (not a ralph project — os.IsNotExist) returns nil:
//     zero results, so non-project directories are unaffected.
//   - A legacy (pre-v2) manifest returns exactly one "info"-status result
//     advising `ralph upgrade`. This is deliberately never a --strict
//     failure: a legacy layout is not itself a violation of the v2
//     ownership contracts FR-9 checks against (the same distinction
//     eject/adopt/pack add draw via requireV2ManifestForOwnership's
//     errLegacyLayoutFailClosed) — it just means FR-9's checks do not apply
//     yet.
//
// A manifest that exists but fails to parse (corrupt TOML, truncated
// write) is neither of the above: it is a strict-eligible violation in its
// own right, reported via scaffoldViolationStatus like every other FR-9
// sub-check below. Folding this case into the "no manifest" nil-return (as
// an earlier version of this function did, reasoning that the pre-existing
// "Manifest version" check already surfaces it) made --strict fail open
// exactly when the manifest is least trustworthy: that check reports
// "warn" with the misleading detail "no manifest found" and never affects
// doctor's exit code, so a corrupted manifest silently disabled every one
// of FR-9's five checks under --strict.
func checkScaffoldIntegrity(targetDir string, strict bool) []checkResult {
	manifestPath := filepath.Join(targetDir, ".ralph", "manifest.toml")
	manifest, err := scaffold.ReadManifest(manifestPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return []checkResult{{
			Name:   "Scaffold integrity",
			Status: scaffoldViolationStatus(true, strict),
			Detail: fmt.Sprintf(".ralph/manifest.toml exists but could not be read: %v", err),
		}}
	}
	if manifest.Meta.Layout != scaffold.LayoutV2 {
		return []checkResult{{
			Name:   "Scaffold integrity",
			Status: "info",
			Detail: "legacy (pre-v2) manifest layout; run `ralph upgrade` to migrate before FR-9 scaffold checks apply",
		}}
	}

	// A filepath.Abs failure (only possible when os.Getwd itself fails) is
	// the same class of meta-failure as the corrupt-manifest and
	// ownership-planning-error cases above: every one of FR-9's five
	// sub-checks needs absDir, so this is verification-impossible, not a
	// reason to fail open (class-closing audit, cycle 2,
	// docs/reports/cross-review-triage-overlay-scaffold-v2-p5.md).
	absDir, err := filepath.Abs(targetDir)
	if err != nil {
		return []checkResult{{
			Name:   "Scaffold integrity",
			Status: scaffoldViolationStatus(true, strict),
			Detail: fmt.Sprintf("resolving target dir: %v", err),
		}}
	}

	// resolveOwnershipPlan (adopt.go) runs the exact same read-only
	// PlanCoreReplaceDesired classification `ralph upgrade`/eject/adopt use,
	// so FR-9's notion of "drift"/"fork" can never drift out of sync with
	// those commands. Warnings buildDesiredStateV2 may emit (e.g. an
	// unavailable pack) are discarded here — doctor's own checks below
	// report their own findings at the right granularity instead.
	// A planning-error here (e.g. a tracked core path replaced by a
	// directory, so PlanCoreReplaceDesired's disk read fails with "is a
	// directory") is a strict-eligible violation in its own right, reported
	// via scaffoldViolationStatus like every other FR-9 sub-check below —
	// the scaffold cannot even be classified, which is the worst case FR-9
	// is meant to catch, not a reason to fail open. This mirrors the
	// corrupt-manifest handling above (M2). Contrast with status.go's own
	// resolveOwnershipPlan call (buildScaffoldStatus, M7): that caller
	// degrades gracefully and keeps rendering the rest of `ralph status`
	// because status is a best-effort report, whereas `doctor --strict` is a
	// gate — the same failure means two different things depending on which
	// command hit it (AR#1, cycle 1,
	// docs/reports/cross-review-triage-overlay-scaffold-v2-p5.md).
	desired, plan, err := resolveOwnershipPlan(absDir, manifest, io.Discard)
	if err != nil {
		return []checkResult{{
			Name:   "Scaffold integrity",
			Status: scaffoldViolationStatus(true, strict),
			Detail: fmt.Sprintf("computing ownership plan: %v", err),
		}}
	}

	return []checkResult{
		checkScaffoldCoreHashes(plan, strict),
		checkManagedBlocks(absDir, desired, strict),
		checkSettingsOwnedKeys(absDir, desired, strict),
		checkConflictMarkers(absDir, manifest, strict),
		checkManifestConsistency(absDir, manifest, strict),
	}
}

// checkScaffoldCoreHashes is FR-9(a): every core-owned path's disk content
// must match the embedded template it was generated from, with fork paths
// excluded. plan.Drift is exactly this population — PlanCoreReplaceDesired
// (internal/upgrade/replaceplan.go) only ever puts a path in Drift when its
// disk content diverges from both the manifest-recorded hash and the
// current template hash with no fork record to explain the divergence; a
// forked path is classified into plan.Advisories instead (see
// driftPathSet's doc comment, adopt.go), so fork content is never flagged
// here — matching FR-9(a)'s "fork 除く". plan.Drift also carries untracked
// collisions (no manifest entry), annotated separately below.
//
// A pending-but-expected update (unmodified core file, template changed
// upstream — plan.Ops OpUpdate) is not a violation: disk still matches its
// manifest-recorded hash exactly, so there is nothing unresolved, only a
// `ralph upgrade` waiting to be run.
func checkScaffoldCoreHashes(plan upgrade.ReplacePlan, strict bool) checkResult {
	r := checkResult{Name: "Scaffold: core file hashes"}
	violated := len(plan.Drift) > 0
	r.Status = scaffoldViolationStatus(violated, strict)
	if !violated {
		return r
	}
	paths := make([]string, 0, len(plan.Drift))
	hasUntracked := false
	for _, d := range plan.Drift {
		// plan.Drift can include genuinely untracked paths (no manifest
		// entry — classifyUntracked's core branch); eject/adopt reject
		// those, so the guidance must distinguish them the same way the
		// upgrade-side writeDriftGuidanceV2 does (C4-M1, self-review
		// cycle 4, extending AR#1, cycle 3).
		if d.RecordedHash == "" {
			hasUntracked = true
			paths = append(paths, d.Path+" (untracked)")
			continue
		}
		paths = append(paths, d.Path)
	}
	sort.Strings(paths)
	detail := fmt.Sprintf(
		"%d core path(s) diverge from both the recorded and current template hash with no fork record (unresolved drift): %s — resolve with `ralph eject` (keep the change) or `ralph adopt` (discard it)",
		len(paths), strings.Join(paths, ", "))
	if hasUntracked {
		detail += "; paths marked (untracked) have no manifest entry — eject/adopt reject them, move the local file aside (or merge manually) and re-run `ralph upgrade` instead"
	}
	r.Detail = detail
	return r
}

// checkManagedBlocks is FR-9(b): each managed-block surface (AGENTS.md,
// .gitignore) must have well-formed BEGIN/END markers whose interior
// already equals the expected managed content. applyBlockUpdatesV2 (write
// mode is upgrade's; false here) is the exact same computation `ralph
// upgrade` and its --dry-run preview use, so "healthy" here means
// byte-identical to what the block engine would compute — a surface whose
// current content is up to date is upgrade.BlockUnchanged (blockUpdateOutcome.ok==true);
// anything else (a pending BlockUpdated/BlockAppended change, a
// BlockMalformed marker pair, a missing/symlinked/non-regular surface file)
// is a violation.
//
// Unlike checkScaffoldCoreHashes's FR-9(a), which deliberately tolerates a
// pending-but-not-yet-applied template update, this check has no such
// tolerance: a pending BlockUpdated/BlockAppended change against the
// current binary's embedded template IS flagged here. This asymmetry
// between (a) and (b) is intentional (see the --strict flag help and
// checkScaffoldCoreHashes's doc comment) — run `ralph upgrade` before
// `doctor --strict` right after upgrading the ralph binary itself, so a
// version-skew pending update does not read as scaffold damage.
//
// An applyBlockUpdatesV2 error itself (e.g. os.Lstat failing on a block
// surface with something other than ErrNotExist — a permission error, a
// non-directory path component) is a strict-eligible violation in its own
// right, not a warn-and-move-on: FR-9(b) cannot be verified at all when the
// block-outcome computation itself fails, which is the same
// verification-impossible class as the corrupt-manifest and
// ownership-planning-error meta-failures above (AR#2, cycle 2,
// docs/reports/cross-review-triage-overlay-scaffold-v2-p5.md).
func checkManagedBlocks(absDir string, desired map[string][]byte, strict bool) checkResult {
	r := checkResult{Name: "Scaffold: managed blocks"}
	outcomes, notes, err := applyBlockUpdatesV2(absDir, desired, io.Discard, false)
	if err != nil {
		r.Status = scaffoldViolationStatus(true, strict)
		r.Detail = fmt.Sprintf("computing managed block outcomes: %v", err)
		return r
	}

	var offenders []string
	for _, bs := range blockSurfaces {
		oc, ok := outcomes[bs.path]
		if !ok || !oc.ok || oc.outcome != upgrade.BlockUnchanged {
			offenders = append(offenders, bs.path)
		}
	}

	violated := len(offenders) > 0
	r.Status = scaffoldViolationStatus(violated, strict)
	if !violated {
		return r
	}
	detail := fmt.Sprintf("%d block surface(s) unhealthy: %s", len(offenders), strings.Join(offenders, ", "))
	if len(notes) > 0 {
		detail += " — " + strings.Join(notes, "; ")
	}
	r.Detail = detail
	return r
}

// checkSettingsOwnedKeys is FR-9(c): .claude/settings.json's ralph-owned
// keys (upgrade.OwnedSettingsPaths: env, permissions.allow,
// permissions.deny, hooks) must be in sync with the current template.
//
// Source of truth: the exact 3-way merge `ralph upgrade` performs —
// upgrade.MergeOwnedSettings(current disk content, oldOwned snapshot,
// newOwned template) — rather than a second, parallel definition of "owned
// key present". oldOwned is the settings snapshot
// (.ralph/core/settings.ralph.json, upgrade.LoadSettingsSnapshot), falling
// back to "{}" when absent (pre-Phase-3 init, mirroring runUpgradeV2's own
// fallback); newOwned is desired[v2SettingsPath], the current embedded
// template. mergeResult.Changed==true means the merge would rewrite
// settings.json — an owned key is missing, stale (ralph-owned in oldOwned
// but dropped from newOwned, so it should have been pruned), or otherwise
// out of sync — which is exactly FR-9(c)'s "所有キーの健在" violated. A
// key present with extra user-added entries is never flagged: those are
// preserved untouched by the merge (Changed stays false for them).
//
// Like checkManagedBlocks (FR-9(b)) and unlike checkScaffoldCoreHashes
// (FR-9(a)), this check compares against the current binary's embedded
// template with no pending-update tolerance — the same intentional
// asymmetry documented on checkManagedBlocks and in the --strict flag
// help.
//
// Every error path below (snapshot read, missing desired-state template,
// disk read, or the merge itself) is a strict-eligible violation, not a
// warn-and-move-on: each one means FR-9(c) cannot be verified at all, the
// same verification-impossible class as checkManagedBlocks' computation
// error and the corrupt-manifest/ownership-planning-error meta-failures in
// checkScaffoldIntegrity above (AR#1 + class-closing audit, cycle 2,
// docs/reports/cross-review-triage-overlay-scaffold-v2-p5.md). Before this
// fix, an invalid-JSON settings.json made MergeOwnedSettings fail, and
// --strict reported a hardcoded "warn" that never flipped doctor's exit
// code — the gate failed open on the exact input FR-9(c) exists to catch.
func checkSettingsOwnedKeys(absDir string, desired map[string][]byte, strict bool) checkResult {
	r := checkResult{Name: "Scaffold: settings.json owned keys"}

	oldOwnedSnapshot, found, err := upgrade.LoadSettingsSnapshot(absDir)
	if err != nil {
		r.Status = scaffoldViolationStatus(true, strict)
		r.Detail = fmt.Sprintf("reading settings snapshot: %v", err)
		return r
	}
	oldOwned := oldOwnedSnapshot
	if !found {
		oldOwned = []byte("{}")
	}

	newOwned, ok := desired[v2SettingsPath]
	if !ok {
		r.Status = scaffoldViolationStatus(true, strict)
		r.Detail = fmt.Sprintf("current templates do not ship %s; cannot verify owned keys", v2SettingsPath)
		return r
	}

	current, err := readFinalDiskContent(absDir, v2SettingsPath)
	if err != nil {
		r.Status = scaffoldViolationStatus(true, strict)
		r.Detail = fmt.Sprintf("reading %s: %v", v2SettingsPath, err)
		return r
	}

	mergeResult, err := upgrade.MergeOwnedSettings(current, oldOwned, newOwned)
	if err != nil {
		r.Status = scaffoldViolationStatus(true, strict)
		r.Detail = fmt.Sprintf("merging %s: %v", v2SettingsPath, err)
		return r
	}

	violated := mergeResult.Changed
	r.Status = scaffoldViolationStatus(violated, strict)
	if !violated {
		return r
	}
	r.Detail = fmt.Sprintf(
		"%s: ralph-owned keys (%s) are out of sync with the current template — run `ralph upgrade` to reconcile",
		v2SettingsPath, strings.Join(upgrade.OwnedSettingsPaths[:], ", "))
	return r
}

// conflictMarkerRe matches a git conflict-marker line: exactly seven
// `<`/`=`/`>` characters, optionally followed by a label (e.g. "<<<<<<<
// HEAD"), matching the same shape git itself writes on an unresolved merge.
var conflictMarkerRe = regexp.MustCompile(`(?m)^(<{7}(\s.*)?|={7}|>{7}(\s.*)?)$`)

// checkConflictMarkers is FR-9(d): no manifest-tracked file may contain an
// unresolved git conflict marker. Every manifest.Files path is scanned
// (including v2 exception faces — a conflict marker is a violation
// regardless of which mechanism owns the surrounding content); a path
// missing from disk is silently skipped here since that is FR-9(e)'s
// (checkManifestConsistency) finding to report, not this check's.
func checkConflictMarkers(absDir string, manifest *scaffold.Manifest, strict bool) checkResult {
	r := checkResult{Name: "Scaffold: conflict markers"}

	paths := make([]string, 0, len(manifest.Files))
	for p := range manifest.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var offenders []string
	var unreadable []string
	for _, p := range paths {
		full := filepath.Join(absDir, filepath.FromSlash(p))
		data, err := os.ReadFile(full)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				// FR-9(e)'s (checkManifestConsistency) finding, not ours.
				continue
			}
			// Exists but cannot be read (e.g. permission denied): the
			// check is impossible to run for this path. Defense in depth:
			// in practice checkScaffoldIntegrity's ownership-planning
			// pass reads most tracked paths first and already fails
			// strict on such an error, but any path the planner did not
			// itself read would otherwise be silently skipped here while
			// FR-9(e)'s os.Stat existence sweep misses it too (fail-open
			// class; cycle-3 warn-path audit alongside AR#1/AR#2, cycle
			// 2, docs/reports/cross-review-triage-overlay-scaffold-v2-p5.md).
			unreadable = append(unreadable, fmt.Sprintf("%s (%v)", p, err))
			continue
		}
		if conflictMarkerRe.Match(data) {
			offenders = append(offenders, p)
		}
	}
	// Both fragments are reported together (no early return): an operator
	// with one unreadable file and one real conflict marker should learn
	// about both in a single run (self-review C3-L5, cycle 3).
	if len(unreadable) > 0 {
		r.Status = scaffoldViolationStatus(true, strict)
		detail := fmt.Sprintf("cannot scan tracked file(s) for conflict markers: %s", strings.Join(unreadable, "; "))
		if len(offenders) > 0 {
			detail += fmt.Sprintf("; conflict markers found in: %s", strings.Join(offenders, ", "))
		}
		r.Detail = detail
		return r
	}

	violated := len(offenders) > 0
	r.Status = scaffoldViolationStatus(violated, strict)
	if !violated {
		return r
	}
	r.Detail = fmt.Sprintf("%d tracked file(s) contain unresolved conflict markers: %s", len(offenders), strings.Join(offenders, ", "))
	return r
}

// checkManifestConsistency is FR-9(e): every manifest-tracked path must
// still exist on disk. Three of v2SkipPaths()'s four exception faces are
// excluded here — settings.json (v2SettingsPath) and the two managed-block
// surfaces (AGENTS.md, .gitignore) — because their presence/health is
// FR-9(b)/(c)'s job (checkManagedBlocks, checkSettingsOwnedKeys), and both
// of those checks are verified to already fail on a missing surface:
// checkManagedBlocks flags it because updateOneBlockV2 returns a zero-value,
// ok=false outcome for a missing block surface, which checkManagedBlocks
// treats as an offender; checkSettingsOwnedKeys flags it because
// readFinalDiskContent returns nil for a missing settings.json,
// MergeOwnedSettings treats that nil/absent current as "{}", and merging
// "{}" against a non-empty owned template (env/permissions/hooks) reports
// Changed=true. Re-checking bare existence for either of these two faces
// here would only duplicate those findings under a different check name.
//
// The settings snapshot (.ralph/core/settings.ralph.json,
// upgrade.SettingsSnapshotRelPath) is a v2SkipPaths() member too, but it is
// deliberately NOT excluded here: checkSettingsOwnedKeys's oldOwned falls
// back to "{}" when upgrade.LoadSettingsSnapshot reports found=false (the
// same non-destructive fallback runUpgradeV2 itself uses for a
// pre-Phase-3-init project that never had a snapshot) — that fallback
// treats a missing snapshot as legitimate "no prior owned state", not a
// violation, so a snapshot deleted out from under a manifest that still
// tracks it passes checkSettingsOwnedKeys silently. Nothing else checks the
// snapshot's existence, so it stays in this sweep (AR#2, cycle 1,
// docs/reports/cross-review-triage-overlay-scaffold-v2-p5.md). Do not widen
// this back to the full v2SkipPaths() set without re-verifying that
// whichever face is added is still guaranteed by its own dedicated check.
//
// Existence-only (not a hash comparison) is deliberate: a fork's disk
// content is expected to diverge from its recorded DiskHash over time as
// the user keeps editing it post-eject, and that is not an integrity
// violation — only a manifest entry with nothing behind it on disk at all
// is.
func checkManifestConsistency(absDir string, manifest *scaffold.Manifest, strict bool) checkResult {
	r := checkResult{Name: "Scaffold: manifest/disk consistency"}
	// Derived from the shared v2 exception-face set minus the settings
	// snapshot: settings.json's existence is guaranteed by FR-9(c) and the
	// block faces' by FR-9(b), but nothing else guarantees the snapshot
	// exists, so it stays in this check's existence sweep (AR#2, cycle 1,
	// docs/reports/cross-review-triage-overlay-scaffold-v2-p5.md;
	// derivation form per self-review C2-L3, cycle 2).
	skip := v2SkipPaths()
	delete(skip, upgrade.SettingsSnapshotRelPath)

	paths := make([]string, 0, len(manifest.Files))
	for p := range manifest.Files {
		paths = append(paths, p)
	}
	sort.Strings(paths)

	var missing []string
	for _, p := range paths {
		if skip[p] {
			continue
		}
		full := filepath.Join(absDir, filepath.FromSlash(p))
		if _, statErr := os.Stat(full); errors.Is(statErr, fs.ErrNotExist) {
			missing = append(missing, p)
		}
	}

	violated := len(missing) > 0
	r.Status = scaffoldViolationStatus(violated, strict)
	if !violated {
		return r
	}
	r.Detail = fmt.Sprintf("%d manifest-tracked path(s) missing from disk: %s", len(missing), strings.Join(missing, ", "))
	return r
}
