package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	toml "github.com/pelletier/go-toml/v2"
)

// Config represents the ralph.toml project configuration.
type Config struct {
	Doctor     DoctorConfig     `toml:"doctor"`
	Standard   StandardConfig   `toml:"standard"`
	Reviewer   ReviewerConfig   `toml:"reviewer"`
	PlanVisual PlanVisualConfig `toml:"plan_visual"`
	Verify     VerifyConfig     `toml:"verify"`
	Org        OrgConfig        `toml:"org"`
}

// DoctorConfig holds doctor check settings.
type DoctorConfig struct {
	RequireClaudeCLI bool `toml:"require_claude_cli"`
	RequireCodexCLI  bool `toml:"require_codex_cli"`
	RequireGo        bool `toml:"require_go"`
}

// StandardConfig holds the `[standard]` table: the settings of the standard
// flow (/plan, /implement, and the post-implementation pipeline). The /plan
// and /cross-review skills read them with `ralph config get <key>`; the
// model and effort of the reviewer they call are in [reviewer]
// (ReviewerConfig). Their defaults are kept in lock-step with
// templates/base/ralph.toml, which writes max_pipeline_cycles and base_branch
// as comments (defaults_sync_test.go).
type StandardConfig struct {
	// PlanAdvisory switches the plan advisory of /plan on. False, the
	// default, leaves it off.
	PlanAdvisory bool `toml:"plan_advisory"`
	// CrossReview switches /cross-review on. False, the default, leaves it
	// off.
	CrossReview bool `toml:"cross_review"`
	// MaxPipelineCycles caps the number of runs of one task's
	// post-implementation pipeline, the first one included: 2, the default,
	// is the first run and one re-run after a fix. /cross-review reads it,
	// and once a task reaches the cap it drops its fix-and-re-run option and
	// asks how to go on. To raise the cap of one task only, /cross-review
	// writes a cap into that task's
	// .harness/state/standard-pipeline/cycle-count.json, and the cap in
	// effect is the larger of this value and that cap. Load refuses a value
	// below 1.
	MaxPipelineCycles int `toml:"max_pipeline_cycles"`
	// BaseBranch is the branch that detect_base_branch of
	// scripts/xreview-helpers.sh prints: the base /cross-review reviews the
	// diff against, and the base a local scripts/secret-scan-branch.sh scans
	// from (in CI, GITHUB_BASE_REF comes first). "", the default, leaves it to
	// detect_base_branch: origin's default branch, else main or master. Only
	// the personal file ralph.local.toml may set it (LocalOnlyKeys; plan
	// 2026-10-30-script-local-config, D2). Load refuses a value that is not ""
	// and either holds a character outside baseBranchPattern, starts with
	// "-", or contains ".." (D3).
	BaseBranch string `toml:"base_branch"`
}

// ReviewerConfig holds the `[reviewer]` table: the model and effort of the
// other CLI's reviewer that /plan's plan advisory, /cross-review, and the plan
// advisory of a feature org's leader call, the claude_* keys when the reviewer
// is claude and the codex_* keys when it is codex. The cross-review of a
// feature org's reviewer seat uses none of them: the seat reviews on its own
// model and calls no other CLI. Load refuses an empty value of any key and a
// claude_effort that `claude --effort` does not accept
// (reviewerClaudeEfforts). It also refuses a claude_model, codex_model, or
// codex_effort with a character outside reviewerWordPattern: the values are
// copied into the shell commands of the skills and the leader as one word,
// so a quote, a `$`, a backquote, a backslash, a space, or another character
// a shell reads must not split or expand them. A full model ID may hold ':',
// '@', '/', and '+' (a Bedrock ID or an ARN), which a shell leaves alone, bare
// or in double quotes.
// Their defaults are kept in lock-step with templates/base/ralph.toml, which
// writes every key as a comment (defaults_sync_test.go).
type ReviewerConfig struct {
	// ClaudeModel is the model of a claude reviewer, passed to
	// `claude --model`. The default is the alias "fable".
	ClaudeModel string `toml:"claude_model"`
	// ClaudeEffort is the effort of a claude reviewer, passed to
	// `claude --effort`: one of reviewerClaudeEfforts. The default is
	// "xhigh".
	ClaudeEffort string `toml:"claude_effort"`
	// CodexModel is the model of a codex reviewer, passed to `codex -m`.
	// Codex has no aliases, so it is a model slug, which goes stale when
	// codex retires the model. The default is "gpt-6-astra".
	CodexModel string `toml:"codex_model"`
	// CodexEffort is the reasoning effort of a codex reviewer, passed to
	// codex as `-c model_reasoning_effort=<value>`. The values codex accepts
	// depend on the model, so Load checks only the characters. The default is
	// "xhigh".
	CodexEffort string `toml:"codex_effort"`
}

// PlanVisualConfig holds the `[plan_visual]` table: how scripts/plan-visual.sh
// opens the visual review page of /plan and which browser takes its
// screenshots. Both keys are values of one machine, so only the personal file
// ralph.local.toml may set them (LocalOnlyKeys; plan
// 2026-10-30-script-local-config, D2), and plan-visual.sh reads them with
// `ralph config get`. Both default to "", and templates/base/ralph.toml writes
// them as comments (defaults_sync_test.go).
type PlanVisualConfig struct {
	// Browser is the Chrome or Chromium executable that `plan-visual.sh shot`
	// runs headless. "", the default, lets plan-visual.sh look for one, and
	// "none" means there is none. Any other value must be an absolute path,
	// since plan-visual.sh tests the value as written and would never expand
	// a "~/". Load refuses a value that is not "", "none", or an absolute
	// path, and one with a control character (D3).
	Browser string `toml:"browser"`
	// Opener is the command `plan-visual.sh open` runs with the path of the file
	// to open (/plan's page, or the PNG of /spec's figure) as its argument. "",
	// the default, runs open on macOS, else xdg-open when it is on PATH, and
	// "none" opens nothing. It is run as one word, so Load refuses a value with
	// white space or a control character, and one that starts with "-" (D3).
	Opener string `toml:"opener"`
}

// VerifyConfig holds the `[verify]` table: settings of scripts/run-verify.sh
// and the scripts it runs. Both keys are values of one machine or of one run,
// so only the personal file ralph.local.toml may set them (LocalOnlyKeys; plan
// 2026-10-30-script-local-config, D2): a committed skip would stop the branch
// secret scan for everyone. The scripts read them with `ralph config get`;
// `ralph org gate` runs the scripts with LocalConfigEnv set to "off", so the
// gate keeps the defaults. templates/base/ralph.toml writes them as comments
// (defaults_sync_test.go).
type VerifyConfig struct {
	// Base is the git revision that scripts/detect-changed-languages.sh diffs
	// against to find the languages the changed scope of run-verify.sh
	// checks and, in either scope, to tell a change that only touches docs
	// and ralph's scaffold from one that needs a verifier (run-verify.sh
	// exits 2 for the latter when no verifier runs), such as origin/main or
	// HEAD~1. "", the default, lets the script pick the default branch:
	// origin's, else that of the remote the branch tracks, else local main or
	// master. In CI the script reads GITHUB_BASE_REF first and asks ralph for
	// no base then. Load refuses a value with white space or a control
	// character, and one that starts with "-" (D3).
	Base string `toml:"base"`
	// SkipBranchSecretScan, when true, makes scripts/run-verify.sh skip the
	// branch secret scan (scripts/secret-scan-branch.sh). False, the default,
	// runs it.
	SkipBranchSecretScan bool `toml:"skip_branch_secret_scan"`
}

// OrgConfig holds the `[org]` table: the envelope and the settings that the
// `ralph org` verbs (internal/org) and `ralph doctor`'s org checks read. Load
// validates the fields, and their defaults are kept in lock-step with
// templates/base/ralph.toml; Review.MaxCrossReviewCycles's is also compared
// with Standard.MaxPipelineCycles's (the checks are in defaults_sync_test.go).
// The org runtime's design is docs/specs/2026-08-01-org-runtime.md.
type OrgConfig struct {
	// DriverPool is the allowlist of driver CLIs org seats may run under. It
	// also picks the built-in default set of [org.role_models]
	// (DefaultRoleModels): the claude set when it includes "claude", the
	// codex set otherwise. Load refuses an empty driver_pool and an entry other
	// than "claude" or "codex". Load does not check an [org.role_models]
	// entry's driver against it; the verbs check the driver
	// org.ResolveRoleModel resolves (Spawn in org.ValidateSpawnEnvelope, after
	// its idempotent return, and director start in checkDirectorStart), and
	// `ralph doctor` warns about an entry whose driver is not in it.
	DriverPool []string `toml:"driver_pool"`
	// RoleModels maps a role name, any name a seat may take, to the driver
	// and the model it runs under (OrgRoleModel). Load fills every role
	// neither file sets from DefaultRoleModels of the driver_pool in effect,
	// so a loaded config always holds the four built-in roles; Default()
	// holds the claude set. See role_models.go.
	RoleModels map[string]OrgRoleModel `toml:"role_models"`
	// LegacyModelKeys records each file Load read that still sets
	// [org].model_pool or [org.roles], keys ralph no longer reads, which
	// [org.role_models] replaced, in the order ralph.toml then
	// ralph.local.toml, and model_pool then roles in each. Load reads such a
	// key in any shape without failing or warning (legacyModelKeys); the
	// verbs and `ralph doctor` read this record. It is nil when no file sets
	// one, and Default() leaves it nil.
	LegacyModelKeys []OrgLegacyModelKey `toml:"-"`
	// MaxSeats caps concurrently spawned seats per org_id namespace.
	MaxSeats int `toml:"max_seats"`
	// MaxOrgs caps the number of running orgs across every org_id that shares
	// the same org state dir. `ralph org spawn` enforces it under the manifest
	// lock when a spawn would start an org that is not running yet.
	MaxOrgs int `toml:"max_orgs"`
	// MaxTotalSeats caps the number of active seats summed across every
	// org_id that shares the same org state dir. `ralph org spawn` enforces
	// it under the manifest lock, alongside the per-org MaxSeats.
	MaxTotalSeats int `toml:"max_total_seats"`
	// DeadmanMinutes is how long an ALERT of `ralph org watch` may go
	// unanswered by the leader before the deadman escalates it. The
	// escalation is an ALERT item of the org inbox, which reaches the human
	// like a leader's escalate does: left to the director and the inbox
	// deadlines when [org.director].enabled and the watch accepts work,
	// otherwise sent at once (the inbox section of the /org skill has the
	// details). 0 (or any value below 1) means the deadman never escalates
	// by timeout.
	// The liveness mark of `ralph org watch --all` counts as stale once it is
	// older than the larger of this value (the default 10 when it is below
	// 1) and two watch intervals.
	DeadmanMinutes int `toml:"deadman_minutes"`
	// APIWaitMinutes is how long, in minutes, a Claude Code seat (leaders
	// included) and a claude headless director wait out a rate or usage
	// limit (429/529) or a connection failure before they end the turn.
	// ralph sets CLAUDE_CODE_RETRY_WATCHDOG=1,
	// CLAUDE_CODE_RETRY_WATCHDOG_MAX_WAIT_MS, and CLAUDE_CODE_MAX_RETRIES in
	// their panes from it; codex seats and a codex director get none of
	// them. The wait for a connection failure is approximate: the retries
	// are counted, and each one may wait close to API_TIMEOUT_MS (10 minutes
	// by default) for a connection that never answers. 0 adds none of the
	// three variables, and Load refuses a negative value. A change applies
	// to the seats spawned and the directors started after it (spec
	// docs/specs/2026-11-07-org-seat-resume.md, FR-8).
	APIWaitMinutes int `toml:"api_wait_minutes"`
	// AgmsgHome is the agmsg installation directory (a collection of
	// scripts, not a single binary -- see internal/org/driver/agmsg.go).
	// The runtime-effective value is resolved by
	// driver.ResolveAgmsgHome(cfg.Org.AgmsgHome), which uses this config
	// value (ralph.local.toml's when it sets one) and else the default; no
	// environment variable overrides it.
	AgmsgHome string `toml:"agmsg_home"`
	// StateDir is where the org ledger (the org state dir) is on this
	// machine. Only the personal file ralph.local.toml may set it
	// (LocalOnlyKeys): Load refuses a ralph.toml that does. The ledger's
	// location is not read from the Config Load returns:
	// org.ResolveOrgStateDir reads it with LocalOrgStateDirAt from the
	// personal file at the root of the main worktree of the repository the
	// command runs in, whichever file --config names (plan
	// 2026-10-30-org-state-dir-local, D1; plan 2026-11-01-org-ledger-gaps,
	// AC7). LocalOrgStateDirAt (and LocalOrgStateDir, which calls it)
	// refuses a value that is neither absolute nor starts with "~/"; Load
	// does not check it (D2), so a command given --state-dir runs past a
	// wrong value. `ralph config get org.state_dir` prints it as written.
	// The default is "".
	StateDir string `toml:"state_dir"`
	// Permissions holds the role-scoped seat permission-mode envelope
	// (internal/org's ResolvePermissionMode/permissionArgsForDriver consume
	// this at spawn time to pick the driver-native permission flag). See
	// OrgPermissionsConfig's doc comment.
	Permissions OrgPermissionsConfig `toml:"permissions"`
	// Watchdog holds the pulse-layer/watcher-layer settings for `ralph org
	// watch`. See OrgWatchdogConfig's doc comment.
	Watchdog OrgWatchdogConfig `toml:"watchdog"`
	// Director holds the director switch (whether `ralph org escalate`
	// leaves an inbox item to the director and the ack deadline), the
	// auto_merge mark the /director skill reads, the inbox deadlines that
	// `ralph org watch --all` checks, the command `ralph org director start`
	// opens a terminal with instead of herdr, and how the watch wakes the
	// director (wake, wake_cmd). See OrgDirectorConfig's doc comment.
	Director OrgDirectorConfig `toml:"director"`
	// Approval holds how a feature org's plan is approved. See
	// OrgApprovalConfig's doc comment.
	Approval OrgApprovalConfig `toml:"approval"`
	// Review holds the review switches of a feature org. See
	// OrgReviewConfig's doc comment.
	Review OrgReviewConfig `toml:"review"`
	// Gate holds where the gate after `ralph org regate`'s merge runs, and
	// the load average above which a gate waits. See OrgGateConfig's doc
	// comment.
	Gate OrgGateConfig `toml:"gate"`
}

// OrgPermissionsConfig is the `[org.permissions]` envelope: a driver-
// independent permission-mode enum (autonomous|edits|guarded), applied
// per-role. Default applies to every role without an explicit entry in
// Roles. internal/org maps the resolved mode to driver-native CLI flags
// (e.g. claude: --permission-mode bypassPermissions); codex seats accept
// every mode while CodexVerified is true (the default), and only guarded
// once the operator sets it to false because the codex flag mapping does
// not hold on their machine (docs/recipes/codex-seat-permissions.md).
// CodexNetworkAccess says whether a codex seat under workspace-write may
// reach the network.
type OrgPermissionsConfig struct {
	// Default is the permission mode every role uses unless overridden in
	// Roles. One of "autonomous" | "edits" | "guarded".
	Default string `toml:"default"`
	// Roles maps a role name to a permission-mode override. A role absent
	// from this map uses Default.
	Roles map[string]string `toml:"roles"`
	// CodexVerified gates whether internal/org's permissionArgsForDriver
	// maps codex's autonomous/edits modes to real CLI flags (`--sandbox
	// workspace-write --ask-for-approval never` / `--sandbox
	// workspace-write`, each followed by the network `-c` of
	// CodexNetworkAccess) instead of fail-closed-rejecting them (PR④ AC-8,
	// docs/plans/archive/2026-08-02-org-runtime-watchdog.md). The mapping was
	// live-verified on 2026-09-18 against codex-cli 0.154.0
	// (docs/evidence/codex-seat-permissions-2026-09-18.md), and the default
	// is true (issue #274). The flags inherit the operator's own
	// ~/.codex/config.toml (approval_policy, sandbox writable_roots), so a
	// machine where docs/recipes/codex-seat-permissions.md does not pass sets
	// it to false, which keeps codex seats fail-closed to guarded.
	CodexVerified bool `toml:"codex_verified"`
	// CodexNetworkAccess sets whether a codex seat that runs under
	// `--sandbox workspace-write` (autonomous and edits, so only while
	// CodexVerified is true) may reach the network: internal/org's
	// permissionArgsForDriver follows that seat's sandbox flags with
	// `-c sandbox_workspace_write.network_access=true` when it is true (the
	// default; an absent key loads as true) and with
	// `-c sandbox_workspace_write.network_access=false` when it is false
	// (plan 2026-11-21-codex-seat-network, issue #362). That such a `-c`
	// value overrides the operator's ~/.codex/config.toml was checked once,
	// with `codex sandbox` on codex-cli 0.166.0 on macOS, where `=false`
	// closed the network that file opened
	// (docs/evidence/codex-seat-network-2026-11-21.md); it was not checked
	// inside a seat. codex's own default is no network, under which a check
	// that fetches something, such as tflint's plugin init, fails inside the
	// seat. A guarded codex seat gets no flag and follows the operator's
	// config; claude seats get none. The flags are fixed when a seat starts,
	// so a change reaches only the seats started after it (`ralph org reseat`
	// starts a feature org's seats again; the seats of any other org are
	// stopped and spawned again).
	CodexNetworkAccess bool `toml:"codex_network_access"`
}

// The two values of [org.watchdog].alert_notify.
const (
	// AlertNotifyBatch makes `ralph org watch --all` send the desktop
	// notification of the TYPE ALERT inbox items it sends to the human once
	// for each sending step, naming how many items the step sent and the
	// oldest one.
	AlertNotifyBatch = "batch"
	// AlertNotifyOff makes the watch send no desktop notification for those
	// items.
	AlertNotifyOff = "off"
)

// OrgWatchdogConfig holds the `[org.watchdog]` settings for `ralph org
// watch`'s two layers: a deterministic pulse-layer timer (IntervalSeconds,
// StallMinutes, LeaderTurnMinutes) and an on-demand semantic-judgment
// watcher layer (WatcherEnabled, WatcherModel), and how the watch notifies
// the human of the ALERT items it sends (AlertNotify). See
// docs/plans/archive/2026-08-02-org-runtime-watchdog.md for the full design.
type OrgWatchdogConfig struct {
	// IntervalSeconds is how often the pulse layer evaluates watch
	// conditions (heartbeat stall, process liveness, scope change).
	IntervalSeconds int `toml:"interval_seconds"`
	// StallMinutes is how long a seat may show no sign of work before the
	// pulse layer treats it as stalled. Where the minutes are counted from
	// depends on the seat. For a seat other than the leader: its last
	// manifest event of any kind, while its `herdr agent get` reply is the
	// same as in the cycle before (one IntervalSeconds ago, not StallMinutes
	// ago). The result_missing condition of such a seat counts the same
	// number of minutes from the later of its last TASK and the start of its
	// wait for input. For the leader once its turn ended: the latest of its
	// last manifest event, the last cycle in which its `herdr agent get`
	// reply changed, and the last line a seat sent it; for a leader whose
	// screen shows that it stopped on an API error: as for any other seat.
	// While the leader's turn runs, LeaderTurnMinutes counts instead.
	StallMinutes int `toml:"stall_minutes"`
	// LeaderTurnMinutes is how long one turn of the leader may run before the
	// pulse layer raises the leader's stall. A turn is the run of cycles in
	// which herdr reports the leader as working with one state_change_seq. A
	// leader in a turn shorter than that gets no stall, whatever
	// StallMinutes says. A codex leader gets none either while the result of a
	// TASK is still to come, and its minutes count from the last line a seat
	// sent it when that came after the turn started.
	LeaderTurnMinutes int `toml:"leader_turn_minutes"`
	// WatcherEnabled toggles the on-demand `claude -p` semantic-judgment
	// watcher layer. When false, the pulse layer still runs (ALERT
	// notifications) but never triggers the watcher.
	WatcherEnabled bool `toml:"watcher_enabled"`
	// WatcherModel is the model alias passed to the on-demand watcher
	// invocation (e.g. "haiku"). Required (non-empty) when WatcherEnabled is
	// true.
	WatcherModel string `toml:"watcher_model"`
	// AlertNotify is how `ralph org watch --all` sends the desktop
	// notification of the TYPE ALERT inbox items it sends to the human (an
	// item whose ack or resolve deadline passed, or that a deadman step of
	// an org escalated): AlertNotifyBatch (the default) sends one
	// notification for each sending step, one deadline sweep or one org's
	// deadman step, that names the number of items and the oldest one (a
	// step that sends one item keeps that item's own text);
	// AlertNotifyOff sends none. With off the item still gets its banner and
	// its escalations.jsonl line, and its `notified` event records
	// osascript "off", so the deadline does not send it again. Four sends do
	// not read it and notify one item at a time: a leader's items,
	// `ralph org inbox notify`, the item the watch sends again at the start
	// of a cycle (an alert a stopped watch left pending), and the escalation
	// of an alert the inbox cannot take. Load refuses any other value, the
	// empty string included.
	AlertNotify string `toml:"alert_notify"`
}

// OrgDirectorConfig holds the `[org.director]` settings of
// docs/specs/2026-10-07-org-multi-org-director.md: the director switch
// Enabled (FR-9), AutoMerge, whether the director merges ready or accepted
// PRs without asking (FR-8), the inbox deadlines that `ralph org watch --all` checks
// (FR-6), LaunchCmd, the terminal of a headless director outside herdr
// (FR-9's launch (B)), and Wake and WakeCmd, how `ralph org watch --all`
// wakes the director when a new inbox item arrives (FR-10).
type OrgDirectorConfig struct {
	// Enabled is the director switch. When true (the default), `ralph org
	// escalate` records an item in the org inbox and leaves it to the
	// director or to the ack deadline that `ralph org watch --all` checks, as
	// long as a watch accepts work; with no such watch nobody checks the
	// deadline, so escalate sends the item to the human at once. When false,
	// escalate sends every item to the human at once, as it did before stage
	// 8a. The `ralph org` verbs read it by the same rule as MaxOrgs: from the
	// main worktree's ralph.toml when --config is not given and the ledger
	// is the main worktree's, so an edit to the ralph.toml of a feature org's
	// worktree does not switch it.
	Enabled bool `toml:"enabled"`
	// AutoMerge is the mark the /director skill reads for whether it may,
	// without asking, merge each PR `ralph org merge-order` lists as ready or
	// accepted with `ralph org merge` and, in a repository with no merge queue,
	// re-gate the rest with `ralph org regate` (spec FR-8). True is the default
	// (issue #274). When false, the director only reports the merge order, and
	// merges are the human's.
	// `ralph org merge` runs the same checks whichever value is set (plan
	// 2026-10-17-org-auto-merge, D1). It is read from the main worktree's
	// ralph.toml by the same rule as Enabled.
	AutoMerge bool `toml:"auto_merge"`
	// AckMinutes is the ack deadline: an open inbox item that has not been
	// sent to the human yet is sent once this long after it was escalated.
	AckMinutes int `toml:"ack_minutes"`
	// ResolveMinutes is the resolve deadline: an item that is not resolved
	// this long after it was escalated is sent to the human once more.
	ResolveMinutes int `toml:"resolve_minutes"`
	// LaunchCmd is the command `ralph org director start` runs to open a
	// terminal for the headless director instead of a herdr workspace (stage
	// 8a-2b). Empty, the default, keeps herdr. It is an argv array: start
	// runs LaunchCmd[0] with the other elements as its arguments, without a
	// shell, after replacing these placeholders in every element
	// (ExpandDirectorLaunchArg):
	//
	//   - {script} (DirectorLaunchPlaceholderScript): the absolute path of the
	//     launch script start writes under the ledger, which checks in with
	//     ralph and then execs the agent
	//   - {script_sh} (DirectorLaunchPlaceholderScriptSh): the same path
	//     single-quoted for a shell, for a terminal that reads its command as
	//     a shell string (tmux's shell-command, Orca's --command)
	//   - {name} (DirectorLaunchPlaceholderName): director_<token>, a name
	//     for the terminal
	//   - {cwd} (DirectorLaunchPlaceholderCwd): the directory the director
	//     runs in, the ledger's main worktree root
	//
	// A placeholder is a "{" and the next "}" with no other brace between
	// them. Load refuses a non-empty LaunchCmd whose first element is empty
	// or whitespace only, that has such a pair outside the four above (a
	// shell brace group such as "{ a; }" included), or that has neither
	// {script} nor {script_sh} in any element, since the launch script would
	// then never run (ValidateDirectorLaunchCmd). A "{" or "}" that is not
	// part of such a pair is passed through as written. The command must
	// return once the terminal is open.
	LaunchCmd []string `toml:"launch_cmd"`
	// Wake is how the director learns of a new open inbox item (stage 8b,
	// FR-10): one or both of these values, in any order:
	//
	//   - pull (DirectorWakePull): the director waits on the inbox itself
	//     with `ralph org wait --inbox`
	//   - push (DirectorWakePush): when a new open inbox item arrives,
	//     `ralph org watch --all` wakes the director once for each item, by
	//     sending it, once per cycle, one fixed line that names the ids of
	//     the items it was not woken for yet, never the message body,
	//     with WakeCmd, or, when WakeCmd is empty, as input to the herdr pane
	//     of a headless director in herdr
	//
	// The default is ["pull"]. The watch acts on the wake of the director's
	// registration in director.jsonl, not on this value: this value is the
	// wake `ralph org director attach` (when --wake is not given) and
	// `ralph org director start` record, so a change takes effect at the next
	// attach or start. Load refuses an empty array, a value other than pull
	// and push, and a value listed twice (ValidateDirectorWake). It accepts
	// push with an empty WakeCmd, since whether a director can be pushed
	// depends on its registration: attach and start check that. Wake is read
	// from the main worktree's ralph.toml by the same rule as Enabled and
	// LaunchCmd (when --config is not given and the ledger is the main
	// worktree's), so an edit to the ralph.toml of a feature org's worktree
	// does not change it.
	Wake []string `toml:"wake"`
	// WakeCmd is the command `ralph org watch --all` runs to wake a director
	// whose registration's wake has push (Wake). Empty, the default, leaves
	// only a headless director in herdr able to be pushed, by input to its
	// herdr pane; a non-empty WakeCmd is used for every registration, that
	// one included. It is an argv array: the watch runs WakeCmd[0] with the
	// other elements as its arguments, without a shell, after replacing these
	// placeholders in every element (ExpandDirectorWakeArg):
	//
	//   - {target} (DirectorWakePlaceholderTarget): where the registration
	//     says to send: the --wake-target of `ralph org director attach`, the
	//     herdr pane of a headless director in herdr, or director_<token>,
	//     the terminal name of a director started with LaunchCmd
	//   - {text} (DirectorWakePlaceholderText): the one fixed line, which
	//     names the new items' ids and never their message body
	//
	// The watch runs WakeCmd in the directory of the ralph.toml it was read
	// from: the main worktree root under the rule below, the directory of
	// the --config file, or else the directory the watch started in, whose
	// ralph.toml it read. A relative WakeCmd[0] that contains "/" is resolved
	// from that directory; a name without "/" is looked up in PATH. The watch
	// reads WakeCmd when it starts, so restart the watch after changing it.
	// WakeCmd is read from the main worktree's ralph.toml by the same rule as
	// Wake, so a leader, who can edit its feature worktree's ralph.toml,
	// cannot change what the watch runs.
	//
	// A placeholder is found by the same rule as in LaunchCmd: a "{" and the
	// next "}" with no other brace between them. Load refuses a non-empty
	// WakeCmd whose first element is empty or whitespace only, whose first
	// element has any placeholder (the first element is the program to run,
	// and {target} comes from director.jsonl, which a leader can write, so a
	// registration must never choose the program), or that has a placeholder
	// outside the two above in any element (ValidateDirectorWakeCmd). A "{"
	// or "}" that is not part of such a pair is passed through as written.
	//
	// {target} comes from the registration (director.jsonl, which a leader
	// can write; for a promoted session, the --wake-target of attach), and
	// attach and the watch check only its shape (not empty, no control
	// character, at most 256 characters, not starting with "-"), so it may
	// hold ";", "$", backquotes, and spaces. Never put {target} inside a
	// string a shell reads (sh -c '...', bash -c, a tmux shell-command, an
	// Orca or terminal command line): give it an element of its own
	// ("{target}", or a flag's value such as "--terminal", "{target}"), or
	// pass it to a script that reads it quoted ("$1").
	WakeCmd []string `toml:"wake_cmd"`
}

// The placeholders of [org.director].launch_cmd (OrgDirectorConfig.LaunchCmd),
// with their braces.
const (
	// DirectorLaunchPlaceholderScript is replaced by the absolute path of
	// the launch script `ralph org director start` writes.
	DirectorLaunchPlaceholderScript = "{script}"
	// DirectorLaunchPlaceholderScriptSh is replaced by the same path
	// single-quoted for a shell.
	DirectorLaunchPlaceholderScriptSh = "{script_sh}"
	// DirectorLaunchPlaceholderName is replaced by director_<token>.
	DirectorLaunchPlaceholderName = "{name}"
	// DirectorLaunchPlaceholderCwd is replaced by the directory the director
	// runs in, the ledger's main worktree root.
	DirectorLaunchPlaceholderCwd = "{cwd}"
)

// DirectorLaunchPlaceholders returns the placeholders of
// [org.director].launch_cmd in a fixed order: {script}, {script_sh}, {name},
// {cwd}. Each call returns a new slice.
func DirectorLaunchPlaceholders() []string {
	return []string{
		DirectorLaunchPlaceholderScript,
		DirectorLaunchPlaceholderScriptSh,
		DirectorLaunchPlaceholderName,
		DirectorLaunchPlaceholderCwd,
	}
}

// The [org.director] keys that the errors of the validation and replacement
// functions below start with.
const (
	directorLaunchCmdKey = "[org.director].launch_cmd"
	directorWakeKey      = "[org.director].wake"
	directorWakeCmdKey   = "[org.director].wake_cmd"
)

// directorCmdPlaceholderPattern finds the placeholders of an element of
// the two argv settings of [org.director], launch_cmd and wake_cmd: a "{"
// and the next "}" with no other brace between them. The validation and the
// replacement of both settings use it, so what Load accepts is what start
// and the watch replace.
var directorCmdPlaceholderPattern = regexp.MustCompile(`\{[^{}]*\}`)

// checkDirectorCmdProgram returns an error naming key, an argv setting of
// [org.director], when first, its first element, is empty or whitespace
// only.
func checkDirectorCmdProgram(key, first string) error {
	if strings.TrimSpace(first) == "" {
		return fmt.Errorf("%s: the first element is the command to run and must not be empty or whitespace only, got %q", key, first)
	}
	return nil
}

// checkDirectorCmdPlaceholders returns an error naming key, an argv setting
// of [org.director], for the first placeholder of cmd, element by element,
// that is not one of placeholders.
func checkDirectorCmdPlaceholders(key string, cmd, placeholders []string) error {
	for i, arg := range cmd {
		for _, placeholder := range directorCmdPlaceholderPattern.FindAllString(arg, -1) {
			if !slices.Contains(placeholders, placeholder) {
				return fmt.Errorf("%s: element %d %q has the unknown placeholder %s; the placeholders are %s",
					key, i, arg, placeholder, strings.Join(placeholders, ", "))
			}
		}
	}
	return nil
}

// expandDirectorCmdArg returns arg, an element of key, an argv setting of
// [org.director], with each placeholder replaced by its entry in values in
// one pass. A placeholder with no entry in values is an error naming key,
// and arg is then returned unchanged.
func expandDirectorCmdArg(key, arg string, values map[string]string) (string, error) {
	missing := ""
	expanded := directorCmdPlaceholderPattern.ReplaceAllStringFunc(arg, func(placeholder string) string {
		value, ok := values[placeholder]
		if !ok {
			if missing == "" {
				missing = placeholder
			}
			return placeholder
		}
		return value
	})
	if missing != "" {
		return arg, fmt.Errorf("%s: %q has the placeholder %s, which has no value", key, arg, missing)
	}
	return expanded, nil
}

// ValidateDirectorLaunchCmd returns an error naming [org.director].launch_cmd
// and the reason when cmd is not empty and its first element is empty or
// whitespace only, an element has a placeholder outside
// DirectorLaunchPlaceholders, or no element has {script} or {script_sh}.
// An empty cmd (start uses herdr) is valid. Load calls it; see
// OrgDirectorConfig.LaunchCmd for the rules.
func ValidateDirectorLaunchCmd(cmd []string) error {
	if len(cmd) == 0 {
		return nil
	}
	if err := checkDirectorCmdProgram(directorLaunchCmdKey, cmd[0]); err != nil {
		return err
	}
	if err := checkDirectorCmdPlaceholders(directorLaunchCmdKey, cmd, DirectorLaunchPlaceholders()); err != nil {
		return err
	}
	for _, arg := range cmd {
		for _, placeholder := range directorCmdPlaceholderPattern.FindAllString(arg, -1) {
			if placeholder == DirectorLaunchPlaceholderScript || placeholder == DirectorLaunchPlaceholderScriptSh {
				return nil
			}
		}
	}
	return fmt.Errorf("%s: no element has %s or %s, so the terminal would never run the launch script; got %q",
		directorLaunchCmdKey, DirectorLaunchPlaceholderScript, DirectorLaunchPlaceholderScriptSh, cmd)
}

// ExpandDirectorLaunchArg returns arg, an element of
// [org.director].launch_cmd, with each placeholder replaced by its entry in
// values, which is keyed by the placeholder with its braces (such as
// DirectorLaunchPlaceholderScript). It finds placeholders by the rule Load
// validates with, and replaces them all in one pass, so a value that itself
// contains a placeholder is not replaced again. A placeholder with no entry
// in values is an error, and arg is then returned unchanged.
func ExpandDirectorLaunchArg(arg string, values map[string]string) (string, error) {
	return expandDirectorCmdArg(directorLaunchCmdKey, arg, values)
}

// The two values of [org.director].wake (OrgDirectorConfig.Wake). The org
// package names the same values for a director's registration.
const (
	// DirectorWakePull is the wake of a director that waits on the inbox
	// itself (`ralph org wait --inbox`).
	DirectorWakePull = "pull"
	// DirectorWakePush is the wake of a director that `ralph org watch
	// --all` wakes when a new open inbox item arrives.
	DirectorWakePush = "push"
)

// ValidateDirectorWake returns an error naming [org.director].wake and the
// reason when wake is empty, has a value other than DirectorWakePull and
// DirectorWakePush, or lists a value twice. The order does not matter. Load
// calls it; see OrgDirectorConfig.Wake for the rules. It is
// ValidateDirectorWakeNamed with the key as the name.
func ValidateDirectorWake(wake []string) error {
	return ValidateDirectorWakeNamed(directorWakeKey, wake)
}

// ValidateDirectorWakeNamed is ValidateDirectorWake for a wake given
// somewhere other than [org.director].wake: its errors start with name in
// place of the key, such as "--wake" for the flag of `ralph org director
// attach`, whose value is split on "," into wake (plan
// 2026-10-18-org-director-wake, D3). The rules and the rest of each error's
// text are ValidateDirectorWake's.
func ValidateDirectorWakeNamed(name string, wake []string) error {
	if len(wake) == 0 {
		return fmt.Errorf("%s: the array must not be empty; the values are %q and %q, one or both", name, DirectorWakePull, DirectorWakePush)
	}
	for i, value := range wake {
		if value != DirectorWakePull && value != DirectorWakePush {
			return fmt.Errorf("%s: element %d %q is not a wake value; the values are %q and %q", name, i, value, DirectorWakePull, DirectorWakePush)
		}
		if first := slices.Index(wake, value); first < i {
			return fmt.Errorf("%s: element %d %q repeats element %d; list each value once", name, i, value, first)
		}
	}
	return nil
}

// The placeholders of [org.director].wake_cmd (OrgDirectorConfig.WakeCmd),
// with their braces.
const (
	// DirectorWakePlaceholderTarget is replaced by where the director's
	// registration says to send the wake line.
	DirectorWakePlaceholderTarget = "{target}"
	// DirectorWakePlaceholderText is replaced by the one fixed wake line.
	DirectorWakePlaceholderText = "{text}"
)

// DirectorWakePlaceholders returns the placeholders of
// [org.director].wake_cmd in a fixed order: {target}, {text}. Each call
// returns a new slice.
func DirectorWakePlaceholders() []string {
	return []string{
		DirectorWakePlaceholderTarget,
		DirectorWakePlaceholderText,
	}
}

// ValidateDirectorWakeCmd returns an error naming [org.director].wake_cmd
// and the reason when cmd is not empty and its first element is empty or
// whitespace only, its first element has any placeholder, or an element has
// a placeholder outside DirectorWakePlaceholders. An empty cmd is valid.
// Load calls it; see OrgDirectorConfig.WakeCmd for the rules.
func ValidateDirectorWakeCmd(cmd []string) error {
	if len(cmd) == 0 {
		return nil
	}
	if err := checkDirectorCmdProgram(directorWakeCmdKey, cmd[0]); err != nil {
		return err
	}
	if directorCmdPlaceholderPattern.MatchString(cmd[0]) {
		return fmt.Errorf("%s: the first element is the command to run and must not contain a placeholder (a director's registration must never choose the program), got %q", directorWakeCmdKey, cmd[0])
	}
	return checkDirectorCmdPlaceholders(directorWakeCmdKey, cmd, DirectorWakePlaceholders())
}

// ExpandDirectorWakeArg returns arg, an element of [org.director].wake_cmd,
// with each placeholder replaced by its entry in values, which is keyed by
// the placeholder with its braces (such as DirectorWakePlaceholderTarget).
// It finds placeholders by the rule Load validates with, and replaces them
// all in one pass, so a value that itself contains a placeholder is not
// replaced again. A placeholder with no entry in values is an error, and arg
// is then returned unchanged.
func ExpandDirectorWakeArg(arg string, values map[string]string) (string, error) {
	return expandDirectorCmdArg(directorWakeCmdKey, arg, values)
}

// The two values of [org.approval].mode.
const (
	// ApprovalModePerPlan makes the implementer of a feature org wait for a
	// human to approve the feature's own plan (`ralph org approve`).
	ApprovalModePerPlan = "per-plan"
	// ApprovalModeSplit lets a feature org proceed on the approval of the
	// split plan alone, as before [org.approval] existed.
	ApprovalModeSplit = "split"
)

// OrgApprovalConfig holds the `[org.approval]` setting of how the plan of a
// feature org is approved (FR-7 of
// docs/specs/2026-10-07-org-multi-org-director.md). Only `ralph org start
// --plan` reads it, and it records the mode in the org's feature binding
// (internal/org's FeatureBinding.Approval), so a change takes effect from
// the next org started. spawn, send and approve read the recorded mode, never
// this setting, so the ralph.toml of the directory a seat runs in cannot turn
// the approval off for a running org.
type OrgApprovalConfig struct {
	// Mode is ApprovalModePerPlan (a human approves each feature's plan
	// before its implementer starts) or ApprovalModeSplit (the approval of
	// the split plan is enough).
	Mode string `toml:"mode"`
}

// OrgReviewConfig holds the `[org.review]` settings of a feature org's
// reviews: the leader's plan advisory, the reviewer seat's cross-review, and
// the cap on cross-review runs. Only the leader reads them, each when it
// uses it: PlanAdvisory with `ralph config get org.review.plan_advisory` for
// its plan advisory, and CrossReview and MaxCrossReviewCycles with
// `ralph config get org.review.cross_review` and
// `ralph config get org.review.max_cross_review_cycles` at step 9 of its
// feature org steps, after the rebase and before the docs sync. The reviewer
// seat reads none of them: it runs a cross-review when the leader sends it
// one (a TASK whose TASK_ID starts with `xreview-`), reading the branch's
// diff and triaging its own findings on its own model, whether or not that
// is the implementer's model family, without calling another CLI.
type OrgReviewConfig struct {
	// PlanAdvisory switches the plan advisory of a feature org's leader on.
	// False, the default, leaves it off.
	PlanAdvisory bool `toml:"plan_advisory"`
	// CrossReview switches the cross-review of a feature org's reviewer seat
	// on. False, the default, leaves it off.
	CrossReview bool `toml:"cross_review"`
	// MaxCrossReviewCycles caps the number of complete cross-review runs of
	// a feature org in all, the first one included: 2 is the first review
	// and one review after a fix. A run counts only when the reviewer seat
	// finished reading the diff and triaged its findings; a skipped or
	// incomplete run does not. At the cap the leader sends no more
	// cross-review TASKs, and asks the human when findings are left to fix
	// or the branch has changes the reviewer seat has not seen. Its default,
	// 2, is [standard].max_pipeline_cycles's default. Load refuses a value
	// below 1.
	MaxCrossReviewCycles int `toml:"max_cross_review_cycles"`
}

// The two values of [org.gate].regate_checks.
const (
	// RegateChecksLocal makes `ralph org regate` run the gate scripts
	// (run-static-verify.sh and run-test.sh) on this machine after its merge
	// and record their result before it pushes, as before [org.gate] existed.
	RegateChecksLocal = "local"
	// RegateChecksCI makes `ralph org regate` push its merge without running
	// the gate scripts and record the gate from the checks of the pull
	// request whose head is the pushed commit.
	RegateChecksCI = "ci"
)

// OrgGateConfig holds the `[org.gate]` settings: where the gate after
// `ralph org regate`'s merge runs (issue #264), and the load average above
// which a gate waits before its scripts (issue #309). `ralph org gate` and
// `ralph org regate` read them from their own config, the --config file or
// ./ralph.toml, like the rest of their settings.
type OrgGateConfig struct {
	// RegateChecks is RegateChecksLocal (the default: regate runs the gate
	// scripts on this machine) or RegateChecksCI (regate records the gate from
	// the CI checks of the branch's pull request, so it needs gh, an origin
	// on GitHub, and an open pull request that CI runs on).
	RegateChecks string `toml:"regate_checks"`
	// MaxLoad is the 1-minute load average above which `ralph org gate`, and
	// a `ralph org regate` with local checks, wait before the gate scripts,
	// once they hold the ledger's gate.lock: they read it again every 30
	// seconds and start anyway after 30 minutes (plan
	// docs/plans/active/2026-11-12-gate-lock-accept.md, D2). 0, the default,
	// turns the wait off. It is an integer, since `ralph config get` prints
	// no fraction (D7); Load refuses a value below 0.
	MaxLoad int `toml:"max_load"`
}

// Default returns a Config with sensible defaults.
func Default() Config {
	driverPool := []string{"claude", "codex"}
	return Config{
		Doctor: DoctorConfig{
			RequireClaudeCLI: false,
			RequireCodexCLI:  false,
			RequireGo:        false,
		},
		Standard: StandardConfig{
			PlanAdvisory:      false,
			CrossReview:       false,
			MaxPipelineCycles: 2,
			BaseBranch:        "",
		},
		Reviewer: ReviewerConfig{
			ClaudeModel:  "fable",
			ClaudeEffort: "xhigh",
			CodexModel:   "gpt-6-astra",
			CodexEffort:  "xhigh",
		},
		PlanVisual: PlanVisualConfig{
			Browser: "",
			Opener:  "",
		},
		Verify: VerifyConfig{
			Base:                 "",
			SkipBranchSecretScan: false,
		},
		Org: OrgConfig{
			DriverPool:     driverPool,
			RoleModels:     DefaultRoleModels(driverPool),
			MaxSeats:       5,
			MaxOrgs:        10,
			MaxTotalSeats:  30,
			DeadmanMinutes: 10,
			APIWaitMinutes: 30,
			AgmsgHome:      "~/.agents/skills/agmsg",
			Permissions: OrgPermissionsConfig{
				Default:            "autonomous",
				Roles:              map[string]string{},
				CodexVerified:      true,
				CodexNetworkAccess: true,
			},
			Watchdog: OrgWatchdogConfig{
				IntervalSeconds:   30,
				StallMinutes:      15,
				LeaderTurnMinutes: 30,
				WatcherEnabled:    true,
				WatcherModel:      "haiku",
				AlertNotify:       AlertNotifyBatch,
			},
			Director: OrgDirectorConfig{
				Enabled:        true,
				AutoMerge:      true,
				AckMinutes:     10,
				ResolveMinutes: 60,
				Wake:           []string{DirectorWakePull},
			},
			Approval: OrgApprovalConfig{
				Mode: ApprovalModePerPlan,
			},
			Review: OrgReviewConfig{
				PlanAdvisory:         false,
				CrossReview:          false,
				MaxCrossReviewCycles: 2,
			},
			Gate: OrgGateConfig{
				RegateChecks: RegateChecksLocal,
				MaxLoad:      0,
			},
		},
	}
}

// orgPermissionModeAllowed is the enum [org.permissions].default and every
// [org.permissions.roles] value must belong to. The canonical, grep-able
// definition of this same three-value enum is
// internal/org.PermissionModeAutonomous/Edits/Guarded (self-review
// MEDIUM-4) -- this package cannot import internal/org to reuse it directly
// (internal/org already imports internal/config, so the reverse would be an
// import cycle), hence the literal re-spelling here. Keep these three
// string values in sync with internal/org/permissions.go's constants by
// hand if the enum ever changes.
var orgPermissionModeAllowed = map[string]bool{
	"autonomous": true,
	"edits":      true,
	"guarded":    true,
}

// reviewerClaudeEfforts lists the values [reviewer].claude_effort may take:
// the ones `claude --effort` accepts. claude ignores another value with a
// warning and runs at its default effort, so Load refuses it first.
var reviewerClaudeEfforts = []string{"low", "medium", "high", "xhigh", "max"}

// reviewerWordPattern is the shape of [reviewer].claude_model, codex_model,
// and codex_effort: one word the skills and a feature org leader's plan
// advisory can copy into a shell command as it is (ReviewerConfig).
// Besides ASCII letters and digits it allows only '.', '_', ':', '@', '/',
// '+', and '-'.
var reviewerWordPattern = regexp.MustCompile(`^[A-Za-z0-9._:@/+-]+$`)

// baseBranchPattern is the shape of [standard].base_branch: the characters
// of a branch name, ASCII letters and digits, '.', '_', '/', and '-'.
// validateScriptValues also refuses a value that starts with '-' or contains
// "..".
var baseBranchPattern = regexp.MustCompile(`^[A-Za-z0-9._/-]+$`)

// Load reads ralph.toml from the given path, applies the personal file
// ralph.local.toml on top of it (LocalPath; skipped when LocalConfigEnv is
// "off"), and validates the result once. Either file may be missing: with
// neither, Load returns Default() as it is. An error of the personal file
// names its path, and so does a validation error once the personal file was
// applied, since the value at fault may be its. A ralph.toml that sets a key
// of LocalOnlyKeys is an error naming its path, whether or not the personal
// file is read, and then the Config is Default(), none of ralph.toml's
// values applied. Each file's [org.role_models] entries are checked on their
// own, an error naming that file. A file that still sets [org].model_pool or
// [org.roles], which ralph no longer reads, loads in whatever shape the key
// has: the Config has no field for either, and Load only records the file in
// Org.LegacyModelKeys (role_models.go).
func Load(path string) (Config, error) {
	cfg := Default()

	data, err := os.ReadFile(path)
	found := err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return cfg, err
	}
	local, err := readLocalConfig(path)
	if err != nil {
		return cfg, err
	}
	if !found && local == nil {
		return cfg, nil
	}

	// The documents set [org.role_models] on an empty map, and
	// fillDefaultRoleModels adds the default set of the driver_pool in effect
	// once both are applied, so Default()'s claude entries do not survive a
	// document that narrows driver_pool to codex.
	cfg.Org.RoleModels = map[string]OrgRoleModel{}
	if found {
		if err := toml.Unmarshal(data, &cfg); err != nil {
			return cfg, err
		}
		if err := checkLocalOnlyKeys(path, data); err != nil {
			return Default(), err
		}
		if err := checkRoleModelEntries(path, data); err != nil {
			return cfg, err
		}
		legacy, err := legacyModelKeys(path, data)
		if err != nil {
			return cfg, err
		}
		cfg.Org.LegacyModelKeys = append(cfg.Org.LegacyModelKeys, legacy...)
	}
	if local != nil {
		// A second Unmarshal into the same Config sets only the keys the
		// personal document has: a table merges key by key, and an array is
		// replaced, not appended to (local_test.go checks both).
		if err := toml.Unmarshal(local.data, &cfg); err != nil {
			return cfg, fmt.Errorf("%s: %w", local.path, err)
		}
		if err := checkLocalAgmsgHome(local); err != nil {
			return cfg, err
		}
		if err := checkRoleModelEntries(local.path, local.data); err != nil {
			return cfg, err
		}
		legacy, err := legacyModelKeys(local.path, local.data)
		if err != nil {
			return cfg, err
		}
		cfg.Org.LegacyModelKeys = append(cfg.Org.LegacyModelKeys, legacy...)
	}
	fillDefaultRoleModels(&cfg.Org)

	if err := validateLoaded(&cfg); err != nil {
		if local != nil {
			return cfg, fmt.Errorf("%w (with %s applied)", err, local.path)
		}
		return cfg, err
	}
	return cfg, nil
}

// validateLoaded finishes cfg, the config Load read: it backfills the string
// defaults written as "" and checks the [org], [standard], [reviewer],
// [plan_visual], and [verify] values. The [org.role_models] entries were
// checked file by file before (checkRoleModelEntries), and [org].model_pool
// and [org.roles] have no field to check.
func validateLoaded(cfg *Config) error {
	// [org] validation.
	//
	// Unlike the string defaults backfilled below (an `agmsg_home = ""` falls
	// back to the default), Org's other fields are validated strictly:
	// toml.Unmarshal only overwrites fields present in the source document
	// (cfg already carries Default()'s Org values before Unmarshal runs), so
	// an absent [org] section — or an absent individual key within a present
	// [org] section — never reaches these checks with a zero/invalid value.
	// Only an *explicit* invalid value (e.g. `max_seats = 0`) can trigger a
	// validation error here.
	if cfg.Org.MaxSeats < 1 {
		return fmt.Errorf("[org].max_seats must be >= 1, got %d", cfg.Org.MaxSeats)
	}
	if cfg.Org.MaxOrgs < 1 {
		return fmt.Errorf("[org].max_orgs must be >= 1, got %d", cfg.Org.MaxOrgs)
	}
	if cfg.Org.MaxTotalSeats < 1 {
		return fmt.Errorf("[org].max_total_seats must be >= 1, got %d", cfg.Org.MaxTotalSeats)
	}
	if cfg.Org.APIWaitMinutes < 0 {
		return fmt.Errorf("[org].api_wait_minutes must be >= 0, got %d", cfg.Org.APIWaitMinutes)
	}
	// driver_pool is checked here because removing [org].model_pool took away
	// the indirect check (a pool of no known driver emptied the filtered
	// model_pool). The merged value is checked, so a ralph.local.toml may fix
	// what ralph.toml sets.
	if len(cfg.Org.DriverPool) == 0 {
		return errors.New(`[org].driver_pool must name at least one of "claude" and "codex"`)
	}
	for _, driver := range cfg.Org.DriverPool {
		if !slices.Contains(orgRoleModelDrivers, driver) {
			return fmt.Errorf(`[org].driver_pool entry %q must be "claude" or "codex"`, driver)
		}
	}
	// AgmsgHome is a string default, so (unlike the strict-validation fields
	// above) it follows the explicit zero-value backfill pattern, the one
	// [org.permissions].default follows below: an explicit `agmsg_home = ""`
	// in the source document falls back to the default rather than being
	// treated as a validation error.
	if cfg.Org.AgmsgHome == "" {
		cfg.Org.AgmsgHome = Default().Org.AgmsgHome
	}

	// [org.permissions] validation. Default follows AgmsgHome's zero-value
	// backfill pattern (an absent or explicitly empty `default` falls back
	// rather than erroring), but once a value is present -- backfilled or
	// explicit -- it must belong to orgPermissionModeAllowed. Roles entries
	// are never backfilled (an absent role means "use Default"); each
	// present entry is validated the same way.
	if cfg.Org.Permissions.Default == "" {
		cfg.Org.Permissions.Default = Default().Org.Permissions.Default
	}
	if !orgPermissionModeAllowed[cfg.Org.Permissions.Default] {
		return fmt.Errorf("[org.permissions].default %q must be one of autonomous, edits, or guarded", cfg.Org.Permissions.Default)
	}
	for role, mode := range cfg.Org.Permissions.Roles {
		if !orgPermissionModeAllowed[mode] {
			return fmt.Errorf("[org.permissions.roles].%s %q must be one of autonomous, edits, or guarded", role, mode)
		}
	}

	// [org.watchdog] validation. Same strict pattern as [org].max_seats
	// above: cfg already carries Default()'s Watchdog values before
	// Unmarshal runs, so an absent [org.watchdog] section (or an absent key
	// within a present one) never reaches these checks with a zero/invalid
	// value.
	if cfg.Org.Watchdog.IntervalSeconds < 1 {
		return fmt.Errorf("[org.watchdog].interval_seconds must be >= 1, got %d", cfg.Org.Watchdog.IntervalSeconds)
	}
	if cfg.Org.Watchdog.StallMinutes < 1 {
		return fmt.Errorf("[org.watchdog].stall_minutes must be >= 1, got %d", cfg.Org.Watchdog.StallMinutes)
	}
	if cfg.Org.Watchdog.LeaderTurnMinutes < 1 {
		return fmt.Errorf("[org.watchdog].leader_turn_minutes must be >= 1, got %d", cfg.Org.Watchdog.LeaderTurnMinutes)
	}
	if cfg.Org.Watchdog.WatcherEnabled && cfg.Org.Watchdog.WatcherModel == "" {
		return fmt.Errorf("[org.watchdog].watcher_model must be non-empty when watcher_enabled is true")
	}
	// An absent alert_notify keeps Default()'s batch; an explicit
	// `alert_notify = ""` is an error, like [org.approval].mode below.
	if notify := cfg.Org.Watchdog.AlertNotify; notify != AlertNotifyBatch && notify != AlertNotifyOff {
		return fmt.Errorf("[org.watchdog].alert_notify %q must be %q or %q", notify, AlertNotifyBatch, AlertNotifyOff)
	}

	// [org.director] validation. Same strict pattern as [org.watchdog]
	// above: an absent [org.director] section (or an absent key within a
	// present one) keeps Default()'s value. resolve_minutes may be shorter
	// than ack_minutes; the two deadlines are checked independently. An
	// absent or empty launch_cmd (start uses herdr) is valid; a non-empty one
	// is checked by ValidateDirectorLaunchCmd. An absent wake keeps
	// Default()'s ["pull"], and an explicit `wake = []` reaches
	// ValidateDirectorWake as empty and fails it. wake_cmd is checked like
	// launch_cmd, by ValidateDirectorWakeCmd; a wake with push and an empty
	// wake_cmd is valid here (attach and start check whether a director can
	// be pushed). enabled and auto_merge need no check here: toml.Unmarshal
	// already refuses a value that is not a bool.
	if cfg.Org.Director.AckMinutes < 1 {
		return fmt.Errorf("[org.director].ack_minutes must be >= 1, got %d", cfg.Org.Director.AckMinutes)
	}
	if cfg.Org.Director.ResolveMinutes < 1 {
		return fmt.Errorf("[org.director].resolve_minutes must be >= 1, got %d", cfg.Org.Director.ResolveMinutes)
	}
	if err := ValidateDirectorLaunchCmd(cfg.Org.Director.LaunchCmd); err != nil {
		return err
	}
	if err := ValidateDirectorWake(cfg.Org.Director.Wake); err != nil {
		return err
	}
	if err := ValidateDirectorWakeCmd(cfg.Org.Director.WakeCmd); err != nil {
		return err
	}

	// [org.approval] validation. Same strict pattern as [org.director]
	// above: an absent [org.approval] section (or an absent mode) keeps
	// Default()'s per-plan. Unlike AgmsgHome, an explicit `mode = ""` is not
	// backfilled: it is an error, like any value other than the two modes.
	if mode := cfg.Org.Approval.Mode; mode != ApprovalModePerPlan && mode != ApprovalModeSplit {
		return fmt.Errorf("[org.approval].mode %q must be %q or %q", mode, ApprovalModePerPlan, ApprovalModeSplit)
	}

	// [org.review] validation. Same strict pattern as [org.director] above:
	// an absent [org.review] section (or an absent key within a present one)
	// keeps Default()'s value. plan_advisory and cross_review need no check
	// here, like [org.director].enabled.
	if cfg.Org.Review.MaxCrossReviewCycles < 1 {
		return fmt.Errorf("[org.review].max_cross_review_cycles must be >= 1, got %d", cfg.Org.Review.MaxCrossReviewCycles)
	}

	// [org.gate] validation. Same strict pattern as [org.approval] above: an
	// absent [org.gate] section (or an absent regate_checks) keeps Default()'s
	// local, and an explicit `regate_checks = ""` is an error, like any value
	// other than the two.
	if checks := cfg.Org.Gate.RegateChecks; checks != RegateChecksLocal && checks != RegateChecksCI {
		return fmt.Errorf("[org.gate].regate_checks %q must be %q or %q", checks, RegateChecksLocal, RegateChecksCI)
	}
	// An absent max_load keeps Default()'s 0, the wait off; toml.Unmarshal
	// already refuses a value that is not an integer.
	if cfg.Org.Gate.MaxLoad < 0 {
		return fmt.Errorf("[org.gate].max_load must be >= 0, got %d", cfg.Org.Gate.MaxLoad)
	}

	// [standard] and [reviewer] validation. Same strict pattern as
	// [org.review] above: an absent table (or an absent key within a present
	// one) keeps Default()'s value. Unlike AgmsgHome, an explicit "" in
	// [reviewer] is not backfilled: it is an error, like any other value
	// ValidateReviewer refuses. plan_advisory and cross_review need no check
	// here, like [org.review]'s.
	if cfg.Standard.MaxPipelineCycles < 1 {
		return fmt.Errorf("[standard].max_pipeline_cycles must be >= 1, got %d", cfg.Standard.MaxPipelineCycles)
	}
	if err := ValidateReviewer(cfg.Reviewer); err != nil {
		return err
	}

	// The local-only keys the scripts read: [standard].base_branch,
	// [plan_visual], and [verify]. Load has refused a ralph.toml that sets
	// one (checkLocalOnlyKeys), so a value here is the personal file's.
	return validateScriptValues(cfg)
}

// validateScriptValues checks the values of the local-only keys the scripts
// read, in this order: [standard].base_branch, [plan_visual].browser and
// opener, and [verify].base (plan 2026-10-30-script-local-config, D3). ""
// passes each, and is its default. The scripts put each value in double
// quotes, so a shell expands none of it; the checks refuse what is plainly
// wrong first, such as a value a command would read as an option. Each error
// names the key and the value. skip_branch_secret_scan needs no check here:
// toml.Unmarshal already refuses a value that is not a bool.
func validateScriptValues(cfg *Config) error {
	if b := cfg.Standard.BaseBranch; b != "" && (!baseBranchPattern.MatchString(b) || strings.HasPrefix(b, "-") || strings.Contains(b, "..")) {
		return fmt.Errorf(`[standard].base_branch %q must be "" or a branch name of A-Z, a-z, 0-9, '.', '_', '/', and '-' that does not start with '-' and has no ".."`, b)
	}
	if b := cfg.PlanVisual.Browser; b != "" && b != "none" && (!filepath.IsAbs(b) || strings.IndexFunc(b, unicode.IsControl) >= 0) {
		return fmt.Errorf(`[plan_visual].browser %q must be "", "none", or an absolute path with no control character (a "~/" is not expanded)`, b)
	}
	if o := cfg.PlanVisual.Opener; o != "" && !isScriptWord(o) {
		return fmt.Errorf(`[plan_visual].opener %q must be "", "none", or one command word with no white space or control character that does not start with '-'`, o)
	}
	if v := cfg.Verify.Base; v != "" && !isScriptWord(v) {
		return fmt.Errorf(`[verify].base %q must be "" or a git revision with no white space or control character that does not start with '-'`, v)
	}
	return nil
}

// isScriptWord reports whether s, a value a script passes to a command as one
// argument, has no white space or control character and does not start with
// '-', so the command can read it neither as two words nor as an option.
func isScriptWord(s string) bool {
	if strings.HasPrefix(s, "-") {
		return false
	}
	return strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
}

// ValidateReviewer checks the [reviewer] values, in the order of the keys:
// claude_effort must be one of reviewerClaudeEfforts, and each other key must
// match reviewerWordPattern, which also refuses "". Load runs it, and so does
// org's StartFeature on the values it writes into a feature org leader's
// task, which a caller may build without Load.
func ValidateReviewer(r ReviewerConfig) error {
	if err := checkReviewerWord("claude_model", r.ClaudeModel); err != nil {
		return err
	}
	if !slices.Contains(reviewerClaudeEfforts, r.ClaudeEffort) {
		return fmt.Errorf("[reviewer].claude_effort %q must be one of %s", r.ClaudeEffort, strings.Join(reviewerClaudeEfforts, ", "))
	}
	if err := checkReviewerWord("codex_model", r.CodexModel); err != nil {
		return err
	}
	return checkReviewerWord("codex_effort", r.CodexEffort)
}

// checkReviewerWord refuses value, the [reviewer] key's, unless it matches
// reviewerWordPattern.
func checkReviewerWord(key, value string) error {
	if reviewerWordPattern.MatchString(value) {
		return nil
	}
	return fmt.Errorf("[reviewer].%s %q must be non-empty and hold only A-Z, a-z, 0-9, '.', '_', ':', '@', '/', '+', and '-'", key, value)
}
