package org

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yoshpy-dev/ralph/internal/config"
	"github.com/yoshpy-dev/ralph/internal/org/driver"
)

// defaultSpawnTimeoutMS is applied when a caller passes TimeoutMS <= 0, so
// the saga always has a bounded context even if the CLI layer's own flag
// default is somehow bypassed.
const defaultSpawnTimeoutMS = 60000

// defaultAgentStartRetryInterval is the wait between AgentStart retry
// attempts when Org.AgentStartRetryInterval is unset (zero value). See
// agentStartWithRetry's doc comment for why this retry exists.
const defaultAgentStartRetryInterval = 500 * time.Millisecond

// defaultCodexModelObserveTimeout and defaultCodexModelObserveInterval
// bound observeCodexSpawnReceipt's poll when Org.CodexModelObserveTimeout/
// Org.CodexModelObserveInterval are unset (zero value): real-record
// measurements (plan Assumptions) put a codex session's first turn_context
// about 2.3-3.2s after spawn, so 8s at 500ms gives several polls of margin
// beyond the slowest observed case. Tests override both to tiny values so
// the not-found/timeout path stays fast.
const (
	defaultCodexModelObserveTimeout  = 8 * time.Second
	defaultCodexModelObserveInterval = 500 * time.Millisecond
)

// maxAgentStartAttempts bounds agentStartWithRetry's total AgentStart call
// count (including the first, non-retry attempt) so a herdr pane that never
// becomes ready cannot retry forever independent of the saga's own ctx
// deadline -- ctx cancellation/deadline is still the primary bound; this cap
// is a hard backstop under it.
const maxAgentStartAttempts = 20

// agentPaneBusyMarker is the literal substring the herdr adapter's error
// text carries when `agent start` is rejected because the target pane's
// shell is not ready yet (herdr code "agent_pane_busy"). Matching on this
// literal (rather than a typed sentinel) mirrors how the rest of this saga
// already treats herdr/agmsg errors -- see the HerdrClient doc comment.
const agentPaneBusyMarker = "agent_pane_busy"

// LeaderIdentity is the single, grep-able definition of the org's coordinating
// "leader" agmsg identity name (see .claude/rules/ralph/agent-messaging.md's "star
// topology" section). Every production call site that names or targets the
// leader identity (ensureLeaderJoined's Join, Spawn's HELLO Send TO field) must
// use this constant rather than a bare "leader" literal. Exported so
// internal/cli/org.go's newOrgStartCmd (`ralph org start`) can spawn the
// leader seat itself under SeatID == LeaderIdentity, Role == LeaderIdentity
// (design decision: "org start" = the leader-seat spawn sugar, see
// docs/plans/active/2026-08-02-org-runtime-lead.md) without a duplicate
// "leader" literal in that package.
const LeaderIdentity = "leader"

// defaultLeaderDriver is the driver ensureLeaderJoined uses to derive the leader
// identity's agmsg type (agmsgTypeForDriver) when SpawnParams.LeaderDriver is
// left unset -- matches the `ralph org spawn --leader-driver` flag's own
// default.
const defaultLeaderDriver = "claude"

// EventOrgWorkspaceCreated is an org-level event (SeatID empty) recorded
// whenever a herdr workspace is created for an org_id. Later spawns within
// the same org_id reuse the recorded PaneID (the workspace id) instead of
// calling Herdr.WorkspaceCreate again -- one workspace per org, with one tab
// whose panes are the org's seats (placeSeatPane) -- until an
// EventOrgWorkspaceClosed for that id follows.
const EventOrgWorkspaceCreated = "org_workspace_created"

// EventOrgWorkspaceClosed is the org-level event (SeatID empty, PaneID = the
// workspace id) Disband records once the org's workspace is closed, herdr
// reports it not found, or it is the caller's own workspace whose close
// Disband leaves to the caller (see DisbandResult.DeferredSelfWorkspaceID).
// Details say which. With Disband's Force it is also recorded for a close
// that failed. Spawn records it too, before it uses a workspace, for one
// herdr no longer knows or labels with something other than the org_id
// (resolveWorkspace). A spawn after it creates a new workspace. Like
// EventOrgWorkspaceCreated it is not a state event.
const EventOrgWorkspaceClosed = "org_workspace_closed"

// HerdrClient is the subset of driver.Herdr's methods the spawn saga and the
// send/wait/read/stop verbs need. Defined here (consumption side, per
// .claude/rules/ralph/architecture.md) rather than in internal/org/driver, so
// internal/org reaches herdr only through this interface and never runs the
// herdr CLI with exec.Command itself (it does run git, ralph-worktree.sh, a
// feature worktree's run-static-verify.sh and run-test.sh for the gate,
// osascript and `claude -p`; see the package comment in seat.go) --
// driver.Herdr satisfies this interface structurally. Wiring lives in internal/cli/org.go:
// driver.NewHerdr(runner, driver.SeatPaneEnv()...), with runner a
// driver.ExecRunner, is assigned directly to Org.Herdr.
type HerdrClient interface {
	// WorkspaceCreate returns the ids of the new workspace, of the tab
	// herdr makes with it, and of that tab's root pane
	// (driver.HerdrWorkspace). It adds the fixed entries every pane gets
	// (driver.Herdr's PaneEnv) and then extraEnv to the root pane's
	// environment. Spawn passes the seat's seatPaneExtraEnv (its
	// driver.PrimaryCLIEntry, then a claude seat's driver.ClaudeRetryEnv
	// entries), since the org's first seat runs in the root pane
	// (placeSeatPane); a headless director's start passes claudeRetryPaneEnv
	// of its driver, so a codex director's pane, and a claude one's with
	// [org].api_wait_minutes 0, gets the fixed entries only.
	WorkspaceCreate(ctx context.Context, cwd, label string, extraEnv ...string) (driver.HerdrWorkspace, error)
	// TabCreate adds extraEnv to the new pane's environment after the
	// fixed entries every pane gets (driver.Herdr's PaneEnv), and returns
	// the ids of the pane and its tab. Spawn calls it only for a workspace
	// that holds no pane of the org's seats (one an earlier version made,
	// after its seats stopped), with the seat's seatPaneExtraEnv; a
	// headless director's start does not call it.
	TabCreate(ctx context.Context, workspaceID, cwd, label string, extraEnv ...string) (driver.HerdrPaneRef, error)
	// PaneSplit runs `herdr pane split` on paneID in direction
	// (driver.HerdrSplitRight or driver.HerdrSplitDown), with the fixed
	// entries and then extraEnv in the new pane's environment, and returns
	// the ids of the new pane and its tab. PaneRename and TabRename set a
	// pane's or a tab's label, and PaneList lists the panes of a workspace
	// (driver.HerdrPane). An id herdr does not know comes back as an error
	// for which driver.IsNotFound is true.
	PaneSplit(ctx context.Context, paneID, direction, cwd string, extraEnv ...string) (driver.HerdrPaneRef, error)
	PaneRename(ctx context.Context, paneID, label string) error
	TabRename(ctx context.Context, tabID, label string) error
	PaneList(ctx context.Context, workspaceID string) ([]driver.HerdrPane, error)
	AgentStart(ctx context.Context, name, kind, paneID string, timeoutMS int, agentArgs []string) (string, error)
	AgentWait(ctx context.Context, target string, until []string, timeoutMS int) (string, error)
	PaneRead(ctx context.Context, paneID string, lines int) (string, error)
	PaneSendText(ctx context.Context, paneID, text string) error
	PaneSendKeys(ctx context.Context, paneID string, keys ...string) error
	// PaneClose and WorkspaceClose run `herdr pane close` / `herdr
	// workspace close` on an id the manifest recorded. An id herdr no
	// longer knows (already closed) comes back as an error for which
	// driver.IsNotFound is true; for any other failure it is false.
	PaneClose(ctx context.Context, paneID string) error
	WorkspaceClose(ctx context.Context, workspaceID string) error
	// PaneGet, TabGet and WorkspaceGet run `herdr pane get` / `herdr tab
	// get` / `herdr workspace get`: the ids of the tab and workspace that
	// hold a pane and the pane's label (driver.HerdrPane), and the label of
	// a tab or workspace. Stop and Disband read them before a C-c or a
	// close, to confirm a recorded id still names what spawn created (the
	// seat id on the pane, or on the tab of a seat in a tab of its own, and
	// the org_id on the workspace; see confirmSeatPane in verbs.go). An
	// unknown id comes back as an error for which driver.IsNotFound is true.
	PaneGet(ctx context.Context, paneID string) (driver.HerdrPane, error)
	TabGet(ctx context.Context, tabID string) (label string, err error)
	WorkspaceGet(ctx context.Context, workspaceID string) (label string, err error)
	// PaneListAll lists every pane of the herdr server, in every workspace
	// (`herdr pane list` with no --workspace), each with its cwd, and
	// ServerStop runs `herdr server stop`, which closes every pane of the
	// server and ends their processes. They are for `ralph org reseat
	// --restart-herdr`, which must find no pane but its org's seats before
	// it stops the server (spec 2026-11-20-org-reseat-restart-herdr, FR-2
	// to FR-4).
	PaneListAll(ctx context.Context) ([]driver.HerdrPane, error)
	ServerStop(ctx context.Context) error
}

// AgmsgClient is the subset of driver.Agmsg's methods the spawn saga and the
// send/stop/disband verbs need. See HerdrClient's doc comment for the
// interface-placement rationale.
type AgmsgClient interface {
	Send(ctx context.Context, team, from, to, message string) error
	// Join registers agentID (agmsg-native agmsgType, e.g. "claude-code" or
	// "codex") on team's roster at projectPath. The spawn saga calls this
	// twice per seat: once for the org's "leader" identity (idempotent,
	// best-effort -- see ensureLeaderJoined in Spawn) and once for the seat
	// itself (hard failure gate).
	Join(ctx context.Context, team, agentID, agmsgType, projectPath string) error
	// Leave removes agentID from team's roster (agmsg's `leave.sh TEAM
	// AGENT_ID`). Stop/Disband call this best-effort: a Leave failure is
	// recorded in the stopped event's Details but never fails the verb
	// outright. Leave -- not Despawn -- is the correct roster-removal verb
	// for a seat that joined via Join: despawn.sh only targets processes
	// agmsg itself spawned (it tracks a placement record Join never
	// creates), so it is a silent no-op for every seat this saga ever
	// registers (live-smoke-verified: leave.sh removes the member and
	// auto-deletes an emptied team; despawn.sh exits 0 without touching the
	// roster at all -- see plan "Implementation notes (deviations)", fourth
	// bullet).
	Leave(ctx context.Context, team, agentID string) error
}

// agmsgTypeForDriver maps a ralph driver name to the agmsg-native agent type
// string expected by join.sh's TYPE positional argument. Unknown drivers are
// passed through unchanged -- envelope validation (ValidateSpawnEnvelope)
// already gates driver names against [org].driver_pool before Spawn ever
// reaches this function, so "unknown" here means "a pool member this
// function hasn't been taught about yet", not "unvalidated input".
func agmsgTypeForDriver(driver string) string {
	switch driver {
	case "claude":
		return "claude-code"
	case "codex":
		return "codex"
	default:
		return driver
	}
}

// Clock abstracts time.Now so spawn/verb tests can inject deterministic
// timestamps. A nil Clock on Org falls back to time.Now.
type Clock func() time.Time

// Org bundles the manifest/receipt stores and driver clients needed by every
// `ralph org` verb: spawn saga (this file) and send/wait/read/stop/status/
// disband (verbs.go). internal/cli/org.go constructs one Org per command
// invocation and calls its methods -- it never touches ManifestStore,
// ReceiptStore, or the driver clients directly (thin flag parsing + wiring
// only).
type Org struct {
	Config   config.OrgConfig
	Manifest *ManifestStore
	Receipts *ReceiptStore
	Herdr    HerdrClient
	Agmsg    AgmsgClient
	Now      Clock
	// AgmsgHome is the agmsg home directory Agmsg runs its scripts from
	// (an AgmsgClient does not expose it). Spawn passes it to the role
	// prompt (RolePromptVars.AgmsgHome), so the leader's inbox commands and
	// the implementer's and reviewer's send.sh and history.sh commands use
	// the store ralph's agmsg calls write to. The CLI sets it to the same
	// driver.ResolveAgmsgHome value it gives driver.Agmsg's Home. Empty (the
	// field's default) means driver.ResolveAgmsgHome(""), the default home.
	AgmsgHome string
	// AgentStartRetryInterval overrides the wait between agent_pane_busy
	// retries in agentStartWithRetry. Zero (the field's default) means "use
	// defaultAgentStartRetryInterval" -- tests set this to a tiny value so
	// the retry-path tests run fast without an accompanying fake Clock.
	AgentStartRetryInterval time.Duration
	// SendEnterDelay overrides the wait between PaneSendText and
	// PaneSendKeys("Enter") in Send. Zero (the field's default) means "use
	// defaultSendEnterDelay" -- tests set this to a tiny value so send
	// tests run fast; SendParams.EnterDelayMS (when > 0) overrides this
	// per-call instead.
	SendEnterDelay time.Duration
	// SendSubmitConfirmTimeout overrides how long Send waits, after Enter,
	// to confirm the target seat left idle/done. Zero means "use
	// defaultSendSubmitConfirmTimeout".
	SendSubmitConfirmTimeout time.Duration
	// SendScreenReadGap overrides how long Send's screen check waits between
	// its two reads of the seat's pane, and SendScreenReserve how much of
	// --timeout-ms at most it keeps from herdr's first idle/done wait for
	// that check (send_fallback.go). Zero (the fields' default) means "use
	// defaultSendScreenReadGap / defaultSendScreenReserve" -- tests set tiny
	// values so the screen fallback runs fast.
	SendScreenReadGap time.Duration
	SendScreenReserve time.Duration
	// CodexSessionsDir overrides where observeCodexSpawnReceipt/
	// observeStopModelReceipt look for codex session records (see
	// codex_session.go's CodexSessionsDir). Empty (the field's default)
	// means "resolve from the environment at call time" -- CODEX_HOME if
	// set, else <os.UserHomeDir()>/.codex/sessions -- via this package's
	// own codexSessionsDir() method; see its doc comment for the
	// home-directory-unresolvable fallback. Tests set this to an empty
	// t.TempDir() so no test ever observes a developer's real ~/.codex.
	CodexSessionsDir string
	// CodexModelObserveTimeout and CodexModelObserveInterval override how
	// long and how often observeCodexSpawnReceipt polls
	// ObserveCodexEffectiveModel after a codex seat's spawn. Zero (the
	// fields' default) means "use defaultCodexModelObserveTimeout/
	// defaultCodexModelObserveInterval". Tests set both to tiny values so
	// the poll's not-found/timeout path runs fast.
	CodexModelObserveTimeout  time.Duration
	CodexModelObserveInterval time.Duration
	// DriverCallTimeout bounds each herdr / agmsg call Stop makes (the pane,
	// tab and workspace gets of the ownership check, the C-c, the pane
	// close, the agmsg Leave), each compensating call of a failed Spawn (the
	// C-c and the close of the pane it made, the agmsg Leave after a failed
	// HELLO), each workspace get and close Disband makes,
	// the gets and the close in CloseDeferredSelfPane /
	// CloseDeferredSelfWorkspace, each call of the watch's pulse cycle
	// (watch.go: the herdr agent gets, the agmsg Join, Send, and History,
	// and the real git status), each herdr call of `ralph org director
	// start` and `stop` and of start's cleanup (the workspace and tab
	// creates, the label gets, the C-c, and the pane and workspace closes;
	// the agent start has the start's own timeout), and on the launch_cmd
	// path the launch_cmd run and each ps read of the director's process
	// (readDirectorProcess), and each herdr call and ps read of
	// CheckDirector (the agent get, the label gets, and the reads of the
	// starter and of a launch cmd's process), one fresh deadline per call.
	// Zero (the field's default) means "use defaultDriverCallTimeout" --
	// tests set a tiny value so a call that never answers times out fast.
	DriverCallTimeout time.Duration
	// Getenv overrides how Stop, Disband and Spawn read the caller's herdr
	// environment (HERDR_PANE_ID and HERDR_WORKSPACE_ID, set by herdr inside
	// every pane; Spawn reads HERDR_PANE_ID in compensateStale, so it never
	// closes the pane that runs it). nil (the field's default) means
	// os.Getenv -- tests set it so the result does not depend on whether the
	// test process itself runs inside a herdr pane.
	Getenv func(string) string
	// Worktrees reads and makes the feature worktrees of StartFeature
	// (feature.go): the records and `ensure` of scripts/ralph-worktree.sh,
	// and the branch a worktree has checked out. The cleanup of a merged
	// feature worktree, by ralph org merge and ralph org cleanup
	// (cleanup.go), reads the record through it too and removes the
	// worktree, its branch, and the record with the script's `cleanup
	// --force-branch`. nil (the field's default) means the script-backed
	// implementation, scriptFeatureWorktrees; tests set a fake.
	Worktrees FeatureWorktrees
	// Inbox is the org inbox (inbox.go) Escalate records to and
	// NotifyInboxItem reads (escalate.go); WaitInbox and
	// WaitInboxForDirector (director_wait.go) read it too. nil means no
	// inbox: all four return an error.
	Inbox *InboxStore
	// EscalationsPath is the escalations.jsonl the inbox's human path
	// appends to (escalate.go), the same file `ralph org watch` writes:
	// EscalationsPathIn(<state dir>). Empty means no human-path record, so
	// an escalate is never reported as notified.
	EscalationsPath string
	// DesktopNotify overrides the inbox's best-effort desktop notification.
	// nil (the field's default) means osascript on darwin and no
	// notification elsewhere; tests set a stub so no test shows a real
	// notification.
	DesktopNotify EscalateFunc
	// InboxHintStateDir is the --state-dir that the inbox commands
	// (InboxCommand) named by the banner and the errors of Escalate and
	// NotifyInboxItem repeat. The `ralph org stop` commands that Spawn's
	// errors print for a seat left with an unfinished spawn repeat it too
	// (stopSeatCommand), so a feature org's leader, which names its ledger
	// with --state-dir, can run them as printed. The CLI sets it to the
	// resolved state dir only when the ledger was named with --state-dir; it
	// is empty otherwise, and the printed commands then carry no --state-dir
	// (InboxCommand's doc says why).
	InboxHintStateDir string
	// InboxPollInterval overrides how often WaitInbox and
	// WaitInboxForDirector read the inbox again while no item is open. Zero
	// (the field's default) means "use defaultInboxPollInterval" (1s) --
	// tests set a tiny value so a wait for an item that arrives later
	// returns fast.
	InboxPollInterval time.Duration
	// WatchGate is the watch gate (watchgate.go): Spawn, StartFeature, and
	// Send of a TASK call it before they write to the manifest or call herdr
	// or agmsg, and a non-nil error refuses them with nothing recorded. nil
	// (the field's default) means no check. The CLI sets it (NewWatchGate)
	// for spawn, start, and send only, so the other verbs work with no watch
	// running.
	WatchGate func() error
	// HerdrServerGate is the herdr server gate (herdrgate.go): Spawn (real
	// mode only) and StartFeature call it right after WatchGate, and
	// StartDirector (a start in herdr only, not one with
	// [org.director].launch_cmd) after its input checks and before its
	// first look at the current registration, each before it writes
	// anything or calls herdr or agmsg. A non-nil error refuses them with
	// nothing recorded (Spawn and StartFeature as SpawnOutcomeFailed). nil
	// (the field's default) means no check. The CLI sets it, to a gate that
	// starts `herdr server` when it is not running, for `ralph org start`
	// (with --plan and without), `ralph org spawn`, and
	// `ralph org director start` only.
	HerdrServerGate func() error
	// EscalateWatch is what Escalate (escalate.go) probes, when
	// Config.Director.Enabled is set, to decide whether a cross-org watch
	// will check the ack deadline of a new item: when it reports a watch
	// that accepts work (WatchAcceptsWork), the item is only recorded and
	// left to the director and that deadline; otherwise it is sent to the
	// human at once. nil (the field's default) means no watch, so every
	// item is sent at once. The CLI sets it to ProbeWatch on the ledger's
	// state dir for `ralph org escalate` only.
	EscalateWatch func() WatchLiveness
	// DirectorProcessReader overrides how a headless director's processes are
	// read by their pid (readDirectorProcess): the stop of a launch cmd and
	// start's cleanup (director_cmd.go), before they signal its process and
	// while they wait for it to end; StartDirector, which reads its own start
	// time to record as the starter (directorStarter); and CheckDirector
	// (director_check.go), which reads the starter of a starting registration
	// and the process of a running launch cmd (plan
	// 2026-10-18-org-director-liveness, D1 and D3). nil (the field's default)
	// means ReadDirectorProcess, which runs ps; tests set it to simulate a ps
	// that cannot be read or answers for pids no test started.
	DirectorProcessReader func(ctx context.Context, pid int) (DirectorProcess, error)
	// DirectorStopWait bounds how long stopDirectorProcess waits, after its
	// SIGTERM, for the director process of a launch cmd to end. Zero (the
	// field's default) means "use defaultDirectorStopWait" (10s) -- tests
	// set a short one so a process that ignores SIGTERM is reported fast.
	DirectorStopWait time.Duration
	// DirectorAgentLookPath overrides how StartDirector with
	// [org.director].launch_cmd finds the driver's agent, the binary herdr's
	// agent start runs for that kind ("claude" or "codex"), whose absolute
	// path the launch script execs. nil (the field's default) means
	// exec.LookPath in start's environment; tests set a fake agent.
	DirectorAgentLookPath func(file string) (string, error)
	// DirectorRalphExecutable overrides how that start finds the ralph whose
	// absolute path the launch script's check-in runs. nil (the field's
	// default) means os.Executable; tests point it at a wrapper that runs the
	// test binary as the check-in.
	DirectorRalphExecutable func() (string, error)
	// DirectorCheckInPollInterval overrides how often that start reads
	// director.jsonl again while it waits for the launch script's check-in.
	// Zero (the field's default) means "use
	// defaultDirectorCheckInPollInterval" (200ms) -- tests set a tiny value
	// so a check-in is seen fast.
	DirectorCheckInPollInterval time.Duration
	// ClaudeAgents reads the rows of `claude agents --json`, from which
	// readClaudeState (claude_state.go) takes a claude seat's own state. It
	// must return once its ctx ends, as driver.ListClaudeAgents does; the
	// deadline of one call is claudeAgentsCallTimeout (3 s), or
	// DriverCallTimeout when that is shorter. nil (the field's default)
	// means the state cannot be read, and then neither claude nor herdr is
	// called for it.
	ClaudeAgents func(ctx context.Context) ([]driver.ClaudeAgent, error)
	// directorCheckAfterRead is a test-only seam that CheckDirector
	// (director_check.go) runs after each read of the registration it
	// checks (version A, plan 2026-10-18-org-director-liveness, D3) and
	// before it reads ps or herdr, with that try's number (1 or 2), so a
	// test can land an event in between; nil means none.
	directorCheckAfterRead func(attempt int)
	// directorStartAfterCheck is a test-only seam that checkCurrentDirector
	// (director_start_cleanup.go) runs once CheckDirector has found the current
	// headless registration ended and before cleanUpEndedDirector cleans it
	// up, so a test can change director.jsonl after the check's read of
	// version A (plan 2026-10-18-org-director-liveness, D6); nil means none.
	directorStartAfterCheck func()
}

func (o *Org) now() string {
	nowFn := time.Now
	if o.Now != nil {
		nowFn = o.Now
	}
	return nowFn().UTC().Format(time.RFC3339)
}

func (o *Org) appendEvent(ev ManifestEvent) error {
	return o.Manifest.Append(ev)
}

// SpawnParams describes one `ralph org spawn` invocation.
type SpawnParams struct {
	OrgID  string
	SeatID string
	Role   string
	Driver string
	// Model is the seat's model; "" means the seat is launched without
	// --model, so its driver CLI runs its own default model.
	Model string
	// DriverFromRoleEntry says Driver came from Role's [org.role_models]
	// entry, not from --driver (ResolvedRoleModel.DriverFromRoleEntry,
	// which the CLI passes on). It changes only the wording of
	// ValidateSpawnEnvelope's refusal of a Driver outside [org].driver_pool,
	// which then names the role and its entry (plan
	// 2026-11-05-org-role-models, D9).
	DriverFromRoleEntry bool
	// Cwd is the seat's working directory. Spawn makes a relative one
	// absolute against the caller's working directory before herdr, agmsg or
	// the manifest see it (checkSpawnInput), so `--cwd .` means the directory
	// the command runs in, not the herdr server's.
	Cwd    string
	Prompt string
	// Scope is a free-text description of what this seat is allowed to
	// touch (e.g. a glob or a short prose description). It is not enforced
	// deterministically in this PR (see plan Non-goals -- that lands with
	// the PR④ Watchdog pulse layer); here it is (1) substituted into the
	// seat's role prompt template as {{SCOPE}} and (2) recorded on the
	// `spawned` manifest event's Details as "scope=<value>" so it is at
	// least auditable after the fact.
	Scope string
	// TimeoutMS is the deadline, in milliseconds, of the whole spawn, which
	// every herdr and agmsg step shares (defaultSpawnTimeoutMS when <= 0).
	// The compensation after a failed step runs on driverCallTimeout instead
	// (see failStepWithNote).
	TimeoutMS int
	DryRun    bool
	// AllowUnscoped bypasses the minimum control gate (AC-2b) that would
	// otherwise fail-closed an autonomous-mode spawn with an empty Scope --
	// see the gate check near the top of Spawn for the full rationale. Its
	// use is recorded on the spawned event's Details ("allow_unscoped=true")
	// so an unscoped autonomous seat stays auditable after the fact.
	AllowUnscoped bool
	// Reserve lists the paths, relative to the repo root, that this spawn
	// reserves for the org (plan 2026-10-08-org-limits-reserve): a path
	// ending in `/` is a directory, any other a file, `.` the whole repo
	// (NormalizeReservePaths, reserve.go). Only the leader seat
	// (SeatID == LeaderIdentity) may pass it, and it is optional. Spawn
	// normalizes it with the input checks and, under the manifest lock,
	// records it with Feature as the org's EventScopeReserved when the org
	// holds no reservation and no other running org's reservation overlaps it
	// (reservationDecision, reserve.go). The same set with the same Feature
	// again passes, a different set or a different Feature is refused, and the
	// reservation stays until the org is disbanded, also when the spawn fails
	// later. A non-empty Reserve satisfies the AC-2b gate like Scope does.
	Reserve []string
	// Feature is the split plan feature this spawn starts the org for
	// (FeatureBinding, reserve.go; plan 2026-10-09-org-feature-worktree), set
	// by `ralph org start --plan`; nil for every other spawn. It is recorded
	// in the same EventScopeReserved as Reserve, so it requires a non-empty
	// Reserve (and so the leader seat), and every field must pass
	// validateFeatureBinding; Spawn cleans Worktree with filepath.Clean. Both
	// checks are plain rejections before the manifest is read. Under the lock,
	// an org already bound passes only for the same paths and the same
	// binding, and an org that is running without a reservation refuses it
	// (reservationDecision).
	Feature *FeatureBinding
	// LeaderDriver is the driver (claude|codex) the org's coordinating "leader"
	// identity itself runs as -- independent of Driver, which names this
	// seat's own driver. It is only consulted by ensureLeaderJoined to pick
	// the agmsg type ("claude-code"/"codex") registered for the leader
	// identity on the team roster. Empty defaults to defaultLeaderDriver
	// ("claude"), matching the CLI flag's default.
	LeaderDriver string
	// Task is substituted into the seat's role prompt template as {{TASK}}
	// (RolePromptVars.Task, prompts.go). Only prompts/leader.md references
	// {{TASK}} today -- `ralph org start` (internal/cli/org.go's
	// newOrgStartCmd) is the only production caller that sets this field:
	// it passes its positional task argument straight through, or with
	// --plan the task featureLeaderTask (feature.go) builds from the split
	// plan. Every other --role spawn leaves it empty (harmless: an
	// unreferenced substitution is simply never used, same as Envelope
	// below).
	Task string
	// Note, when not "", goes at the end of the Details of the spawn's
	// `spawn_started` (which has no other Details) and `spawned`, after a
	// space (noteDetails): `ralph org reseat` passes `reseat=<id>` (Reseat,
	// reseat.go). "" leaves Details as they are.
	Note string
}

// SpawnOutcome classifies how a Spawn call concluded, so the CLI layer can
// choose exit code and message without re-deriving saga state.
type SpawnOutcome string

const (
	SpawnOutcomeRejected   SpawnOutcome = "rejected"
	SpawnOutcomeIdempotent SpawnOutcome = "idempotent"
	SpawnOutcomeSpawned    SpawnOutcome = "spawned"
	SpawnOutcomeFailed     SpawnOutcome = "failed"
)

// SpawnResult is Spawn's return value. Err is non-nil for Rejected and
// Failed outcomes (the CLI layer returns it so main() exits non-zero); it is
// nil for Idempotent and Spawned (exit 0).
type SpawnResult struct {
	Outcome SpawnOutcome
	Seat    SeatStatus
	Err     error
	// ModelReceipt is the Receipt this call appended, set on every path
	// that successfully appends one: the real spawn path's own observation,
	// reject()'s envelope-rejection receipt, and dryRunSpawn's dry-run
	// receipt all set it -- each only once its own Receipts.Append call has
	// actually succeeded, so this field never names a receipt that was
	// never persisted. It is the zero Receipt on every path that appends no
	// receipt at all, or whose append failed: an idempotent respawn, a
	// plain rejection that never reaches reject() (identifier validation, a
	// retired role name, the watch gate, another spawn holding the seat's
	// spawn lock, a retired ralph.toml key, a refused retry of a seat in
	// flight, a stale seat on the caller's own pane, a regate running on the
	// org; see Spawn's own doc comment), every
	// SpawnOutcomeFailed return, and a reject()/dryRunSpawn receipts-append
	// failure. The CLI layer reads this to decide whether to print the
	// codex model-mismatch warning (AC-6), without re-reading the receipts
	// file -- its gate (Honored=="false" AND a non-empty
	// ReportedEffectiveModel) is what keeps a rejection or dry-run receipt
	// (both honored=false/unknown with no reported model) from ever being
	// printed as a mismatch.
	ModelReceipt Receipt
}

// Spawn runs the full spawn saga described in
// docs/plans/active/2026-08-01-org-runtime-mechanism.md. For a non-dry-run
// call, the ordering is, in this order:
//  0. Input-only checks (identifier shape, the joined herdr agent-name
//     length, RetiredRoleInputErr, DirectorRoleInputErr (the director is
//     not a seat), Reserve: leader seat only, paths
//     normalized by NormalizeReservePaths, and Feature: only with Reserve,
//     fields checked by validateFeatureBinding): pure functions of the request,
//     run before the manifest is read, each a plain rejection with no
//     manifest event and no receipt. They run in dry-run mode too. A
//     non-empty Cwd is resolved against the caller's working directory at
//     the same point. The watch gate (Org.WatchGate, when set;
//     watchgate.go) runs right after them, also before the manifest is
//     read and in dry-run mode too, and its refusal is a plain rejection as
//     well (plan 2026-10-12-org-watch-gate, F1 and F3). Then, in real mode
//     only, the herdr server gate (Org.HerdrServerGate, when set;
//     herdrgate.go) runs; its refusal is SpawnOutcomeFailed, with nothing
//     recorded and no driver call (plan 2026-11-06-org-herdr-autostart, D1
//     and D2). After it, the seat's spawn lock (spawnLockName) is taken
//     with one attempt, before the manifest is read, and held until Spawn
//     returns: while another spawn of the same seat holds it, the spawn is
//     a plain rejection, with no driver call (plan
//     2026-10-22-seat-spawn-close, D5).
//  1. Idempotent early return: an already-spawned seat returns the existing
//     seat with no config-dependent validation attempted at all (so an
//     at-cap org can never reject a respawn-of-active-seat retry, a no-op
//     retry under the default autonomous mode can never be rejected by the
//     AC-2b scope gate below either -- see that gate's doc comment for the
//     fix this encodes -- and a retired [org.role_models] /
//     [org.permissions.roles] key, or an [org.roles] table, added after
//     the seat was spawned cannot reject the retry). With
//     Reserve, the reservation is decided before the seat is returned, and
//     when the seat is not active, max_orgs is decided before the
//     reservation (idempotentRespawn). The herdr server gate of step 0
//     still runs before this return, on purpose: it comes before any
//     manifest read (plan 2026-11-06-org-herdr-autostart, D1), and the
//     manifest read is what finds the seat. So a no-op respawn of an
//     already spawned seat asks it too: the CLI's gate reads the herdr
//     server's status (one read when a server runs) and starts a stopped
//     server, and a gate that fails makes the respawn SpawnOutcomeFailed
//     with nothing recorded.
//  2. ralph.toml retired-key check (retiredRoleConfigErr: an [org.roles]
//     table, LegacyRolesErr, then a renamed role's old name as a key): a
//     plain rejection (no `rejected` event, no receipt), run before
//     stale-seat compensation and every manifest write, so only a genuinely
//     new spawn attempt is refused for an old key.
//  3. Stateless envelope validation (ValidateSpawnEnvelope: driver_pool
//     membership, the model's characters; and permissionArgsForDriver:
//     driver + resolved permission mode) -- both are pure functions of
//     cfg+req, run before any external side effect (including stale-seat
//     compensation) is attempted, so an envelope-invalid request is always
//     a pure no-op.
//  4. AC-2b minimum control gate (the autonomous-mode --scope requirement)
//     -- also stateless, but checked after the idempotent return and the
//     envelope/permission checks above so it only ever applies to a
//     genuinely new spawn attempt. Steps 3 and 4 go through reject(),
//     except for a seat whose latest state event is in flight
//     (spawn_started or spawn_step): then a refusal is a plain rejection
//     (rejectUnlessInFlight; plan 2026-10-22-seat-spawn-close, D6), since a
//     `rejected`, a state event with no pane_id, would make the seat
//     inactive and put a pane left open out of reach of stop.
//  5. Stale-in-flight compensation: a stale seat (prior spawn_started/
//     spawn_step never resolved) is compensated (compensateStale: the
//     recorded pane confirmed as the seat's, then closed) and recorded
//     spawn_failed, and the manifest re-read, so it no longer counts toward
//     max_seats. A pane that cannot be confirmed or closed refuses the
//     spawn and leaves the seat active (spawn_close_failed).
//  6. The regate check (regateSpawnErr; plan 2026-10-16-org-regate, D9):
//     while a `ralph org regate` holds regate.lock with a marker naming
//     p.OrgID, the spawn is a plain rejection (no `rejected` event, no
//     receipt), before anything of a new life of the org is appended. Then
//     capacity validation (ValidateSpawnCapacity) against the recomputed
//     activeSeats, then the org-wide limits (ValidateOrgWideCapacity:
//     max_orgs for an org that is not running yet, max_total_seats), then,
//     with Reserve, the reservation (reservationDecision), all from the same
//     locked read (spawnCapacityErr). A reservation to record is appended as
//     EventScopeReserved right before spawn_started.
//  7. The checks of a seat in an org started for a split plan feature
//     (spawnFeatureSeatErr; plan 2026-10-12-org-plan-approval, AC7 and AC8),
//     from the same locked read, after step 6 and before the reservation and
//     spawn_started are appended: a seat other than the leader is refused
//     while the org has no active leader seat, and, in an org whose binding
//     RequiresApproval, an implementer while no approval of the org passes
//     checkAnyPlanApproved. Both read only the manifest (the mode is the one
//     start recorded, never o.Config) and go through reject() like steps 3,
//     4 and 6 (A6); a seat already spawned never reaches them, since step 1
//     returns it first.
//
// Only then does the saga proceed to (unless DryRun) the workspace/pane/
// agent/agmsg side effects with a spawn_started -> spawn_step* ->
// spawned|spawn_failed manifest trail and a tri-state model receipt. The
// seat's pane is made under the org's layout lock (placeSeatPane). A step
// failing after the spawn_step that recorded the pane closes the pane it
// made; when that close fails, spawn_close_failed replaces spawn_failed and
// the seat stays active (see failStepWithNote).
//
// The DryRun path (self-review Cycle-2 M-1 fix) runs steps 0, 2, 3, 4, 6,
// and 7 in the exact same order as the real path above: the input-only
// checks, retiredRoleConfigErr, ValidateSpawnEnvelope, then
// permissionArgsForDriver, then the AC-2b gate, then spawnCapacityErr and
// spawnFeatureSeatErr against the real events. It leaves out step 6's
// regate check: a dry run starts no life of the org, so a regate has
// nothing to exclude it from.
// Steps 1 and 5 have no dry-run analogue -- dry-run events are excluded
// from ActiveSeatCount/roster entirely, so there is no idempotent-respawn
// case to short-circuit and no stale-in-flight saga to detect or
// compensate. Because the two paths now check the same conditions in the
// same order, a request that fails more than one check (e.g. a driver
// outside driver_pool *and* a scope-less autonomous spawn) is rejected for
// the same first cause in both modes, so `--dry-run`'s predicted rejection
// matches what a real spawn of the same request would record, but for one
// case: for a seat whose latest state event is in flight, a real spawn
// that the envelope, permission or --scope check refuses records nothing
// and adds inFlightSeatErr's tail to the cause (rejectUnlessInFlight),
// while the dry run still records its dry-run `rejected` and an
// honored=false receipt and returns the plain cause.
//
// `ralph org start --plan` (StartFeature, feature.go) must not make a
// worktree for a spawn this would refuse, so it first runs step 0
// (checkSpawnInput, the watch gate, and the herdr server gate) and
// spawnPrecheckErr, which repeats steps 1 to 7 on an unlocked read without
// writing anything, all but the regate check, which StartFeature runs right
// after it. A change to the order or to a check of steps 1 to 7 must be made
// in spawnPrecheckErr too.
func (o *Org) Spawn(p SpawnParams) SpawnResult {
	// The input-only checks (step 0 above) run first, before any manifest
	// read or write; see checkSpawnInput. From here on p holds the
	// normalized Reserve and the cleaned Feature it returns.
	p, err := checkSpawnInput(p)
	if err != nil {
		return SpawnResult{Outcome: SpawnOutcomeRejected, Err: err}
	}
	// The watch gate (step 0 above) comes next, before the manifest read
	// and the dry-run branch, so a refusal records nothing and dry-run
	// predicts it.
	if err := o.checkWatchGate(); err != nil {
		return SpawnResult{Outcome: SpawnOutcomeRejected, Err: err}
	}
	// The herdr server gate (step 0 above) comes right after it, in real
	// mode only: a dry run asks herdr nothing, so it starts no herdr
	// server. Before the spawn lock and the manifest read, so a refusal
	// records nothing; failed, not rejected, since nothing is wrong with
	// the request (plan 2026-11-06-org-herdr-autostart, D2).
	if !p.DryRun {
		if err := o.checkHerdrServerGate(); err != nil {
			return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
		}
	}

	// resolvedPermMode is a pure function of cfg+role, computed once here so
	// every later consumer (the AC-2b gate, permissionArgsForDriver, the
	// spawned event's Details, dryRunSpawn) sees the same value. Computing it
	// does not itself decide anything -- the AC-2b gate check that used to
	// sit right here has moved: see autonomousScopeGateErr's doc comment for
	// why (PR① precedent: an idempotent early return must precede any
	// validation a no-op retry doesn't need). The herdr server gate above
	// runs before that return all the same, on purpose: plan
	// 2026-11-06-org-herdr-autostart (D1) puts it before any manifest read,
	// so a no-op retry of an active seat asks it too and fails when it fails
	// (step 1 of Spawn's doc).
	resolvedPermMode := ResolvePermissionMode(o.Config, p.Role)

	if p.TimeoutMS <= 0 {
		p.TimeoutMS = defaultSpawnTimeoutMS
	}

	// The seat's spawn lock (step 0 above) is taken here, before the first
	// manifest read, and held until Spawn returns on every path, the codex
	// model observation at the end included. So the in-flight records
	// Phase 1 below finds for the seat are always those of a spawn that has
	// returned or died (flock is released with the process), never those of
	// one still running, whose pane compensateStale would otherwise close.
	// One non-blocking attempt: a spawn of the seat that holds the lock makes
	// this a plain rejection, with nothing written and no driver call; a
	// retry once it has returned finds the seat it spawned and answers
	// idempotently. Spawns of other seats and orgs never wait on it. It is
	// always taken before the manifest lock, and nothing takes the two the
	// other way round. A dry run takes no lock: it writes only dry-run
	// events and compensates nothing.
	if !p.DryRun {
		lock, err := acquireHeldFileLock(filepath.Dir(o.Manifest.Path()), spawnLockName(p.OrgID, p.SeatID), "spawn", 0)
		if errors.Is(err, errFileLockHeld) {
			return SpawnResult{Outcome: SpawnOutcomeRejected, Err: fmt.Errorf("org: spawn: another ralph org spawn of seat %q in org_id %q is running; retry after it returns: %w", p.SeatID, p.OrgID, err)}
		}
		if err != nil {
			return SpawnResult{Outcome: SpawnOutcomeFailed, Err: fmt.Errorf("org: spawn: %w", err)}
		}
		defer func() { _ = lock.release() }()
	}

	rr, err := o.Manifest.Read()
	if err != nil {
		return SpawnResult{Outcome: SpawnOutcomeFailed, Err: fmt.Errorf("org: read manifest: %w", err)}
	}
	events := rr.Events

	if p.DryRun {
		// Dry-run mirrors the real path's ordering exactly (self-review
		// Cycle-2 M-1 fix): retiredRoleConfigErr, then
		// ValidateSpawnEnvelope, then permissionArgsForDriver, then the
		// AC-2b gate, then spawnCapacityErr (max_seats, the org-wide limits,
		// the reservation), then spawnFeatureSeatErr (the feature org's
		// leader and approval) -- the same first-cause-wins order the real
		// path's locked closure uses below, minus the two steps that have no
		// dry-run analogue (the idempotent early return and stale-in-flight
		// compensation; dry-run events are excluded from ActiveSeatCount/
		// roster entirely, so neither concept applies here). No manifest lock
		// is needed either -- dry-run events never count toward
		// [org].max_seats, the org-wide limits or the reservations, so two
		// concurrent dry-runs cannot race on them.
		//
		// The ralph.toml retired-key check (retiredRoleConfigErr) is a plain
		// rejection with no manifest event or receipt, unlike the checks
		// after it (those go through reject()). The real path runs it right
		// after its idempotent early return; dry-run has no idempotent case,
		// so first is the matching position.
		if err := retiredRoleConfigErr(o.Config); err != nil {
			return SpawnResult{Outcome: SpawnOutcomeRejected, Err: err}
		}
		req := SpawnRequest{OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver, Model: p.Model, DriverFromRoleEntry: p.DriverFromRoleEntry}
		if err := ValidateSpawnEnvelope(o.Config, req); err != nil {
			return o.reject(p, err)
		}
		// Permission-mode mapping validation (AC-2, codex fail-closed) runs
		// in dry-run too -- validate-then-record contract, same as the
		// envelope check just above. dryRunSpawn never calls AgentStart, so
		// the resolved args themselves are discarded; only the possible
		// error matters here.
		if _, err := permissionArgsForDriver(o.Config, p.Driver, resolvedPermMode); err != nil {
			return o.reject(p, err)
		}
		if err := autonomousScopeGateErr(p, resolvedPermMode); err != nil {
			return o.reject(p, err)
		}
		reserve, err := spawnCapacityErr(o.Config, p, req, events)
		if err != nil {
			return o.reject(p, err)
		}
		if err := spawnFeatureSeatErr(p, events); err != nil {
			return o.reject(p, err)
		}
		return o.dryRunSpawn(p, resolvedPermMode, reserve)
	}

	// The spawn's one deadline starts here, before Phase 1, so the time a
	// stale seat's compensateStale takes comes out of p.TimeoutMS
	// (--timeout-ms), although each of its calls is bounded by its own
	// driverCallTimeout (10 s) and not by this ctx.
	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(p.TimeoutMS)*time.Millisecond)
	defer cancel()

	// The idempotent/retired-key/envelope/permission/AC-2b-gate checks,
	// stale-in-flight detection, the regate check, the capacity check, the
	// feature org's checks, and the spawn_started append all run inside
	// withManifestLock:
	// this is the exact "read manifest -> ActiveSeatCount -> ValidateSpawn ->
	// appendEvent" window docs/tech-debt/README.md flagged as an unlocked
	// TOCTOU race ("max_seats is enforced across an unlocked read-then-append
	// window"). Two concurrent Spawn calls used to be able to both observe
	// the same activeSeats snapshot and both pass ValidateSpawnCapacity,
	// exceeding [org].max_seats; the flock in withManifestLock (lockfile.go)
	// now serializes this section across goroutines and processes on the
	// same host.
	//
	// Final locking shape (fixed self-review MEDIUM-3: the lock used to also
	// wrap compensateStale's herdr round trip, contradicting this very
	// comment and risking a concurrent spawn timing out on
	// manifestLockTimeout -- 5s -- behind compensation calls that each take
	// up to driverCallTimeout): when a stale in-flight seat is detected, the
	// lock below stops at that detection (no compensation, no capacity
	// check, no append) and releases; compensateStale's driver round trip
	// (the pane's gets, its C-c and its close) runs lock-free, under only
	// the seat's spawn lock, immediately after; a *second* withManifestLock
	// call then re-reads the manifest and runs the capacity check +
	// spawn_started append against that fresh, lock-held snapshot
	// (checkCapacityAndStart). A fresh read is required rather than reusing
	// the first lock's snapshot because compensateStale's own manifest write
	// happened without the lock held -- a concurrent spawn of another seat
	// could have raced in during that window (one of the same seat cannot
	// while this call holds the seat's spawn lock), so the capacity decision
	// must be made against a snapshot taken while the (re-acquired) lock is
	// held, preserving the same TOCTOU guarantee as the non-stale path below.
	// The manifest lock is never scoped over the workspace/agent/agmsg side
	// effects that follow Spawn's own locked section(s) -- per the plan's
	// rollout note, a long-running herdr/agmsg round trip (bounded by
	// p.TimeoutMS, up to defaultSpawnTimeoutMS) must not serialize every
	// concurrent spawn behind it. The seat's spawn lock is, but it only
	// keeps out a second spawn of that one seat, which it refuses at once.
	// The org's layout lock is held only while the seat's pane is made
	// (placeSeatPane), so spawns of one org's seats wait for each other
	// there, and spawns of other orgs do not.
	var existing *SeatStatus
	var early *SpawnResult
	// permArgs is set inside the locked closure below (permissionArgsForDriver's
	// success value) and consumed after the lock releases, when Spawn builds
	// AgentStart's agentArgs. It stays nil on any early-return path that
	// precedes its own assignment (idempotent respawn, retired-key or
	// envelope/permission rejection) -- none of those paths ever reach the
	// AgentStart call that would read it. The one early-return path that
	// runs *after* the assignment -- the AC-2b scope-gate rejection just
	// below it -- also never reaches AgentStart, so a non-nil permArgs on
	// that path is harmless: nothing reads it once Spawn has already
	// returned.
	var permArgs []string
	// staleExisting is set inside Phase 1's locked closure when the target
	// seat has a stale in-flight saga (a prior spawn_started/spawn_step that
	// never resolved) -- compensation is deferred to after Phase 1's lock
	// releases (see the doc comment above).
	var staleExisting *SeatStatus
	// spawnStartedAt is checkCapacityAndStart's own capture of the instant
	// (via o.nowTime(), the same clock o.now() formats onto the
	// spawn_started event's TS) it appended that event -- the codex
	// model-observation step far below needs this exact value to correlate
	// a codex session record with this spawn, not a fresh time.Now() taken
	// after the workspace/agent/agmsg round trip that follows. Set on
	// whichever of Phase 1/Phase 2 below actually appends spawn_started;
	// stays the zero value on every early-return path, which never reaches
	// the observation step.
	var spawnStartedAt time.Time
	req := SpawnRequest{OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver, Model: p.Model, DriverFromRoleEntry: p.DriverFromRoleEntry}

	// Phase 1 (locked): fresh read, idempotent/retired-key/envelope/permission
	// checks, and stale-in-flight *detection*. No herdr/agmsg call happens
	// while this lock is held.
	lockErr := withManifestLock(filepath.Dir(o.Manifest.Path()), func() error {
		// Fresh read while holding the lock: the outer `events`/`rr` read
		// above (taken before lock acquisition, and shared with the DryRun
		// branch) is not trustworthy for the capacity decision under
		// concurrency -- only a read taken while the lock is held is.
		rr, err := o.Manifest.Read()
		if err != nil {
			return fmt.Errorf("org: read manifest: %w", err)
		}
		events = rr.Events

		roster := Roster(events, RosterOptions{})
		for i := range roster {
			if roster[i].OrgID == p.OrgID && roster[i].SeatID == p.SeatID {
				e := roster[i]
				existing = &e
				break
			}
		}

		if existing != nil && existing.Event == EventSpawned {
			// AC-3: idempotent respawn of an already-spawned seat returns
			// the existing seat, exit 0, no new manifest events, no driver
			// calls -- checked and returned *before* envelope validation,
			// so an already-spawned seat can never be rejected by e.g.
			// max_seats pressure at the at-cap boundary. An idempotent
			// no-op must not be able to fail validation. A retry that
			// carries Reserve is the one exception: idempotentRespawn
			// decides the reservation (and, for a seat that is not active,
			// max_orgs) before returning the seat.
			r := o.idempotentRespawn(p, *existing, events)
			early = &r
			return nil
		}

		// The ralph.toml retired-key check (retiredRoleConfigErr) runs here,
		// right after the idempotent return and before stale-in-flight
		// detection/compensation and every manifest write: an old key in the
		// config must not turn a re-run of an already-spawned seat into a
		// rejection, but it must still refuse every new spawn. It is a plain
		// rejection like the input checks at the top of Spawn (not reject()),
		// so no `rejected` event and no receipt are written.
		if err := retiredRoleConfigErr(o.Config); err != nil {
			r := SpawnResult{Outcome: SpawnOutcomeRejected, Err: err}
			early = &r
			return nil
		}

		// Stateless envelope checks (driver_pool membership, the model's
		// characters) run before any external side effect -- including the
		// best-effort compensation below -- is attempted. Unlike the
		// capacity check, their outcome is a pure function of cfg+req and
		// cannot change as a result of compensating a stale seat, so a
		// request that fails here must be rejected with zero driver calls:
		// reject()'s "no external side effect was ever attempted" claim
		// only holds if this check runs first. For a seat in flight, this
		// check, the permission check and the AC-2b gate below refuse with
		// nothing written (rejectUnlessInFlight), so the seat keeps its
		// recorded pane for stop and for a later spawn's compensation.
		if err := ValidateSpawnEnvelope(o.Config, req); err != nil {
			r := o.rejectUnlessInFlight(p, existing, err)
			early = &r
			return nil
		}

		// Permission-mode mapping validation (AC-2, codex fail-closed) is
		// also a pure function of cfg+req (driver + the already-resolved
		// mode), so it runs alongside the envelope check above -- before any
		// external side effect, including the stale-seat compensation below.
		// permArgs (captured in the enclosing function scope) survives past
		// this closure for the AgentStart argv construction further down in
		// Spawn.
		args, permErr := permissionArgsForDriver(o.Config, p.Driver, resolvedPermMode)
		if permErr != nil {
			r := o.rejectUnlessInFlight(p, existing, permErr)
			early = &r
			return nil
		}
		permArgs = args

		// AC-2b minimum control gate (Codex advisory 1): an autonomous-mode
		// seat runs its driver with no interactive permission dialog at all
		// (permissionArgsForDriver's bypassPermissions) -- --scope is the
		// only thing left standing between "autonomous" and "unrestricted".
		// A scope-less autonomous spawn is fail-closed here, unless the
		// caller explicitly opts out via AllowUnscoped (recorded on the
		// spawned event's Details below so its use stays auditable).
		//
		// This check runs *after* the idempotent early return and the
		// envelope/permission checks above, but *before* stale-in-flight
		// detection and the capacity check below -- cross-review triage
		// fix (docs/reports/cross-review-triage-org-runtime-lead.md,
		// ACTION_REQUIRED #1): this gate used to sit before Spawn's manifest
		// read entirely, ahead of the idempotent check further up in this
		// closure, so a bare retry of `spawn` for an already-spawned seat
		// (no new autonomous seat being created at all) was rejected by this
		// gate before it ever reached the idempotent return above -- the
		// exact same idempotent-vs-validation ordering bug PR① fixed for
		// envelope validation (see this func's own doc comment, item 1).
		// A no-op respawn of an existing active seat needs no --scope, so
		// the gate must never be reachable before the idempotent return has
		// had a chance to fire.
		//
		// Routed through reject() (self-review LOW finding), same as every
		// other envelope-validation rejection: a `rejected` manifest event
		// plus an honored=false receipt are appended, so an autonomous leader
		// that retry-loops unscoped spawns for a genuinely new seat leaves a
		// visible trace in `ralph org report`'s timeline instead of none.
		// No spawn_started is ever written for this path (reject() never
		// appends one), so a rejected attempt still cannot count toward
		// [org].max_seats or leave a stale saga behind -- only the audit
		// trail changed, not the fail-closed semantics. A seat in flight is
		// the exception: rejectUnlessInFlight writes nothing for it.
		if err := autonomousScopeGateErr(p, resolvedPermMode); err != nil {
			r := o.rejectUnlessInFlight(p, existing, err)
			early = &r
			return nil
		}

		if existing != nil && spawnInFlight(existing.Event) {
			// Stale in-flight saga from a prior crashed/interrupted spawn
			// (never a running one: this call holds the seat's spawn lock):
			// record it for lock-free compensation right after this closure
			// returns, then let Phase 2 (below) re-acquire the lock for a
			// fresh capacity check + append -- see the doc comment above
			// Phase 1 for why compensation itself must not run in here.
			e := *existing
			staleExisting = &e
			return nil
		}

		early, spawnStartedAt = checkCapacityAndStart(o, p, req, events)
		return nil
	})
	if lockErr != nil {
		return SpawnResult{Outcome: SpawnOutcomeFailed, Err: fmt.Errorf("org: manifest lock: %w", lockErr)}
	}
	if early != nil {
		return *early
	}

	if staleExisting != nil {
		// Lock-free: compensate the stale seat (compensateStale: confirm its
		// recorded pane, then the C-c and the close) and mark it
		// spawn_failed. When the pane can be neither confirmed nor closed,
		// or it is the caller's own, compensateStale refuses this spawn and
		// Spawn returns its result here, before Phase 2.
		if r := o.compensateStale(p, *staleExisting); r != nil {
			return *r
		}
		afterStaleCompensation()

		// Phase 2 (locked): re-read post-compensation and re-run BOTH checks
		// that could have gone stale during the lock-free compensate window
		// above (self-review Cycle-2 M-2 fix):
		//   - idempotency: a racer's Spawn call for this exact seat that
		//     takes no spawn lock (an older ralph binary) could have
		//     completed a full saga while our lock was
		//     released for compensateStale's herdr round trip. Phase 1's
		//     EventSpawned early return only guards against a racer that
		//     was already spawned *before* our own Phase 1 read -- it says
		//     nothing about a racer finishing in the window between our
		//     Phase 1 release and this re-acquire. Re-scanning the fresh
		//     roster here for that same EventSpawned terminus and returning
		//     Idempotent, instead of falling through to
		//     checkCapacityAndStart, is what stops this call from
		//     appending a second spawn_started on top of an already-
		//     spawned seat.
		//   - capacity: unchanged from before -- the now-terminal stale
		//     seat no longer counts toward activeSeats, so
		//     checkCapacityAndStart runs the same capacity check +
		//     spawn_started append Phase 1 would have run had no stale seat
		//     been in the way.
		// A racer whose own saga is still in-flight (spawn_started/
		// spawn_step) needs no extra handling here: ActiveSeatCount already
		// counts that roster entry as active, so checkCapacityAndStart's
		// capacity check already treats it correctly, exactly as it would
		// for any other in-flight seat. And if the fresh read instead shows
		// our target seat is no longer stale because a racer's own
		// compensateStale already resolved it (event == spawn_failed), no
		// duplicate spawn_failed is at risk from this closure: it never
		// appends one -- only the idempotent check above and
		// checkCapacityAndStart's reject()/spawn_started path below do --
		// so re-validating "still stale" here requires no action beyond the
		// idempotent check itself.
		lockErr = withManifestLock(filepath.Dir(o.Manifest.Path()), func() error {
			rr2, err := o.Manifest.Read()
			if err != nil {
				return fmt.Errorf("org: read manifest: %w", err)
			}
			events = rr2.Events

			roster := Roster(events, RosterOptions{})
			for i := range roster {
				if roster[i].OrgID == p.OrgID && roster[i].SeatID == p.SeatID {
					if roster[i].Event == EventSpawned {
						r := o.idempotentRespawn(p, roster[i], events)
						early = &r
						return nil
					}
					break
				}
			}

			early, spawnStartedAt = checkCapacityAndStart(o, p, req, events)
			return nil
		})
		if lockErr != nil {
			return SpawnResult{Outcome: SpawnOutcomeFailed, Err: fmt.Errorf("org: manifest lock: %w", lockErr)}
		}
		if early != nil {
			return *early
		}
	}

	// The seat's pane: placeSeatPane picks the org's workspace or makes one,
	// makes the pane in it, records it in a spawn_step, and labels it with
	// the seat id, under the org's layout lock (plan
	// 2026-11-06-org-herdr-single-tab, D1 to D3, D5 and D6).
	paneID, failed := o.placeSeatPane(ctx, p)
	if failed != nil {
		return *failed
	}

	// team is computed here (rather than after AgentStart, as PR① had it)
	// because RenderRolePrompt needs it for the {{TEAM}} substitution below
	// -- agmsgTeam is a pure function of OrgID, so moving it earlier has no
	// observable effect on the agmsg steps further down.
	team := agmsgTeam(p.OrgID)

	// AC-4: a known --role expands the embedded template (leader.md /
	// implementer.md / reviewer.md) into the initial prompt;
	// --prompt, if also given, is appended after it. An unknown role leaves
	// initialPrompt as plain --prompt (possibly empty) -- no error, no
	// fallback template. Task and Envelope are only referenced by
	// prompts/leader.md today, AgmsgHome by prompts/leader.md,
	// implementer.md, and reviewer.md, and Driver and Model by
	// prompts/reviewer.md; every other template ignores them. Driver and
	// Model are p.Driver and p.Model, the driver AgentStart starts the seat
	// with and the model it passes as --model below (plan
	// 2026-11-22-org-xreview-own-model, AC4).
	initialPrompt := p.Prompt
	rendered, ok, err := RenderRolePrompt(p.Role, RolePromptVars{
		OrgID: p.OrgID, SeatID: p.SeatID, Team: team, Role: p.Role, Scope: p.Scope,
		Task: p.Task, Envelope: EnvelopeSummary(o.Config), AgmsgHome: o.AgmsgHome,
		Driver: p.Driver, Model: p.Model,
	})
	if err != nil {
		return o.failStep(p, "agent_start", err, nil, paneID)
	}
	if ok {
		if p.Prompt != "" {
			initialPrompt = rendered + "\n\n" + p.Prompt
		} else {
			initialPrompt = rendered
		}
	}

	// AC-4 deviation (see plan "Implementation notes (deviations)", second
	// bullet): real herdr (v0.7.5) rejects any agent argument containing a
	// newline, and long single-line arguments are also unsafe to assume safe
	// -- so a prompt that trips needsPromptFile is written to
	// <state-dir>/prompts/<org_id>_<seat_id>.md and only a short one-line
	// pointer is passed as the agent arg. The write happens here, strictly
	// before AgentStart, so a write failure never reaches the driver at all.
	//
	// AC-2: permArgs (resolved+validated above, inside the locked closure)
	// come first, then --model, then the prompt (if any) -- a deterministic
	// order the argv tests assert on exactly. A guarded-mode seat has
	// permArgs == nil, so agentArgs starts out identical to pre-permission-
	// mode behavior. A workspace-write codex leader seat whose cwd does not
	// contain the state dir (the manifest store's directory, as in
	// promptFilePath) also gets codexWritableRootArgs' --add-dir right after
	// permArgs, still before --model (plan 2026-10-07-org-state-dir-common,
	// AC8), and so does a reviewer seat of a feature org, which runs
	// `ralph org gate` at the leader's TASK (plan
	// 2026-10-26-reviewer-runs-gate, D5). Whether the org is a feature org
	// comes from events, the read taken under the manifest lock above (the
	// same events spawnFeatureSeatErr checked); other roles, and the reviewer
	// of an org with no feature binding, never get it. A model of "" passes
	// no --model at all, so the driver CLI runs its own default model (plan
	// 2026-11-05-org-role-models, D5).
	agentArgs := append([]string{}, permArgs...)
	featureOrg := ActiveFeature(events, p.OrgID) != nil
	agentArgs = append(agentArgs, codexWritableRootArgs(p.Role, p.Driver, resolvedPermMode, p.Cwd, filepath.Dir(o.Manifest.Path()), featureOrg)...)
	if p.Model != "" {
		agentArgs = append(agentArgs, "--model", p.Model)
	}
	agentStartedDetails := "agent_started"
	// promptPath is hoisted to this outer scope (rather than declared
	// inside the needsPromptFile branch below, as before) because the
	// codex model-observation step far below needs it too, to correlate a
	// codex session record with this exact spawn (AC-2c: a seat with no
	// role-prompt file at all -- prompt passed inline, or none -- has
	// nothing to correlate a session record with, so it stays ""). It is
	// also embedded in agentStartedDetails below via
	// codexPromptFileDetailsPrefix, the same constant Stop's own
	// correlation (verbs.go's codexSpawnCorrelation) parses back out of
	// the persisted spawn_step Details, so the two call sites cannot drift
	// out of sync with each other.
	var promptPath string
	if initialPrompt != "" {
		if needsPromptFile(initialPrompt) {
			var perr error
			promptPath, perr = o.promptFilePath(p.OrgID, p.SeatID)
			if perr != nil {
				return o.failStep(p, "prompt_file", perr, nil, paneID)
			}
			if err := writePromptFile(promptPath, initialPrompt); err != nil {
				return o.failStep(p, "prompt_file", err, nil, paneID)
			}
			agentArgs = append(agentArgs, PromptFilePointer(promptPath))
			agentStartedDetails = codexPromptFileDetailsPrefix + promptPath
		} else {
			agentArgs = append(agentArgs, initialPrompt)
		}
	}
	retries, err := o.agentStartWithRetry(ctx, herdrAgentName(p.OrgID, p.SeatID), p.Driver, paneID, p.TimeoutMS, agentArgs)
	if err != nil {
		// Carry the retry count into the failure's Details too (not just the
		// success path below) -- agentStartWithRetry already computed it, so
		// this is a cheap addition that answers "how many attempts were made
		// before this gave up" for a failed spawn, not only a successful one.
		return o.failStepWithNote(p, "agent_start", err, ctx.Err(), paneID, "", fmt.Sprintf("agent_start_retries=%d", retries))
	}
	if retries > 0 {
		// This must stay the LAST thing appended to agentStartedDetails:
		// promptPathFromAgentStartedDetails (verbs.go) strips this suffix
		// only when it runs to the very end of the string. A field added
		// after this point would silently become part of the "path"
		// codexSpawnCorrelation recovers at Stop time, breaking the
		// recovered pointer sentence's match against the session record
		// the same way an unstripped suffix once did. A future field
		// belongs before `prompt_file=` instead.
		agentStartedDetails = fmt.Sprintf("%s %s%d", agentStartedDetails, codexAgentStartRetriesDetailsSuffixKey, retries)
	}
	if err := o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnStep,
		PaneID: paneID, Details: agentStartedDetails,
	}); err != nil {
		return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
	}

	// leaderSelfSpawn is true exactly when this Spawn call's own SeatID is the
	// leader identity itself: `ralph org start` (internal/cli/org.go's
	// newOrgStartCmd) spawns SeatID == LeaderIdentity, Role == LeaderIdentity by
	// design ("org start" = the leader-seat spawn sugar, see
	// docs/plans/active/2026-08-02-org-runtime-lead.md, "Design decisions").
	// In that one case, the seat Join call just below IS the leader-identity
	// join -- there is no separate coordinating identity to announce to --
	// so a preceding ensureLeaderJoined call would just re-join the exact same
	// identity a moment later, and a HELLO from leader announcing itself to
	// leader would violate the star topology's single-coordinator premise
	// (.claude/rules/ralph/agent-messaging.md: every non-leader seat addresses
	// TO: leader; leader has no "TO: leader" of its own). Both steps are skipped
	// only for this case; every other --role spawn still gets both,
	// unchanged.
	leaderSelfSpawn := p.SeatID == LeaderIdentity

	var leaderJoinNote string
	if !leaderSelfSpawn {
		note, err := o.ensureLeaderJoined(ctx, p, team, paneID)
		if err != nil {
			return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
		}
		leaderJoinNote = note
	}

	if err := o.Agmsg.Join(ctx, team, p.SeatID, agmsgTypeForDriver(p.Driver), p.Cwd); err != nil {
		return o.failStep(p, "agmsg_join", err, ctx.Err(), paneID)
	}
	joinedDetails := "agmsg_joined"
	if leaderSelfSpawn {
		joinedDetails = "agmsg_joined leader_self=true"
	}
	if err := o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnStep,
		PaneID: paneID, AgmsgTeam: team, Details: joinedDetails,
	}); err != nil {
		return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
	}

	if !leaderSelfSpawn {
		// AC-11: the HELLO body must itself be protocol.ValidateText-conformant
		// (see TestSpawn_HelloMessage_IsProtocolConformant) -- HELLO does not
		// require TASK_ID, so a TYPE header plus these fields alone is valid.
		msg := fmt.Sprintf("TYPE: HELLO\nSEAT: %s\nROLE: %s\nORG_ID: %s", p.SeatID, p.Role, p.OrgID)
		if err := o.Agmsg.Send(ctx, team, p.SeatID, LeaderIdentity, msg); err != nil {
			// tech-debt (docs/tech-debt/README.md, "spawn の agmsg_announce(HELLO
			// send)失敗パスの補償..."): the seat's own Join already succeeded by
			// this point, so a failed HELLO announce must not leave a stale
			// roster entry behind -- best-effort Leave it back out, and record
			// the outcome in spawn_failed's Details alongside the leader-join note
			// so both compensation steps stay auditable from the manifest alone.
			// The Leave comes first, then the pane's C-c and close (plan
			// 2026-10-22-seat-spawn-close, D4), each under its own
			// driverCallTimeout deadline: a HELLO that timed out may still
			// have reached the leader, and the pane is closed all the same.
			// The spawn's ctx is read before the Leave, which may outlast
			// what was left of the deadline (see failStepWithNote).
			deadlineErr := ctx.Err()
			leaveNote := o.compensateLeave(team, p.SeatID)
			return o.failStepWithNote(p, "agmsg_announce", err, deadlineErr, paneID, team, fmt.Sprintf("leader_join=%s leave=%s", leaderJoinNote, leaveNote))
		}
		if err := o.appendEvent(ManifestEvent{
			TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnStep,
			PaneID: paneID, AgmsgTeam: team, Details: "agmsg_announced",
		}); err != nil {
			return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
		}
	}

	// Scope/AllowUnscoped/permission_mode have no dedicated ManifestEvent
	// field: they are recorded as free-text fragments in Details (see
	// spawnedEventDetails) so they stay auditable without a manifest schema
	// change. permission_mode is always present (AC-2b); scope/
	// allow_unscoped are present only when the corresponding param was set.
	spawnedDetails := spawnedEventDetails(p, resolvedPermMode)
	// herdr_agent_name is persisted here (tech-debt, docs/tech-debt/
	// README.md, "The herdr agent name is derived at every call site...
	// instead of being persisted"): PaneID already gets this treatment
	// ("herdr external id, persisted as soon as known" -- manifest.go). A
	// future change to herdrAgentName's naming convention now orphans no
	// existing seat: verbs.go's Send prefers this recorded value and only
	// falls back to re-deriving it for pre-existing (legacy) events.
	agentName := herdrAgentName(p.OrgID, p.SeatID)
	if err := o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawned,
		Role: p.Role, Driver: p.Driver, Model: p.Model, Worktree: p.Cwd,
		PaneID: paneID, AgmsgTeam: team, HerdrAgentName: agentName, Details: spawnedDetails,
	}); err != nil {
		return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
	}

	// The model receipt is built after `spawned`, before it is appended:
	// for a codex seat with a role-prompt file, observeCodexSpawnReceipt
	// polls ObserveCodexEffectiveModel (codex_session.go) against
	// spawnStartedAt, up to o.codexModelObserveTimeout() -- see its own
	// doc comment for the full true/false/unknown decision table (plan
	// AC-2/AC-2b/AC-2c). Every other seat (claude, or a codex seat with no
	// role-prompt file to correlate) keeps today's receipt text exactly.
	receipt := Receipt{OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver, CommandedModel: p.Model}
	if p.Driver == "codex" {
		receipt = o.observeCodexSpawnReceipt(ctx, receipt, promptPath, spawnStartedAt)
	} else {
		receipt.Honored = HonoredUnknown
		receipt.Reason = "interactive session; effective model not yet observable"
	}
	receipt.TS = o.now()
	if err := o.Receipts.Append(receipt); err != nil {
		return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
	}

	return SpawnResult{Outcome: SpawnOutcomeSpawned, Seat: SeatStatus{
		OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver, Model: p.Model,
		Worktree: p.Cwd, PaneID: paneID, AgmsgTeam: team, HerdrAgentName: agentName,
		Event: EventSpawned, Active: true,
	}, ModelReceipt: receipt}
}

// checkSpawnInput runs Spawn's input-only checks (step 0 of its doc comment)
// on p and returns p with Reserve normalized, Feature pointing at a copy
// with Worktree cleaned, and a non-empty Cwd resolved against the caller's
// working directory (mustAbs, statedir.go). The checks are pure functions of
// the request, so every error is a plain rejection: Spawn returns it with no
// manifest event and no receipt, in dry-run and real mode alike. Resolving
// Cwd reads the process's working directory but never refuses a spawn.
// StartFeature (feature.go) runs it too, before it makes a worktree; its Cwd
// is already absolute.
func checkSpawnInput(p SpawnParams) (SpawnParams, error) {
	// Identifier shape validation runs first, before any manifest read or
	// write and before any path is derived from p.OrgID/p.SeatID (see
	// promptFilePath below). An invalid id is a plain rejection: no
	// `rejected` manifest event is appended for it (unlike envelope
	// validation failures further down, via reject()) because a value that
	// fails this check must never be written into the manifest as if it
	// were a real seat identifier.
	if err := ValidateIdentifier("org_id", p.OrgID); err != nil {
		return p, err
	}
	if err := ValidateIdentifier("seat_id", p.SeatID); err != nil {
		return p, err
	}
	// herdrAgentName joins org_id and seat_id with a single `_` separator
	// (len(org)+1+len(seat)); herdr's live-probed agent-name limit is 32
	// characters, so a combination that individually passes
	// identifierPattern (max 30 chars each) can still overflow herdr's
	// limit once joined. Reject that combination here, before any manifest
	// write, the same way an individually-invalid id is rejected above.
	if n := len(p.OrgID) + 1 + len(p.SeatID); n > maxHerdrAgentNameLen {
		return p, fmt.Errorf(
			"org: combined org_id+seat_id length %d exceeds herdr's %d-character agent-name limit (org_id=%q seat_id=%q)",
			n, maxHerdrAgentNameLen, p.OrgID, p.SeatID,
		)
	}
	// A retired role name in the request (retiredRoles, prompts.go: a
	// renamed role's old name as --role or --id, or a removed role spawned
	// with no --prompt) is a plain rejection too, for the same reason as the
	// identifier checks above: it is a property of the input alone. It runs
	// before ResolvePermissionMode and the manifest read, so neither a
	// `rejected` event nor a receipt is written, in dry-run and real mode
	// alike. `ralph org start` spawns through here, so it is covered by the
	// same check. The ralph.toml half of the guard (retiredRoleConfigErr)
	// depends on the config instead and does NOT run here: it runs after the
	// idempotent early return (real path) or first in the dry-run branch, so
	// re-running an already-spawned seat under such a config stays a no-op.
	if err := RetiredRoleInputErr(p.Role, p.SeatID, p.Prompt); err != nil {
		return p, err
	}
	// The director role is refused the same way, as a plain rejection with
	// no manifest event, no receipt, and no herdr call: the director is not
	// a seat (DirectorRoleInputErr).
	if err := DirectorRoleInputErr(p.Role); err != nil {
		return p, err
	}
	// Reserve is input too: the org's reservation is taken by its leader seat
	// only, and its paths must follow NormalizeReservePaths' rules. Both are
	// plain rejections like the checks above. From here on p.Reserve holds
	// the normalized paths, so every later comparison and record uses them.
	if len(p.Reserve) > 0 {
		if p.SeatID != LeaderIdentity {
			return p, fmt.Errorf(
				"org: only the %s seat reserves paths for its org; seat_id %q cannot (spawn it without reserve paths)",
				LeaderIdentity, p.SeatID,
			)
		}
		reserve, err := NormalizeReservePaths(p.Reserve)
		if err != nil {
			return p, err
		}
		p.Reserve = reserve
	}
	// Feature is input as well: it is recorded with the reservation, so it
	// needs Reserve (which in turn needs the leader seat), and its fields
	// must fit the record. p.Feature then points at a copy with Worktree
	// cleaned, so the caller's value is not changed.
	if p.Feature != nil {
		if len(p.Reserve) == 0 {
			return p, fmt.Errorf(
				"org: a split plan feature is recorded with the org's reservation, so seat_id %q cannot be spawned for one without reserve paths",
				p.SeatID,
			)
		}
		if err := validateFeatureBinding(*p.Feature); err != nil {
			return p, err
		}
		feature := *p.Feature
		feature.Worktree = filepath.Clean(feature.Worktree)
		p.Feature = &feature
	}
	// A relative Cwd is made absolute here, against the caller's working
	// directory, before herdr, agmsg or the manifest see it: herdr would
	// resolve it against its server's own cwd, and watch runs `git status`
	// in the recorded worktree from wherever watch runs. An absolute Cwd is
	// only cleaned, and an empty one is left empty.
	if p.Cwd != "" {
		p.Cwd = mustAbs(p.Cwd)
	}
	return p, nil
}

// spawnPrecheckErr returns the error a real Spawn of p would refuse it with
// against events, or nil when Spawn would go on to its driver calls, and
// writes nothing. StartFeature (feature.go) runs it on an unlocked read
// before it makes a worktree, so a start that Spawn would refuse makes none.
// p must already have passed checkSpawnInput.
//
// It runs the checks of Spawn's locked sections (steps 1 to 7 of Spawn's doc
// comment) in their order: for a seat that is already spawned only
// idempotentRespawnDecision, the decision of the idempotent return;
// otherwise retiredRoleConfigErr, ValidateSpawnEnvelope,
// permissionArgsForDriver, autonomousScopeGateErr, spawnCapacityErr and
// spawnFeatureSeatErr (which passes the leader seat StartFeature spawns).
// For a seat in flight, the refusals of the envelope, permission and
// --scope checks carry inFlightSeatErr's words, as Spawn's do, with the
// stop command repeating hintStateDir (the caller's Org.InboxHintStateDir).
// A stale in-flight seat is counted as compensateStale leaves it once
// compensated (one more `spawn_failed`), since Spawn decides capacity on its
// read after that compensation. compensateStale can also refuse the spawn (a pane it
// can neither confirm nor close, or the caller's own), which only herdr and
// the environment tell, so Spawn can refuse a stale seat after this
// pre-check passed. Step 6's regate check reads regate.lock, not events, so
// it is not here: StartFeature runs regateSpawnErr right after this. Spawn
// decides again under the lock, so the two can otherwise differ only when
// another spawn changes the manifest in between.
// TestSpawnPrecheckErr_MatchesSpawn runs both on the same ledgers.
func spawnPrecheckErr(cfg config.OrgConfig, p SpawnParams, events []ManifestEvent, hintStateDir string) error {
	seat, found := seatFromEvents(events, p.OrgID, p.SeatID)
	if found && seat.Event == EventSpawned {
		_, err := idempotentRespawnDecision(cfg, p, seat, events)
		return err
	}
	if err := retiredRoleConfigErr(cfg); err != nil {
		return err
	}
	inFlight := found && spawnInFlight(seat.Event)
	refuse := func(cause error) error {
		if inFlight {
			return inFlightSeatErr(p, seat, cause, hintStateDir)
		}
		return cause
	}
	req := SpawnRequest{OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver, Model: p.Model, DriverFromRoleEntry: p.DriverFromRoleEntry}
	if err := ValidateSpawnEnvelope(cfg, req); err != nil {
		return refuse(err)
	}
	mode := ResolvePermissionMode(cfg, p.Role)
	if _, err := permissionArgsForDriver(cfg, p.Driver, mode); err != nil {
		return refuse(err)
	}
	if err := autonomousScopeGateErr(p, mode); err != nil {
		return refuse(err)
	}
	if inFlight {
		events = append(slices.Clip(events), ManifestEvent{OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnFailed})
	}
	if _, err := spawnCapacityErr(cfg, p, req, events); err != nil {
		return err
	}
	return spawnFeatureSeatErr(p, events)
}

// checkCapacityAndStart runs the capacity check + spawn_started append
// against the given events snapshot for org o, the in-flight spawn params p,
// and the already-built SpawnRequest req. It takes its dependencies as
// explicit parameters (rather than as a closure capturing enclosing-scope
// variables) so it reads and tests the same whether it is called from Phase 1
// (no-stale-seat path) or Phase 2 (post-compensation re-check) in Spawn --
// both call sites must be inside a locked closure, since neither the capacity
// check nor the spawn_started append is safe unlocked. The returned
// *SpawnResult is non-nil only on a capacity rejection or an append failure;
// callers should assign it to their enclosing `early` var and `return nil`
// right after, exactly as the closure this replaced did. The second return
// value is the instant (o.nowTime()) the spawn_started event's TS was
// formatted from -- zero on either failure path, meaningful only when the
// first return is nil -- so a codex spawn's later model observation
// correlates against the exact time this saga's own spawn_started was
// recorded, not a fresh read taken after the workspace/agent/agmsg round
// trip that follows in Spawn.
//
// The regate check (regateSpawnErr) comes first: while a `ralph org regate`
// runs on p.OrgID, the spawn is a plain rejection and nothing is appended.
// The capacity check is spawnCapacityErr (max_seats, then the org-wide
// limits, then the reservation), and the feature org's checks
// (spawnFeatureSeatErr: its leader, then its approval) follow it; a refusal
// of either is a reject(). When the capacity check says the reservation is to
// be recorded, the EventScopeReserved (with p.Feature's binding when set) is
// appended here, before spawn_started, so it is in the manifest before the
// lock is released and a racing spawn of another org sees it; it stays when
// the saga fails later.
func checkCapacityAndStart(o *Org, p SpawnParams, req SpawnRequest, events []ManifestEvent) (*SpawnResult, time.Time) {
	if err := regateSpawnErr(filepath.Dir(o.Manifest.Path()), p.OrgID); err != nil {
		r := SpawnResult{Outcome: SpawnOutcomeRejected, Err: err}
		return &r, time.Time{}
	}
	reserve, err := spawnCapacityErr(o.Config, p, req, events)
	if err != nil {
		r := o.reject(p, err)
		return &r, time.Time{}
	}
	if err := spawnFeatureSeatErr(p, events); err != nil {
		r := o.reject(p, err)
		return &r, time.Time{}
	}
	if reserve {
		if err := o.appendEvent(scopeReservedEvent(o.now(), p.OrgID, p.reservation(), "", false)); err != nil {
			r := SpawnResult{Outcome: SpawnOutcomeFailed, Err: fmt.Errorf("org: record %s: %w", EventScopeReserved, err)}
			return &r, time.Time{}
		}
	}
	startedAt := o.nowTime()
	if err := o.appendEvent(ManifestEvent{
		TS: startedAt.UTC().Format(time.RFC3339), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnStarted,
		Role: p.Role, Driver: p.Driver, Model: p.Model, ModelCLIDefault: p.Model == "", Worktree: p.Cwd,
		Details: noteDetails("", p.Note),
	}); err != nil {
		r := SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
		return &r, time.Time{}
	}
	return nil, startedAt
}

// regateSpawnErr is the spawn's side of D9 of plan
// docs/plans/active/2026-10-16-org-regate.md: the refusal of a spawn of
// orgID while a `ralph org regate` of the ledger in stateDir works on
// orgID's branch, so that no new life of the org starts under it. It tries
// a shared lock on regate.lock without waiting (fileLockHeld). When no one
// holds the lock, no regate runs, and a marker an earlier one left in the
// file is not read. When it is held, only a marker (readRegateMarker) that
// names orgID refuses; with no marker, or one that cannot be read, the
// regate is still waiting for the manifest lock, and once it has it, it
// finds the org this spawn records running and refuses itself, so the spawn
// goes on, as it does for a marker of another org. A `ralph org merge` holds
// the lock too, from its checks through gh pr merge and the record but not
// during the waits of --wait-checks (merge_wait.go), with the marker empty,
// since a merge changes no worktree (plan
// docs/plans/active/2026-10-17-org-auto-merge.md, D3): a spawn finds no
// marker then and goes on while the merge runs. On a default branch with a
// merge queue, merge holds it from its checks through enqueuePullRequest
// instead, not while it waits for the queue to merge the PR
// (merge_queue_wait.go), and records pr_merged under the manifest lock only.
// The cleanup of a merged feature worktree, by ralph org merge once it
// recorded the merge (on the merge queue path with the lock taken again) and
// by ralph org cleanup (cleanup.go, plan
// docs/plans/active/2026-10-28-org-merge-cleanup.md, D2), writes the marker
// of the worktree's org the way a regate does, so a spawn of that org is
// refused while the worktree may be removed, and one of another org goes on.
// A lock that cannot be checked refuses too. Spawn calls it under the
// manifest lock (checkCapacityAndStart), and StartFeature once before
// ensure.
func regateSpawnErr(stateDir, orgID string) error {
	path := regateLockPathIn(stateDir)
	held, err := fileLockHeld(path)
	if err != nil {
		return fmt.Errorf("org: org_id %q is not spawned: whether a ralph org regate runs on it is not known, since its lock %s "+
			"could not be checked (%w): make that file readable and run the same command again", orgID, path, err)
	}
	if !held {
		return nil
	}
	if marked, ok := readRegateMarker(path); !ok || marked != orgID {
		return nil
	}
	return fmt.Errorf("org: org_id %q is not spawned while ralph org regate runs on its branch or ralph org merge or cleanup "+
		"removes its merged feature worktree (%s holds the marker of that org): wait for it to end and run the same command again",
		orgID, path)
}

// spawnCapacityErr runs, against events, every check of a new seat that
// depends on the manifest, in this order: max_seats of the org
// (ValidateSpawnCapacity), the org-wide max_orgs and max_total_seats
// (ValidateOrgWideCapacity, from RunningOrgs and TotalActiveSeats), and,
// when p.Reserve (already normalized) is set, the reservation with p.Feature's
// binding (reservationDecision). reserve is true when the reservation is new
// and the caller must record it. The real path calls this under the manifest
// lock (checkCapacityAndStart); the dry-run path calls it on its unlocked
// read of the real events and only predicts.
func spawnCapacityErr(cfg config.OrgConfig, p SpawnParams, req SpawnRequest, events []ManifestEvent) (reserve bool, err error) {
	if err := ValidateSpawnCapacity(cfg, req, ActiveSeatCount(events, p.OrgID, RosterOptions{})); err != nil {
		return false, err
	}
	if err := ValidateOrgWideCapacity(cfg, req, RunningOrgs(events), TotalActiveSeats(events)); err != nil {
		return false, err
	}
	if len(p.Reserve) == 0 {
		return false, nil
	}
	return reservationDecision(events, p.OrgID, p.reservation())
}

// spawnFeatureSeatErr runs, against events, the checks of a new seat in an
// org started for a split plan feature (ActiveFeature; plan
// 2026-10-12-org-plan-approval, AC7 and AC8), right after spawnCapacityErr
// and on the same events. An org with no binding passes, as does the leader
// seat as `ralph org start` spawns it (seat id and role LeaderIdentity).
// Any other seat is refused while the org has no active leader seat, in
// either approval mode: the leader spawns the org's seats, and a seat
// started without it has no one to report to. Then, when the binding
// RequiresApproval (the mode start recorded, never the config of whoever
// runs spawn: A8), a seat whose role is implementerRole is refused unless an
// approval of the org's current life passes checkAnyPlanApproved; that
// refusal is a planNotApprovedError. Every refusal is for reject() (A6).
func spawnFeatureSeatErr(p SpawnParams, events []ManifestEvent) error {
	f := ActiveFeature(events, p.OrgID)
	if f == nil || (p.SeatID == LeaderIdentity && p.Role == LeaderIdentity) {
		return nil
	}
	if leader, ok := seatFromEvents(events, p.OrgID, LeaderIdentity); !ok || !leader.Active {
		return fmt.Errorf("org: org_id %q was started with ralph org start --plan and its %s seat is not running, "+
			"so seat_id %q is not spawned: start the org again with ralph org start --plan, which spawns the %s",
			p.OrgID, LeaderIdentity, p.SeatID, LeaderIdentity)
	}
	if f.RequiresApproval() && p.Role == implementerRole {
		if err := checkAnyPlanApproved(events, p.OrgID, f); err != nil {
			return planNotApprovedError{reason: err}
		}
	}
	return nil
}

// reservation is the Reservation p asks for: its normalized Reserve paths
// and its Feature binding (nil for a plain reservation).
func (p SpawnParams) reservation() Reservation {
	return Reservation{Paths: p.Reserve, Feature: p.Feature}
}

// idempotentRespawn is the idempotent return for a spawn of a seat that is
// already spawned: it returns that seat with no new record, as before,
// unless p.Reserve is set (only possible for the leader seat). Then the
// reservation, with p.Feature's binding, is decided before the seat is
// returned, against the same locked events (reservationDecision): an org
// without one records it, the same set with the same binding passes, and a
// different set or binding, an overlap with another running org, or a
// binding for an org that is running without a reservation is refused. A
// leader spawned by `ralph org start <task>` with no reservation is such a
// running org, so a `start --plan` into its org_id stops here.
//
// When the seat is not Active (a legacy ledger where an older ralph's
// `disbanded` followed the leader's `spawned` with no `stopped`), its org may
// not be running, and a reservation alone makes an org run (RunningOrgs). So
// max_orgs is decided before the reservation, with validateMaxOrgs, the
// max_orgs half of ValidateOrgWideCapacity: once max_orgs other orgs run,
// the reservation is refused with the same error a new org gets.
// max_total_seats is not checked, because no seat is added. An Active seat's
// org is running, so it skips this check.
//
// Every refusal is a plain rejection (no `rejected` event, no receipt): a
// `rejected` for the seat would replace `spawned` as its latest state event
// (for a running leader, showing it inactive), and the seat must stay as it
// is.
func (o *Org) idempotentRespawn(p SpawnParams, seat SeatStatus, events []ManifestEvent) SpawnResult {
	record, err := idempotentRespawnDecision(o.Config, p, seat, events)
	if err != nil {
		return SpawnResult{Outcome: SpawnOutcomeRejected, Err: err}
	}
	if record {
		if err := o.appendEvent(scopeReservedEvent(o.now(), p.OrgID, p.reservation(), "", false)); err != nil {
			return SpawnResult{Outcome: SpawnOutcomeFailed, Err: fmt.Errorf("org: record %s: %w", EventScopeReserved, err)}
		}
	}
	return SpawnResult{Outcome: SpawnOutcomeIdempotent, Seat: seat}
}

// idempotentRespawnDecision is idempotentRespawn's decision, which writes
// nothing (spawnPrecheckErr runs it too): with no p.Reserve nothing is
// decided; otherwise max_orgs when seat is not Active, then the reservation
// (see idempotentRespawn). record is true when the reservation must be
// appended.
func idempotentRespawnDecision(cfg config.OrgConfig, p SpawnParams, seat SeatStatus, events []ManifestEvent) (record bool, err error) {
	if len(p.Reserve) == 0 {
		return false, nil
	}
	if !seat.Active {
		if err := validateMaxOrgs(cfg, p.OrgID, RunningOrgs(events)); err != nil {
			return false, err
		}
	}
	return reservationDecision(events, p.OrgID, p.reservation())
}

// RetiredRoleInputErr is the input half of Spawn's guard for the role names
// in retiredRoles (prompts.go): it returns an error naming the successor
// when role or seatID is a retired name in a position the table rejects;
// nil otherwise. It reads only the three arguments, so it is a pure check
// on the request, like identifier validation: Spawn runs it before the
// manifest read, and `ralph org spawn` also runs it before it resolves the
// role's driver and model (ResolveRoleModel), so a retired name is refused
// before any [org.role_models] error. Matching is exact and case-sensitive,
// like the rest of the role handling.
//
//   - role <renamed>: rejected whatever prompt says, because the old name
//     used to select the coordinator's template and permission mode.
//   - role <removed> with an empty prompt: rejected, because the template is
//     gone and the seat would start with nothing to do. With a prompt the
//     name is an ordinary custom role and the seat starts with only that
//     text (RenderRolePrompt finds no template for it).
//   - seatID <renamed>: rejected whatever the role or prompt, because the old
//     name was the coordinator's agmsg identity -- a seat registered under it
//     would receive the messages that a procedure written for the old
//     binary addresses to the coordinator. A removed name was never an
//     identity anything addresses, so a removed name as seatID is accepted.
//
// The ralph.toml key half is retiredRoleConfigErr, which Spawn runs later
// (after the idempotent early return); see its doc comment for why.
func RetiredRoleInputErr(role, seatID, prompt string) error {
	if r, ok := retiredRoles[role]; ok && r.Kind == retiredRoleRenamed {
		return fmt.Errorf("org: role %q was renamed to %q: use --role %s", role, r.Successor, r.Successor)
	}
	if r, ok := retiredRoles[role]; ok && r.Kind == retiredRoleRemoved && prompt == "" {
		return fmt.Errorf("org: role %q was removed: its deterministic-gate re-run moved to the %q role; "+
			"spawn with --role %s, or pass --prompt to run a custom %q seat",
			role, r.Successor, r.Successor, role)
	}
	if r, ok := retiredRoles[seatID]; ok && r.Kind == retiredRoleRenamed {
		return fmt.Errorf("org: seat id %q is retired: it was the coordinator's agmsg identity and is now %q, "+
			"so a seat by that name would receive messages addressed by the old procedure "+
			"(pick another --id; the coordinator itself is %q)", seatID, r.Successor, r.Successor)
	}
	return nil
}

// DirectorRoleInputErr refuses role DirectorRole for a seat. The director
// is not an org seat (plan docs/plans/active/2026-10-15-org-director-start.md,
// D2 and D7): `ralph org director start` launches it with a herdr agent,
// workspace, and tab of its own and records it in director.jsonl, never in
// the manifest, so it is not counted in max_orgs or max_total_seats and not
// stopped by stop --all. A seat spawned with the role would be counted and
// stopped as a seat, and would start with no template (RenderRolePrompt has
// none for the role). Like RetiredRoleInputErr it reads only the request:
// an exact, case-sensitive match, and a --prompt does not lift it. `ralph
// org spawn` in the CLI calls it next to RetiredRoleInputErr, before it
// resolves the role's driver and model (ResolveRoleModel), so --role
// director is refused before anything is resolved from the director's
// [org.role_models] entry; Spawn runs it again (checkSpawnInput).
func DirectorRoleInputErr(role string) error {
	if role != DirectorRole {
		return nil
	}
	return fmt.Errorf("org: role %q is not a seat role: the director is not an org seat; "+
		"launch a headless director with ralph org director start, or promote an interactive session with ralph org director attach", role)
}

// retiredRoleConfigErr is the ralph.toml half of Spawn's guard: it returns
// LegacyRolesErr when cfg still sets [org.roles] (role_models.go; plan
// 2026-11-05-org-role-models, D7), else an error naming every key in cfg
// that still uses a renamed role's old name (RetiredRoleConfigKeys, for the
// names in retiredRoles) and the key to rename it to; nil otherwise.
// config.Load does not validate role names, so a key under the old name
// loads fine and is never read again. A `lead = "guarded"` ignored that way
// would run the leader with [org.permissions].default instead of the mode
// the key asked for, so a new spawn is refused with the exact key to
// rename. [org.roles] is no longer read at all, so a repo that narrowed a
// role's models with it is refused until it removes the table, rather than
// losing the restriction without a word. Only spawn (and so `org start`)
// refuses; the other verbs and stop / disband keep working so an old org
// can still be cleaned up.
//
// Unlike RetiredRoleInputErr this depends on the config rather than on the
// request, and the config can gain such a key after a seat was spawned (an
// org started by an older binary, or ralph.toml edited mid-org). On the
// real path Spawn therefore runs it inside the locked closure right after
// the idempotent early return, so re-running an already-spawned seat stays
// a no-op; the dry-run path, which has no idempotent case, runs it first.
func retiredRoleConfigErr(cfg config.OrgConfig) error {
	if err := LegacyRolesErr(cfg); err != nil {
		return err
	}
	keys := RetiredRoleConfigKeys(cfg)
	if len(keys) == 0 {
		return nil
	}
	old := make([]string, len(keys))
	renamed := make([]string, len(keys))
	for i, k := range keys {
		old[i], renamed[i] = k.Key, k.RenameTo
	}
	return fmt.Errorf("org: ralph.toml has retired role key(s) %s: rename to %s "+
		"(the old key is no longer read, so a permission mode or a driver and model set under it "+
		"would be silently ignored and the role would fall back to [org.permissions].default "+
		"and to the built-in [org.role_models] entry)",
		strings.Join(old, ", "), strings.Join(renamed, ", "))
}

// autonomousScopeGateErr reports the AC-2b minimum control gate's error when
// mode (the already-resolved ResolvePermissionMode(o.Config, p.Role) value)
// is autonomous, p.Scope and p.Reserve are both empty, and the caller has not
// explicitly opted out via p.AllowUnscoped -- nil otherwise. A reservation
// names the paths the org works on, so it satisfies the gate the same way a
// --scope does. Extracted to a pure function so both call sites
// (dryRunSpawn's gate-before-record check inside Spawn's
// `if p.DryRun` branch, and the real-spawn path's post-idempotent,
// post-envelope-validation check inside Spawn's locked closure) share the
// exact same rejection condition and error text; see those two call sites'
// doc comments for why each is ordered where it is.
func autonomousScopeGateErr(p SpawnParams, mode string) error {
	if mode == PermissionModeAutonomous && p.Scope == "" && len(p.Reserve) == 0 && !p.AllowUnscoped {
		return fmt.Errorf(
			"org: autonomous permission mode requires --scope or --reserve (--reserve on the leader seat only; or --allow-unscoped to explicitly bypass)",
		)
	}
	return nil
}

// spawnedEventDetails builds the `spawned` manifest event's free-text
// Details field for both the real Spawn path and dryRunSpawn's simulated
// trail: "scope=<v>" when Scope is set, "allow_unscoped=true" when
// AllowUnscoped was passed, and always "permission_mode=<mode>" (AC-2b --
// the resolved mode is recorded for every seat, not only autonomous ones,
// so `ralph org report` can show every seat's effective mode uniformly),
// then p.Note when it is set (noteDetails).
func spawnedEventDetails(p SpawnParams, mode string) string {
	parts := make([]string, 0, 3)
	if p.Scope != "" {
		parts = append(parts, fmt.Sprintf("scope=%s", p.Scope))
	}
	if p.AllowUnscoped {
		parts = append(parts, "allow_unscoped=true")
	}
	parts = append(parts, fmt.Sprintf("permission_mode=%s", mode))
	return noteDetails(strings.Join(parts, " "), p.Note)
}

// ensureLeaderJoined best-effort join.sh's <team> leader <type> <cwd>, where
// <type> is agmsgTypeForDriver(p.LeaderDriver) (defaultLeaderDriver ("claude")
// when p.LeaderDriver is unset) -- the leader identity's own driver is
// independent of this seat's Driver, so a Codex-coordinated org must not
// register "leader" under a hardcoded claude-code type (tech-debt,
// docs/tech-debt/README.md, "lead identity is a bare 'lead' string literal
// ... and its agmsg type is hardcoded agmsgTypeForDriver('claude')"). A
// clean agmsg team has no "leader" identity registered yet, and agmsg's
// roster-based send validation rejects HELLO messages whose from/to
// identity was never join.sh'd (agmsg #355) -- so the saga must attempt to
// register LeaderIdentity before the seat's own Join+Send that follows it in
// Spawn. join.sh is treated as idempotent (re-joining an existing member is
// a documented no-op/soft-fail in agmsg), so a leader-join error here does
// *not* fail the saga on its own: the definitive, single-authoritative-
// failure-point gate is the seat Join immediately after this call and,
// ultimately, the HELLO Send -- if the roster is genuinely missing
// LeaderIdentity, Send fails and the leader-join error recorded here is carried
// into that failure's Details for diagnosis (see failStepWithNote's doc
// comment).
//
// The returned string is the "agmsg_leader_joined <note>" note recorded on the
// step's manifest event -- "ok" on success, "error=<err>" otherwise -- so
// Spawn can also fold it into a later failure's Details. The returned error
// is only non-nil when appending that manifest event itself fails (a
// manifest-write failure, not a Join failure); a Join failure is captured in
// the returned note instead of being treated as fatal, per the doc comment
// above.
func (o *Org) ensureLeaderJoined(ctx context.Context, p SpawnParams, team, paneID string) (string, error) {
	leaderDriver := p.LeaderDriver
	if leaderDriver == "" {
		leaderDriver = defaultLeaderDriver
	}
	leaderJoinErr := o.Agmsg.Join(ctx, team, LeaderIdentity, agmsgTypeForDriver(leaderDriver), p.Cwd)
	leaderJoinNote := "ok"
	if leaderJoinErr != nil {
		leaderJoinNote = fmt.Sprintf("error=%v", leaderJoinErr)
	}
	if err := o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnStep,
		PaneID: paneID, AgmsgTeam: team, Details: fmt.Sprintf("agmsg_leader_joined %s", leaderJoinNote),
	}); err != nil {
		return leaderJoinNote, err
	}
	return leaderJoinNote, nil
}

// agmsgTeam is the team name convention used to announce a newly spawned
// seat to the org's leader (see plan Open questions -- provisional pending
// PR②'s seat prompt design).
func agmsgTeam(orgID string) string {
	return fmt.Sprintf("ralph-%s", orgID)
}

// agentStartRetryInterval returns o.AgentStartRetryInterval, falling back to
// defaultAgentStartRetryInterval when unset (the Org zero value).
func (o *Org) agentStartRetryInterval() time.Duration {
	if o.AgentStartRetryInterval > 0 {
		return o.AgentStartRetryInterval
	}
	return defaultAgentStartRetryInterval
}

// codexModelObserveTimeout returns o.CodexModelObserveTimeout, falling back
// to defaultCodexModelObserveTimeout when unset.
func (o *Org) codexModelObserveTimeout() time.Duration {
	if o.CodexModelObserveTimeout > 0 {
		return o.CodexModelObserveTimeout
	}
	return defaultCodexModelObserveTimeout
}

// codexModelObserveInterval returns o.CodexModelObserveInterval, falling
// back to defaultCodexModelObserveInterval when unset.
func (o *Org) codexModelObserveInterval() time.Duration {
	if o.CodexModelObserveInterval > 0 {
		return o.CodexModelObserveInterval
	}
	return defaultCodexModelObserveInterval
}

// codexSessionsDir returns o.CodexSessionsDir when set, otherwise resolves
// the same way codex itself does at call time: CODEX_HOME if non-empty,
// else <os.UserHomeDir()>/.codex/sessions (via CodexSessionsDir,
// codex_session.go). If CODEX_HOME is empty and the home directory cannot
// be resolved, this returns "" -- ObserveCodexEffectiveModel already treats
// an empty sessionsDir as not-found with a nil error, so that single
// fallback is enough; no separate error path is needed here.
func (o *Org) codexSessionsDir() string {
	if o.CodexSessionsDir != "" {
		return o.CodexSessionsDir
	}
	codexHome := os.Getenv("CODEX_HOME")
	home, err := os.UserHomeDir()
	if err != nil {
		if codexHome == "" {
			return ""
		}
		home = ""
	}
	return CodexSessionsDir(codexHome, home)
}

// observeCodexSpawnReceipt builds (but does not append) the model receipt
// for a real, non-dry-run codex spawn, layering the observed outcome onto
// base (already carrying OrgID/SeatID/Role/Driver/CommandedModel; TS is
// left for the caller to set right before appending, same as every other
// receipt in this file). promptPath is the role-prompt file path this
// spawn's initial prompt was written to -- "" when the prompt was short
// enough to pass inline, or absent entirely. AC-2c: with no prompt file
// there is nothing to correlate a codex session record with, so this
// returns immediately with the "no role-prompt file" unknown receipt,
// never calling the observer (no waiting).
//
// Otherwise it polls: call ObserveCodexEffectiveModel immediately, then
// again every o.codexModelObserveInterval() until it reports found or
// ambiguous, or o.codexModelObserveTimeout() elapses -- an ambiguous
// result ends the poll at once, since waiting cannot resolve two matching
// session records into one. obsCtx (derived from ctx, bounded by
// o.codexModelObserveTimeout()) is threaded into every
// ObserveCodexEffectiveModel call, not just the waits between them: a
// single pass that runs long -- many non-matching candidates, or a large
// file -- is itself bounded by the same budget, not only checked for
// between polls. Each wait goes through waitOrCtxDone (verbs.go), which
// select{}s obsCtx against a timer, so a still-running poll never sleeps
// past whichever of Spawn's own --timeout-ms or this function's own
// timeout arrives first; obsCtx's own Done() carries that bound, so no
// separate deadline/remaining-budget arithmetic is needed here. An observer
// error is never surfaced here -- not on the receipt, not as a returned
// error, not logged, never its own text or a path -- but the RECEIPT'S
// REASON does distinguish, in bare category terms, which of three things
// actually happened, per the plan's "理由の文言は観測した事実だけを書く"
// design decision. The check order below is the code's own priority order
// (waitOrCtxDone's failure is followed by a parent-ctx check, then a
// lastErr check):
//   - the parent ctx (Spawn's own --timeout-ms) is done at all -- whether
//     it was cancelled before this function's own budget, or the two
//     happened to run out around the same time: codexCutShortReason. This
//     is checked first, so it wins over the two reasons below whenever
//     both are true.
//   - otherwise, this function's own observation budget ran out, and the
//     LAST COMPLETED pass (never a pass that was itself cut short by that
//     same budget -- see the lastErr comment below) reported a genuine
//     error (e.g. a candidate record could not be opened):
//     codexReadErrorReason.
//   - otherwise (the observation budget ran out and no completed pass
//     reported an error): codexNotFoundReason.
func (o *Org) observeCodexSpawnReceipt(ctx context.Context, base Receipt, promptPath string, spawnStartedAt time.Time) Receipt {
	if promptPath == "" {
		return codexUnknownReceipt(base, "no role-prompt file to match a codex session record with (inline or empty initial prompt)")
	}

	sessionsDir := o.codexSessionsDir()
	interval := o.codexModelObserveInterval()

	obsCtx, cancel := context.WithTimeout(ctx, o.codexModelObserveTimeout())
	defer cancel()

	// lastErr tracks the LAST COMPLETED pass's own error (nil or genuine),
	// never a pass that was itself cut short by obsCtx: a later poll racing
	// the same expiring budget can return a ctx-done pseudo-error, and that
	// must never overwrite (shadow) an earlier pass's real read error, nor
	// can it clear one -- only another COMPLETED pass can, clean or not --
	// see this function's own doc comment, second bullet.
	var lastErr error
	for {
		// until is spawnStartedAt itself, not a later instant: the poll runs
		// moments after the spawn (AC-3's own timeout is at most a handful of
		// seconds), so there is nothing later to reach -- this keeps Spawn's
		// own window at the original three directories (see
		// ObserveCodexEffectiveModel's doc comment).
		obs, err := ObserveCodexEffectiveModel(obsCtx, sessionsDir, promptPath, spawnStartedAt, spawnStartedAt)
		switch obs.Status {
		case CodexObservationFound:
			return codexFoundReceipt(base, base.CommandedModel, obs.Model)
		case CodexObservationAmbiguous:
			return codexUnknownReceipt(base, "more than one codex session record matches this spawn; not guessing")
		}
		// A completed pass sets lastErr even when it is nil: a clean later
		// pass clears an earlier read error.
		if !isCtxDoneErr(err) {
			lastErr = err
		}

		if waitErr := waitOrCtxDone(obsCtx, interval); waitErr != nil {
			// obsCtx is done -- either the parent ctx (Spawn's own
			// --timeout-ms) is done, or this function's own observation
			// budget simply ran out. ctx's own Err() (the PARENT, not
			// obsCtx) is what tells the two apart: it is non-nil only in
			// the former case, since obsCtx propagates the parent's error
			// verbatim when the parent is the actual cause.
			if ctx.Err() != nil {
				return codexUnknownReceipt(base, codexCutShortReason)
			}
			if lastErr != nil {
				return codexUnknownReceipt(base, codexReadErrorReason)
			}
			return codexUnknownReceipt(base, codexNotFoundReason)
		}
	}
}

// codexNotFoundReason, codexReadErrorReason, and codexCutShortReason are
// observeCodexSpawnReceipt's three distinct "nothing observed" causes (see
// its own doc comment). codexNotFoundReason is also used by
// observeStopModelReceipt (Stop, verbs.go) for the identical "nothing
// found yet, no error" outcome, so the two call sites' receipts read the
// same way in `ralph org report` for that one shared case -- Stop's single
// call never distinguishes the other two causes, since it never surfaces
// an unknown reason at all (an unsuccessful Stop-time observation appends
// no receipt).
const (
	codexNotFoundReason  = "no codex session record for this spawn yet (no turn started, or CODEX_HOME differs from the seat's)"
	codexReadErrorReason = "a codex session record could not be read; effective model not observed"
	codexCutShortReason  = "observation was cut short by the spawn timeout; effective model not observed"
)

// codexFoundReceipt fills base's Honored/ReportedEffectiveModel/Reason for
// a found observation: true when effective matches commanded, false with
// both model names in Reason otherwise (AC-2). A commanded model of "" (the
// seat was started with no --model, so codex ran its own default model;
// plan 2026-11-05-org-role-models, D5) has nothing to be honored against:
// Honored is unknown, with the observed model recorded and named in Reason.
// Shared by Spawn's poll and Stop's single observation (verbs.go appends
// " (observed at stop)" to this same Reason text for the latter).
func codexFoundReceipt(base Receipt, commanded, effective string) Receipt {
	base.ReportedEffectiveModel = effective
	if commanded == "" {
		base.Honored = HonoredUnknown
		base.Reason = fmt.Sprintf("no model was commanded (the codex CLI's default model); codex session record reports %s", effective)
		return base
	}
	if effective == commanded {
		base.Honored = HonoredTrue
		base.Reason = "codex session record reports the commanded model"
		return base
	}
	base.Honored = HonoredFalse
	base.Reason = fmt.Sprintf(
		"codex session record reports %s, not the commanded %s (a retired model that codex migrated, or a codex config override)",
		effective, commanded,
	)
	return base
}

// codexUnknownReceipt fills base's Honored=unknown and Reason for every
// non-found outcome: no prompt file, not-found, ambiguous, or ctx
// cancellation.
func codexUnknownReceipt(base Receipt, reason string) Receipt {
	base.Honored = HonoredUnknown
	base.Reason = reason
	return base
}

// agentStartWithRetry calls Herdr.AgentStart, retrying with a bounded
// interval when the herdr adapter reports agent_pane_busy: a freshly created
// tab's pane is still initializing its shell for ~1-3s and rejects
// `agent start` with agent_pane_busy until it is ready (real-herdr smoke
// probe: immediate call -> busy, ~3s later -> accepted -- see plan
// docs/plans/active/2026-08-02-org-runtime-seats.md, "Implementation notes
// (deviations)", third bullet). Any other error is returned immediately,
// exactly as a bare AgentStart call would today -- this function changes
// AgentStart's retry behavior, not its error semantics.
//
// The retry loop is bounded two ways: ctx (the saga's own spawn deadline,
// honored via ctx.Done() during the inter-attempt wait) and
// maxAgentStartAttempts (a hard backstop independent of ctx, so a caller
// that passes a very long or no-deadline ctx still cannot retry forever).
// The returned int is the number of retry attempts made before the call
// that ultimately returned (0 when the first attempt succeeds or fails with
// a non-agent_pane_busy error) -- callers use it to annotate the
// agent_started/agent_start-failure step's Details for audit purposes. On
// the maxAgentStartAttempts-exhaustion path this is maxAgentStartAttempts-1
// (the first attempt is attempt 0, not itself a retry, so exhausting all
// maxAgentStartAttempts calls means exactly maxAgentStartAttempts-1 retries
// followed it) -- returning maxAgentStartAttempts here would overcount by
// one retry that was never actually made.
func (o *Org) agentStartWithRetry(ctx context.Context, name, kind, paneID string, timeoutMS int, agentArgs []string) (int, error) {
	interval := o.agentStartRetryInterval()
	var lastErr error
	var lastAttempt int
	for attempt := range maxAgentStartAttempts {
		lastAttempt = attempt
		_, err := o.Herdr.AgentStart(ctx, name, kind, paneID, timeoutMS, agentArgs)
		if err == nil {
			return attempt, nil
		}
		if !strings.Contains(err.Error(), agentPaneBusyMarker) {
			return attempt, err
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return attempt, lastErr
		case <-time.After(interval):
		}
	}
	return lastAttempt, lastErr
}

// herdrAgentName is the single, grep-able definition of the herdr agent-name
// convention: every call site that names or targets a herdr agent (spawn's
// AgentStart, and send/wait's AgentWait) must derive the name through this
// function rather than passing the bare seat id. herdr's agent namespace is
// global across all orgs, so two org_ids that both spawn a seat named
// (for example) "reviewer" would otherwise register (and later target)
// exactly the same herdr agent -- silently colliding across org boundaries.
// Namespacing by org_id here mirrors the agmsgTeam convention above and
// keeps the external-resource boundary isolated the same way manifest
// accounting already is.
//
// The join uses `_`, not `-`: identifierPattern (identifier.go) forbids `_`
// in either orgID or seatID, so `_` is guaranteed to be a byte that appears
// nowhere else in either half. That makes the join unambiguous -- unlike a
// `-` join, where org_id="a-b"/seat_id="c" and org_id="a"/seat_id="b-c"
// would both produce "a-b-c" and collide in herdr's global agent namespace
// (the exact bug this fixes; see the cross-review cycle-2 fix note in
// docs/plans/active/2026-08-02-org-runtime-seats.md, "Implementation notes
// (deviations)"). `_` is also herdr-legal on its own, per the same live
// probe referenced in identifier.go.
func herdrAgentName(orgID, seatID string) string {
	return fmt.Sprintf("%s_%s", orgID, seatID)
}

// maxHerdrAgentNameLen is herdr's live-probed agent-name length limit
// (`^[a-z][a-z0-9_-]{0,31}$`, v0.7.5 -- see identifierPattern's doc comment
// in identifier.go). Spawn checks the joined `<org>_<seat>` length against
// this before any manifest write, since identifierPattern alone (max 30
// chars per half) does not prevent the sum from exceeding it.
const maxHerdrAgentNameLen = 32

// maxInlinePromptRunes is the longest initial prompt herdr's real
// `agent start` argv encoding is trusted to accept inline. Real herdr
// (v0.7.5) outright rejects any agent argument containing a newline
// (invalid_agent_argument: "agent arguments cannot be encoded safely for
// the target shell") -- see plan
// docs/plans/active/2026-08-02-org-runtime-seats.md, "Implementation notes
// (deviations)". A long single-line prompt is treated the same way out of
// caution, even though only the newline case has been observed to fail
// against the real CLI.
const maxInlinePromptRunes = 200

// codexPromptFileDetailsPrefix is the fixed prefix Spawn writes onto a
// spawn_step event's Details when the initial prompt was written to a
// role-prompt file (agentStartedDetails below): "agent_started
// prompt_file=<path>". Shared with verbs.go's codexSpawnCorrelation, which
// parses this exact prefix back out of the manifest at Stop time -- a
// single named constant instead of two independent literals keeps the
// write and read sides from silently drifting apart.
const codexPromptFileDetailsPrefix = "agent_started prompt_file="

// codexAgentStartRetriesDetailsSuffixKey is the fixed key Spawn appends,
// space-separated, onto the agent_started spawn_step's Details when
// AgentStart needed a retry (agentStartedDetails below): "agent_started
// prompt_file=<path> agent_start_retries=<N>". Shared with verbs.go's
// promptPathFromAgentStartedDetails, which strips this exact trailing
// suffix back off to recover the path at Stop time -- a single named
// constant instead of two independent literals keeps the write and strip
// sides from silently drifting apart, the same reason
// codexPromptFileDetailsPrefix exists: a retried spawn used to leave this
// suffix in place unstripped, so the recovered "path" never matched the
// pointer sentence that spawn actually wrote.
//
// This must stay the LAST field ever appended to agentStartedDetails:
// promptPathFromAgentStartedDetails strips it only when it runs to the
// very end of the string, so a field appended after it would silently
// become part of the "path" instead of being stripped, breaking the
// recovered path the same way again in a different shape. A future field
// belongs before codexPromptFileDetailsPrefix's own prompt_file= instead.
const codexAgentStartRetriesDetailsSuffixKey = "agent_start_retries="

// needsPromptFile reports whether prompt is too unsafe to pass directly as
// a herdr agent argument and must instead be written to a prompt file with
// only a one-line pointer passed inline (see promptFilePath/writePromptFile/
// PromptFilePointer below).
func needsPromptFile(prompt string) bool {
	return strings.Contains(prompt, "\n") || utf8.RuneCountInString(prompt) > maxInlinePromptRunes
}

// promptFilePath returns the absolute path a spawn's initial prompt is
// written to when needsPromptFile is true:
// <state-dir>/prompts/<org_id>_<seat_id>.md. state-dir is derived from the
// manifest store's own directory (filepath.Dir(o.Manifest.Path())) rather
// than a separate config field, since the manifest store is already the
// single source of truth for where this Org's on-disk state lives. The path
// is namespaced by both org_id and seat_id so a respawn of the same seat
// overwrites its own prompt file (intentional -- see writePromptFile) while
// two different seats never collide.
//
// The join uses `_`, the same reserved separator as herdrAgentName (see its
// doc comment) and for the same reason: identifierPattern forbids `_` in
// either half, so the join is unambiguous. Before this fix both this
// function and herdrAgentName joined with `-`, which meant org_id="a-b"/
// seat_id="c" and org_id="a"/seat_id="b-c" both wrote to the same prompt
// file path -- a later spawn's role prompt silently overwriting an earlier
// seat's.
func (o *Org) promptFilePath(orgID, seatID string) (string, error) {
	stateDir, err := absPath(filepath.Dir(o.Manifest.Path()))
	if err != nil {
		return "", fmt.Errorf("resolve state dir for prompt file: %w", err)
	}
	return filepath.Join(stateDir, "prompts", fmt.Sprintf("%s_%s.md", orgID, seatID)), nil
}

// absPath is filepath.Abs for the callers of this package that resolve a path
// against the working directory (promptFilePath, mustAbs, and the director
// and gate code among them); tests reassign it to make it fail (mirroring
// driver.go's lookPath seam), so an error path -- otherwise only reachable
// via a broken process cwd -- is deterministically testable (AC-10b:
// dryRunSpawn must propagate the failure of promptFilePath instead of
// silently swallowing it).
var absPath = filepath.Abs

// writePromptFile writes content to path with 0644 permissions, creating
// any missing parent directories first. It always overwrites an existing
// file at path (os.WriteFile truncates) -- a respawn of the same org_id/
// seat_id must replace the previous prompt file's content, not append to it
// or fail because it already exists.
func writePromptFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create prompt file directory: %w", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write prompt file: %w", err)
	}
	return nil
}

// PromptFilePointer is the single-line agent argument passed in place of
// the full prompt once it has been written to path: a short instruction
// telling the agent to read and follow that file instead.
func PromptFilePointer(path string) string {
	return "役割指示を読み込んで従ってください: " + path
}

// reject records an envelope-validation rejection: a `rejected` manifest
// event plus an honored=false receipt, per AC-1/AC-2. No spawn_started is
// written since no external side effect was ever attempted. The rejection
// receipt never carries a reported model (it is not a codex model
// observation, just a fail-closed envelope decision) -- the CLI's
// model-mismatch warning gate (Honored=="false" AND a non-empty
// ReportedEffectiveModel) is what keeps a rejection from ever being printed
// as one.
//
// The manifest-event append error is still ignored (a rejection stays a
// rejection either way -- the caller's Outcome and Err are unaffected),
// but ModelReceipt on the returned SpawnResult is set only when
// Receipts.Append actually succeeded, mirroring how Stop guards its own
// ModelReceipt (verbs.go): "the receipt this call appended" (see
// SpawnResult.ModelReceipt's doc comment) must never name a receipt that
// was never persisted.
func (o *Org) reject(p SpawnParams, cause error) SpawnResult {
	_ = o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventRejected,
		Role: p.Role, Driver: p.Driver, Model: p.Model, Worktree: p.Cwd,
		DryRun: p.DryRun, Details: cause.Error(),
	})
	receipt := Receipt{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver,
		CommandedModel: p.Model, Honored: HonoredFalse, Reason: cause.Error(),
	}
	result := SpawnResult{Outcome: SpawnOutcomeRejected, Err: cause}
	if err := o.Receipts.Append(receipt); err == nil {
		result.ModelReceipt = receipt
	}
	return result
}

// rejectUnlessInFlight is how Spawn's Phase 1 refuses a spawn that fails the
// envelope, permission or --scope check: reject(), except for a seat whose
// latest state event is in flight (existing, the seat's roster entry, nil
// for a seat never seen; spawnInFlight). Such a seat is left by a spawn that
// died, or that could not close its pane (spawn_close_failed), and a
// `rejected`, a state event with no pane_id, would make it inactive, so
// neither stop, stop --all nor the next spawn's compensateStale would find
// that pane any more. So, like idempotentRespawn, it writes no event and no
// receipt and returns a plain rejection whose error is inFlightSeatErr's
// (plan 2026-10-22-seat-spawn-close, D6).
func (o *Org) rejectUnlessInFlight(p SpawnParams, existing *SeatStatus, cause error) SpawnResult {
	if existing != nil && spawnInFlight(existing.Event) {
		return SpawnResult{Outcome: SpawnOutcomeRejected, Err: inFlightSeatErr(p, *existing, cause, o.InboxHintStateDir)}
	}
	return o.reject(p, cause)
}

// inFlightSeatErr wraps cause, the refusal of a spawn of seat, whose latest
// state event is in flight, with what is left of that seat: its unfinished
// spawn, the pane it recorded when there is one, and the stop that ends it
// (stopSeatCommand with hintStateDir, Org.InboxHintStateDir). Spawn
// (rejectUnlessInFlight) and spawnPrecheckErr give the same error.
func inFlightSeatErr(p SpawnParams, seat SeatStatus, cause error, hintStateDir string) error {
	on := ""
	if seat.PaneID != "" {
		on = fmt.Sprintf(" on pane %q", seat.PaneID)
	}
	return fmt.Errorf("%w; seat %q in org_id %q has an unfinished spawn%s, left as it is: end it with %s",
		cause, p.SeatID, p.OrgID, on, stopSeatCommand(p.OrgID, p.SeatID, hintStateDir))
}

// stopSeatCommand is the `ralph org stop --org-id <o> --seat <s>` that
// Spawn's errors print for a seat left with an unfinished spawn
// (inFlightSeatErr, failStepWithNote, compensateStale and
// refuseStaleRespawn), with --state-dir <hintStateDir> when hintStateDir,
// Org.InboxHintStateDir, is set (CommandWithStateDir).
func stopSeatCommand(orgID, seatID, hintStateDir string) string {
	return CommandWithStateDir("ralph org stop --org-id "+orgID+" --seat "+seatID, hintStateDir)
}

// spawnInFlight reports whether event, a seat's latest state event, is a
// spawn that never ended: spawn_started or spawn_step.
func spawnInFlight(event string) bool {
	return event == EventSpawnStarted || event == EventSpawnStep
}

// dryRunSpawn simulates the full saga's manifest trail with DryRun: true on
// every event, without ever calling Herdr or Agmsg (AC-8). Dry-run events are
// excluded from the default roster/status view and from ActiveSeatCount, so
// they carry no real side effects and no [org].max_seats pressure. mode is
// the permission mode already resolved (and validated via
// permissionArgsForDriver) by the caller, recorded on the trail's final
// EventSpawned step the same way the real Spawn path records it. reserve is
// spawnCapacityErr's verdict that the real spawn would record p.Reserve: the
// trail then starts with a dry-run EventScopeReserved carrying p.Feature's
// binding, as the real one does before spawn_started. Dry-run events never
// count as a reservation.
func (o *Org) dryRunSpawn(p SpawnParams, mode string, reserve bool) SpawnResult {
	team := agmsgTeam(p.OrgID)
	base := ManifestEvent{OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver, Model: p.Model, Worktree: p.Cwd, DryRun: true}

	steps := make([]ManifestEvent, 0, 8)
	if reserve {
		steps = append(steps, scopeReservedEvent("", p.OrgID, p.reservation(), "", true))
	}
	step := base
	step.Event = EventSpawnStarted
	step.ModelCLIDefault = p.Model == ""
	step.Details = noteDetails("", p.Note)
	steps = append(steps, step)

	// A dry run asks herdr nothing, so it cannot tell how the pane would be
	// made or in which tab: its step says pane_created alone, which
	// paneCreatedTab does not read as a tab.
	step = base
	step.Event = EventSpawnStep
	step.Details = paneCreatedEvent
	steps = append(steps, step)

	// AC-4 deviation (see the matching comment in Spawn): dry-run must
	// simulate the same prompt-file-vs-inline decision, without ever writing
	// the file or calling Herdr, so the trail a dry-run produces matches what
	// a real spawn's agent_started step Details would say.
	//
	// AC-10b (tech-debt: docs/tech-debt/README.md, "dryRunSpawn silently
	// swallows RenderRolePrompt's and promptFilePath's errors"): both errors
	// used to be discarded via `err == nil && ok` / `perr == nil` guards, so
	// a dry run could report SpawnOutcomeSpawned for a spawn the real path
	// would fail at "agent_start"/"prompt_file". Both are now propagated as
	// a failed result the same way failStep would in the real path -- paneID
	// is "" since a dry run never creates a real pane (closeSpawnPane then
	// records "no pane to compensate", matching dry-run's zero-side-effect
	// contract), and DryRun: p.DryRun on the resulting spawn_failed event
	// (see failStepWithNote) keeps it excluded from real-seat accounting.
	agentStartedDetails := "agent_started"
	initialPrompt := p.Prompt
	rendered, ok, err := RenderRolePrompt(p.Role, RolePromptVars{
		OrgID: p.OrgID, SeatID: p.SeatID, Team: team, Role: p.Role, Scope: p.Scope,
		Task: p.Task, Envelope: EnvelopeSummary(o.Config), AgmsgHome: o.AgmsgHome,
		Driver: p.Driver, Model: p.Model,
	})
	if err != nil {
		return o.failStep(p, "agent_start", err, nil, "")
	}
	if ok {
		if p.Prompt != "" {
			initialPrompt = rendered + "\n\n" + p.Prompt
		} else {
			initialPrompt = rendered
		}
	}
	if initialPrompt != "" && needsPromptFile(initialPrompt) {
		promptPath, perr := o.promptFilePath(p.OrgID, p.SeatID)
		if perr != nil {
			return o.failStep(p, "prompt_file", perr, nil, "")
		}
		agentStartedDetails = codexPromptFileDetailsPrefix + promptPath
	}

	step = base
	step.Event = EventSpawnStep
	step.Details = agentStartedDetails
	steps = append(steps, step)

	// leaderSelfSpawn mirrors the same branch in Spawn (see its doc comment):
	// a dry run of `ralph org start` must simulate the same skipped
	// agmsg_leader_joined/agmsg_announced steps a real spawn would skip, so the
	// dry-run trail stays a faithful preview of what a real spawn records.
	leaderSelfSpawn := p.SeatID == LeaderIdentity

	if !leaderSelfSpawn {
		step = base
		step.Event = EventSpawnStep
		step.AgmsgTeam = team
		step.Details = "agmsg_leader_joined ok"
		steps = append(steps, step)
	}

	step = base
	step.Event = EventSpawnStep
	step.AgmsgTeam = team
	if leaderSelfSpawn {
		step.Details = "agmsg_joined leader_self=true"
	} else {
		step.Details = "agmsg_joined"
	}
	steps = append(steps, step)

	if !leaderSelfSpawn {
		step = base
		step.Event = EventSpawnStep
		step.AgmsgTeam = team
		step.Details = "agmsg_announced"
		steps = append(steps, step)
	}

	step = base
	step.Event = EventSpawned
	step.AgmsgTeam = team
	step.Details = spawnedEventDetails(p, mode)
	steps = append(steps, step)

	for i := range steps {
		steps[i].TS = o.now()
		if err := o.appendEvent(steps[i]); err != nil {
			return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
		}
	}

	receipt := Receipt{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver,
		CommandedModel: p.Model, Honored: HonoredUnknown, Reason: "dry-run",
	}
	if err := o.Receipts.Append(receipt); err != nil {
		return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
	}

	return SpawnResult{Outcome: SpawnOutcomeSpawned, Seat: SeatStatus{
		OrgID: p.OrgID, SeatID: p.SeatID, Role: p.Role, Driver: p.Driver, Model: p.Model,
		Worktree: p.Cwd, AgmsgTeam: team, Event: EventSpawned, Active: false, DryRun: true,
	}, ModelReceipt: receipt}
}

// placeSeatPane makes the pane of p's seat and returns its id, or, when a
// step failed, the result Spawn returns (plan
// 2026-11-06-org-herdr-single-tab, D1 to D3, D5 and D6). It first takes the
// org's layout lock (layoutLockName), waiting for it as long as ctx, the
// spawn's deadline, leaves, and holds it until the pane is labelled or the
// spawn has failed, so two spawns of the org's seats never split the same
// pane or both make a workspace. Under the lock it reads the manifest again,
// since a spawn of another seat may have recorded its pane meanwhile, and
// then:
//
//  1. resolveWorkspace picks the org's workspace: the first one the
//     manifest records open that herdr labels with the org_id.
//  2. With none, WorkspaceCreate makes one labelled with the org_id, which
//     is recorded org_workspace_created, and its root pane is the seat's
//     (how root). TabRename labels its tab with the org_id; a failure there
//     does not fail the spawn, since the label is only what a person sees,
//     and the spawn_step below says `tab_rename=failed: <err>` after its
//     three words.
//  3. In the workspace it picked, splitParent picks the pane to split from
//     PaneList's answer and the roster: PaneSplit makes the seat's pane to
//     the right of the one candidate, or below the last spawned non-leader
//     candidate of two or more. With no candidate (a workspace an earlier
//     version made, whose seats have all stopped), TabCreate makes a tab
//     labelled with the seat id for it (how tab).
//  4. The spawn_step pane_created (paneCreatedDetails) records the pane and
//     the tab herdr put it in, before anything else is done with it, so a
//     later spawn of the seat that finds this one died can close it
//     (compensateStale). Then PaneRename labels it with the seat id.
//
// Every pane it makes gets RALPH_PRIMARY_CLI=<the seat's driver> after the
// Herdr's fixed PaneEnv, so pick_reviewer (scripts/xreview-helpers.sh),
// with which a feature org leader's plan advisory picks the other CLI, sees
// the leader's driver, not the CLI the leader names for itself or a value
// the pane takes from the herdr server's environment (plan
// 2026-10-29-review-switches-config, D5). /plan's plan advisory and
// /cross-review read it the same way in a seat that runs them. A reviewer
// seat's cross-review does not read it: the seat reviews the branch on its
// own driver and model, calls no other CLI, and does not call pick_reviewer
// (plan 2026-11-22-org-xreview-own-model). p.Driver is claude or codex:
// permissionArgsForDriver refused any other before. After RALPH_PRIMARY_CLI,
// the pane of a claude seat, leaders included, gets the entries of
// driver.ClaudeRetryEnv for [org].api_wait_minutes (o.Config.APIWaitMinutes),
// so its Claude Code session waits out a rate or usage limit or a connection
// failure for about that long before it ends the turn; a codex seat's pane
// gets none, and neither does any pane with the setting 0
// (seatPaneExtraEnv; spec docs/specs/2026-11-07-org-seat-resume.md, FR-8
// and FR-9).
//
// A step that fails before the pane exists records spawn_failed with no
// pane to close; its Details name the step: layout_lock, manifest_read,
// workspace_get, workspace_create (a reply with no root pane or no tab too),
// pane_list, pane_split or tab_create. A failed PaneRename closes the pane
// (pane_rename, closeSpawnPane), with the lock still held; for the root
// pane herdr closes the new workspace with it, and the next spawn of the
// org records that workspace closed in step 1. A failed append of the
// spawn_step is returned as it is, as before. Every herdr call runs under
// ctx.
func (o *Org) placeSeatPane(ctx context.Context, p SpawnParams) (string, *SpawnResult) {
	fail := func(step string, cause, deadlineErr error, paneID string) (string, *SpawnResult) {
		r := o.failStep(p, step, cause, deadlineErr, paneID)
		return "", &r
	}

	wait := time.Duration(0)
	if deadline, ok := ctx.Deadline(); ok {
		wait = max(time.Until(deadline), 0)
	}
	lock, err := acquireHeldFileLock(filepath.Dir(o.Manifest.Path()), layoutLockName(p.OrgID), "layout", wait)
	if err != nil {
		// Held past the wait means the spawn's deadline ran out while
		// another spawn of the org made its seat's pane.
		var deadlineErr error
		if errors.Is(err, errFileLockHeld) {
			deadlineErr = context.DeadlineExceeded
		}
		return fail("layout_lock", err, deadlineErr, "")
	}
	defer func() { _ = lock.release() }()

	rr, err := o.Manifest.Read()
	if err != nil {
		return fail("manifest_read", fmt.Errorf("read manifest: %w", err), nil, "")
	}
	events := rr.Events

	paneEnv := seatPaneExtraEnv(o.Config, p.Driver)
	workspaceID, err := o.resolveWorkspace(ctx, p, events)
	if err != nil {
		return fail("workspace_get", err, ctx.Err(), "")
	}

	var pane driver.HerdrPaneRef
	var how, note string
	if workspaceID == "" {
		ws, err := o.Herdr.WorkspaceCreate(ctx, p.Cwd, p.OrgID, paneEnv...)
		if err != nil {
			return fail("workspace_create", err, ctx.Err(), "")
		}
		if err := o.appendEvent(ManifestEvent{
			TS: o.now(), OrgID: p.OrgID, SeatID: "", Event: EventOrgWorkspaceCreated,
			PaneID: ws.WorkspaceID, Worktree: p.Cwd,
		}); err != nil {
			return fail("workspace_create", err, ctx.Err(), "")
		}
		if ws.RootPaneID == "" || ws.TabID == "" {
			return fail("workspace_create", fmt.Errorf("herdr's reply for workspace %q names no root pane or no tab (root pane %q, tab %q)", ws.WorkspaceID, ws.RootPaneID, ws.TabID), nil, "")
		}
		if err := o.Herdr.TabRename(ctx, ws.TabID, p.OrgID); err != nil {
			note = fmt.Sprintf(" tab_rename=failed: %v", err)
		}
		pane, how = driver.HerdrPaneRef{PaneID: ws.RootPaneID, TabID: ws.TabID}, paneHowRoot
	} else {
		panes, err := o.Herdr.PaneList(ctx, workspaceID)
		if err != nil {
			return fail("pane_list", err, ctx.Err(), "")
		}
		parent, splitHow := splitParent(events, p.OrgID, p.SeatID, panes)
		if parent != "" {
			direction := driver.HerdrSplitRight
			if splitHow == paneHowSplitDown {
				direction = driver.HerdrSplitDown
			}
			if pane, err = o.Herdr.PaneSplit(ctx, parent, direction, p.Cwd, paneEnv...); err != nil {
				return fail("pane_split", err, ctx.Err(), "")
			}
			how = splitHow
		} else {
			if pane, err = o.Herdr.TabCreate(ctx, workspaceID, p.Cwd, p.SeatID, paneEnv...); err != nil {
				return fail("tab_create", err, ctx.Err(), "")
			}
			how = paneHowTab
		}
	}

	if err := o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnStep,
		PaneID: pane.PaneID, Details: paneCreatedDetails(how, pane.TabID) + note,
	}); err != nil {
		r := SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
		return "", &r
	}
	if err := o.Herdr.PaneRename(ctx, pane.PaneID, p.SeatID); err != nil {
		return fail("pane_rename", err, ctx.Err(), pane.PaneID)
	}
	return pane.PaneID, nil
}

// seatPaneExtraEnv is the extraEnv placeSeatPane passes to the call that
// makes the pane of a seat whose driver is driverName: its
// driver.PrimaryCLIEntry, then claudeRetryPaneEnv of cfg and driverName.
// driver.Herdr adds these after its fixed PaneEnv. Every call returns a new
// slice.
func seatPaneExtraEnv(cfg config.OrgConfig, driverName string) []string {
	return append([]string{driver.PrimaryCLIEntry(driverName)}, claudeRetryPaneEnv(cfg, driverName)...)
}

// claudeRetryPaneEnv is driver.ClaudeRetryEnv of cfg.APIWaitMinutes
// ([org].api_wait_minutes) when driverName is claude, and nil for any other
// driver: codex seats and a codex director get none of its entries, so a
// `claude -p` run inside codex does not wait long (spec
// docs/specs/2026-11-07-org-seat-resume.md, FR-8 and FR-9). A seat's pane
// gets it through seatPaneExtraEnv; a headless director's start passes it as
// the extraEnv of its pane (createWorkspaceAndPane), or exports it from its
// launch script (startCmd).
func claudeRetryPaneEnv(cfg config.OrgConfig, driverName string) []string {
	if driverName != "claude" {
		return nil
	}
	return driver.ClaudeRetryEnv(cfg.APIWaitMinutes)
}

// resolveWorkspace returns the org's herdr workspace a spawn of p's seat
// uses (plan 2026-11-06-org-herdr-single-tab, D2): the first of
// openOrgWorkspaces(events, p.OrgID) (recorded by an org-level
// EventOrgWorkspaceCreated, SeatID empty, PaneID = workspace id, with no
// later EventOrgWorkspaceClosed) that herdr's WorkspaceGet labels p.OrgID.
// One herdr does not know (its last pane was closed, or herdr lost its
// state), or labels otherwise (herdr gave the id to another workspace), is
// recorded EventOrgWorkspaceClosed, with Details `not found at spawn` or
// `label "<label>" at spawn`, and the next one is tried. "" means none is
// left, and the caller creates one. Any other WorkspaceGet error, or a
// failed append, is returned, so the spawn fails rather than make a new
// workspace over a state it cannot read. events is the manifest read under
// the org's layout lock (placeSeatPane).
func (o *Org) resolveWorkspace(ctx context.Context, p SpawnParams, events []ManifestEvent) (string, error) {
	for _, workspaceID := range openOrgWorkspaces(events, p.OrgID) {
		label, err := o.Herdr.WorkspaceGet(ctx, workspaceID)
		var why string
		switch {
		case isNotFound(err):
			why = "not found at spawn"
		case err != nil:
			return "", fmt.Errorf("check workspace %q: %w", workspaceID, err)
		case label != p.OrgID:
			why = fmt.Sprintf("label %q at spawn", label)
		default:
			return workspaceID, nil
		}
		if err := o.appendEvent(ManifestEvent{
			TS: o.now(), OrgID: p.OrgID, SeatID: "", Event: EventOrgWorkspaceClosed,
			PaneID: workspaceID, Details: why,
		}); err != nil {
			return "", fmt.Errorf("record %s for workspace %q: %w", EventOrgWorkspaceClosed, workspaceID, err)
		}
	}
	return "", nil
}

// splitParent picks the pane a spawn of seatID in orgID splits (plan
// 2026-11-06-org-herdr-single-tab, D1), from events, the manifest read
// under the org's layout lock, and panes, PaneList's answer for the
// workspace resolveWorkspace picked. The candidates are the panes of the
// org's other seats the roster has active (spawned or in flight) whose
// recorded pane herdr lists in that workspace. The one candidate is split
// to the right (paneHowSplitRight). Of two or more, the pane of the
// non-leader seat whose latest spawn_started comes last in events is split
// down (paneHowSplitDown), so the leader keeps the left half and the other
// seats share the right; were every candidate the leader's, the last
// spawned would be. With no candidate both results are "": the spawn then
// makes a tab.
func splitParent(events []ManifestEvent, orgID, seatID string, panes []driver.HerdrPane) (paneID, how string) {
	listed := make(map[string]bool, len(panes))
	for _, pane := range panes {
		listed[pane.PaneID] = true
	}
	started := make(map[string]int)
	for i, ev := range events {
		if ev.OrgID == orgID && ev.Event == EventSpawnStarted && !ev.DryRun {
			started[ev.SeatID] = i
		}
	}
	type candidate struct {
		paneID  string
		leader  bool
		started int
	}
	var candidates []candidate
	for _, seat := range Roster(events, RosterOptions{}) {
		if seat.OrgID != orgID || seat.SeatID == seatID || !seat.Active || seat.PaneID == "" || !listed[seat.PaneID] {
			continue
		}
		idx, ok := started[seat.SeatID]
		if !ok {
			idx = -1
		}
		candidates = append(candidates, candidate{paneID: seat.PaneID, leader: seat.SeatID == LeaderIdentity, started: idx})
	}
	switch len(candidates) {
	case 0:
		return "", ""
	case 1:
		return candidates[0].paneID, paneHowSplitRight
	}
	best := -1
	for i, c := range candidates {
		switch {
		case best < 0:
			best = i
		case c.leader != candidates[best].leader:
			if !c.leader {
				best = i
			}
		case c.started > candidates[best].started:
			best = i
		}
	}
	return candidates[best].paneID, paneHowSplitDown
}

// openOrgWorkspaces returns the herdr workspace ids the manifest still
// records as open for orgID: the PaneID of each real (non-dry-run)
// org-level EventOrgWorkspaceCreated with no later EventOrgWorkspaceClosed
// for the same org_id and id, oldest creation first. An org normally has at
// most one; two concurrent first spawns of an earlier version, which took no
// layout lock, could each create one. resolveWorkspace checks them in this
// order, Disband closes them all. Events with an empty PaneID name no
// workspace and are skipped.
func openOrgWorkspaces(events []ManifestEvent, orgID string) []string {
	var open []string
	for _, ev := range events {
		if ev.OrgID != orgID || ev.SeatID != "" || ev.DryRun || ev.PaneID == "" {
			continue
		}
		if ev.Event != EventOrgWorkspaceCreated && ev.Event != EventOrgWorkspaceClosed {
			continue
		}
		open = slices.DeleteFunc(open, func(id string) bool { return id == ev.PaneID })
		if ev.Event == EventOrgWorkspaceCreated {
			open = append(open, ev.PaneID)
		}
	}
	return open
}

// failStep records the end of a saga step that returned an error:
// compensation of the pane this spawn created, if one exists yet
// (closeSpawnPane: a C-c, then `herdr pane close`), followed by a
// spawn_failed event whose Details captures the failing step, the
// underlying error, and the compensation outcome. paneID (if non-empty) is
// preserved on the event so the pane stays traceable from the manifest
// alone (AC-10). A pane that could not be closed records
// spawn_close_failed instead (see failStepWithNote).
func (o *Org) failStep(p SpawnParams, step string, cause, deadlineErr error, paneID string) SpawnResult {
	return o.failStepWithNote(p, step, cause, deadlineErr, paneID, "", "")
}

// failStepWithNote is failStep plus an extra free-text note appended to
// Details, and the agmsg team the seat joined ("" before agmsg_join
// succeeded). Two note-carrying callers: the agmsg_announce failure path
// (carrying the ensureLeaderJoined outcome and the agmsg_announce Leave
// compensation forward — a missing "leader" roster entry is the most likely
// root cause of a Send rejection) and the agent_start failure path
// (carrying `agent_start_retries=N` so exhausted pane-busy retries stay
// auditable). failStep (no note) additionally covers dryRunSpawn's
// RenderRolePrompt/promptFilePath error paths (AC-10b) -- paneID is always
// "" there since a dry run never creates a real pane, so closeSpawnPane
// makes no driver call and records "no pane to compensate" for those calls,
// matching dry-run's zero-side-effect contract.
//
// Details read `step=<step> error=<cause> compensation=<outcome>`, then the
// note. outcome is `no pane to compensate` when paneID is "" (a failure
// before the seat's pane was made, or a dry run), and otherwise the C-c's
// outcome and then the close's, worded as Stop words them: `ctrl_c=ok` or
// `ctrl_c=failed: <err>`, then `pane=closed`, `pane=already closed` (herdr's
// not-found reply to the close), or `pane=close failed: <err>`.
//
// A close that failed (any error but not-found, a timeout included) leaves
// the pane, and with it the herdr agent name <org_id>_<seat_id>, behind.
// Then spawn_failed is not written; the non-state EventSpawnCloseFailed is
// written instead, with the same seat fields, the pane id, team, and the
// same Details, so the seat stays active in the roster on the spawn_step
// that recorded the pane id, and `ralph org stop` (one seat or --all) closes
// that pane and records `stopped`, as after a stop_failed (spec FR-2). The
// returned error wraps both the step's cause and the close's error and says
// how to close the pane: `herdr pane close <id>` or `ralph org stop
// --org-id <o> --seat <s>` (stopSeatCommand, with --state-dir when
// Org.InboxHintStateDir is set). A failed append of spawn_close_failed is
// joined to that error.
//
// deadlineErr is the spawn ctx's Err(), read by the caller as soon as the
// step returned, before any compensation (the agmsg_announce Leave
// included) can use up what was left of the deadline; it is nil for a step
// that makes no driver call (rendering the role prompt, writing the prompt
// file) and in a dry run. When it is context.DeadlineExceeded, the step
// failed because the spawn's one deadline (p.TimeoutMS, which every herdr
// and agmsg step shares) ran out, and the returned error, in both cases
// above, carries spawnDeadlineHint right after the step's cause; Details do
// not. The spawn's ctx is read rather than errors.Is on cause, since a
// deadline can end a step whose error does not wrap DeadlineExceeded:
// agentStartWithRetry returns the last agent_pane_busy error when the
// deadline ends its wait between attempts. herdr's own agent start
// --timeout (also p.TimeoutMS) needs no separate check: it starts counting
// after the seat's pane was made and labelled, so the spawn's ctx kills the
// herdr call first.
//
// DryRun: p.DryRun on the appended event mirrors p.DryRun exactly: it is
// always false for every real-Spawn caller (failStep/failStepWithNote are
// only reachable from the non-dry-run branch of Spawn itself, after the
// `if p.DryRun { ... }` early return) and true for dryRunSpawn's callers --
// so a dry-run failure is correctly excluded from ActiveSeatCount/roster
// like every other dry-run event, instead of fabricating a real seat's
// spawn_failed state.
func (o *Org) failStepWithNote(p SpawnParams, step string, cause, deadlineErr error, paneID, team, note string) SpawnResult {
	hint := ""
	if errors.Is(deadlineErr, context.DeadlineExceeded) {
		hint = spawnDeadlineHint(p.TimeoutMS)
	}
	compensation, closeErr := o.closeSpawnPane(paneID)
	details := fmt.Sprintf("step=%s error=%v compensation=%s", step, cause, compensation)
	if note != "" {
		details += " " + note
	}
	if closeErr != nil {
		err := fmt.Errorf("org: spawn step %s failed: %w%s; pane %q not closed, seat left active: %w; close it with: herdr pane close %s, or %s",
			step, cause, hint, paneID, closeErr, paneID, stopSeatCommand(p.OrgID, p.SeatID, o.InboxHintStateDir))
		if appendErr := o.appendEvent(ManifestEvent{
			TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnCloseFailed,
			Role: p.Role, Driver: p.Driver, Model: p.Model, Worktree: p.Cwd,
			PaneID: paneID, AgmsgTeam: team, DryRun: p.DryRun, Details: details,
		}); appendErr != nil {
			err = errors.Join(err, fmt.Errorf("org: spawn: record %s: %w", EventSpawnCloseFailed, appendErr))
		}
		return SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
	}
	_ = o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnFailed,
		Role: p.Role, Driver: p.Driver, Model: p.Model, Worktree: p.Cwd,
		PaneID: paneID, DryRun: p.DryRun, Details: details,
	})
	return SpawnResult{Outcome: SpawnOutcomeFailed, Err: fmt.Errorf("org: spawn step %s failed: %w%s", step, cause, hint)}
}

// spawnDeadlineHint is what failStepWithNote adds to a spawn's error, right
// after the step's cause, when the step failed because the spawn's deadline
// ran out. timeoutMS is p.TimeoutMS after Spawn defaulted it, so the hint
// names the value the spawn ran with.
func spawnDeadlineHint(timeoutMS int) string {
	return fmt.Sprintf(" (the spawn's --timeout-ms deadline of %d ms, shared by every herdr and agmsg step, ran out; retry with a larger --timeout-ms)", timeoutMS)
}

// compensateLeave sends a best-effort agmsg Leave for agentID from team,
// used by the agmsg_announce failure path (AC-6/tech-debt: "spawn の
// agmsg_announce(HELLO send)失敗パスの補償が...Leave しない"): by the time
// HELLO Send fails, the seat's own Join has already succeeded, so without
// this call a failed spawn leaves a stale roster entry behind. The Leave
// runs under its own driverCallTimeout deadline (callWithTimeout), not the
// spawn's ctx, which has often expired by then, so an agmsg that does not
// answer cannot hold the spawn. Errors are recorded in the returned string,
// not propagated -- like closeSpawnPane, this is inherently best-effort and
// must never itself fail the saga.
func (o *Org) compensateLeave(team, agentID string) string {
	if team == "" || agentID == "" {
		return "skipped: no team/agent to leave"
	}
	if err := o.callWithTimeout(func(ctx context.Context) error {
		return o.Agmsg.Leave(ctx, team, agentID)
	}); err != nil {
		return fmt.Sprintf("failed: %v", err)
	}
	return "ok"
}

// The ways a spawn makes a seat's pane, which paneCreatedDetails records
// (plan 2026-11-06-org-herdr-single-tab, D1 and D5): the root pane of a new
// workspace, a split of another seat's pane to the right or down, and the
// pane of a new tab.
const (
	paneHowRoot       = "root"
	paneHowSplitRight = "split-right"
	paneHowSplitDown  = "split-down"
	paneHowTab        = "tab"
)

// paneCreatedEvent is the first word of paneCreatedDetails.
const paneCreatedEvent = "pane_created"

// paneCreatedDetails is the Details of the spawn_step a spawn writes once it
// made the seat's pane and before it labels it (plan
// 2026-11-06-org-herdr-single-tab, D5): `pane_created how=<how>
// tab=<tabID>`, how being one of the paneHow values and tabID the tab
// herdr's reply put the pane in. compensateStale reads the tab back with
// paneCreatedTab, so the order of the three words and their keys are a
// contract; anything written after them is ignored.
func paneCreatedDetails(how, tabID string) string {
	return fmt.Sprintf("%s how=%s tab=%s", paneCreatedEvent, how, tabID)
}

// paneCreatedTab reads tabID back from Details paneCreatedDetails wrote. ok
// is false, and tabID "", for any other Details (the tab_created of a spawn
// before plan 2026-11-06-org-herdr-single-tab, an agent_started, ...) and
// for a pane_created whose how is none of the paneHow values or whose tab
// is empty.
func paneCreatedTab(details string) (tabID string, ok bool) {
	words := strings.Fields(details)
	if len(words) < 3 || words[0] != paneCreatedEvent {
		return "", false
	}
	how, howOK := strings.CutPrefix(words[1], "how=")
	tabID, tabOK := strings.CutPrefix(words[2], "tab=")
	if !howOK || !tabOK || tabID == "" {
		return "", false
	}
	switch how {
	case paneHowRoot, paneHowSplitRight, paneHowSplitDown, paneHowTab:
		return tabID, true
	}
	return "", false
}

// compensateStale compensates a stale in-flight saga (a prior
// spawn_started/spawn_step for the same seat, never resolved: that spawn
// died, or could not close its pane and recorded spawn_close_failed) before
// Spawn proceeds to a fresh attempt. It returns nil when Spawn goes on to
// Phase 2, after it recorded the saga's spawn_failed terminus, and otherwise
// the result Spawn returns. existing's external ids (PaneID, AgmsgTeam) are
// carried forward onto the event it writes so they remain traceable.
//
// existing's pane is one the manifest recorded, so, as Stop does, it is
// confirmed as the seat's before anything is sent to it, and only then gets
// closeSpawnPane's C-c and close (plan 2026-10-22-seat-spawn-close, D3).
// The check is confirmStaleSeatPane: confirmSeatPane's (the pane, or the
// tab of an unlabelled one, labelled with the seat id, in a workspace
// labelled with the org_id), and, when existing is the spawn_step a spawn
// wrote once it made the pane and before it labelled it (paneCreatedTab
// reads the tab from its Details), also an unlabelled pane in the tab that
// record names (plan 2026-11-06-org-herdr-single-tab, D4). Every call runs
// under its own driverCallTimeout deadline, never the spawn's ctx. The
// outcomes, as Details' `compensation=` words them:
//   - no pane recorded: `no pane to compensate`, then spawn_failed.
//   - not found: `ctrl_c=skipped pane=already closed`, then spawn_failed.
//   - another label (the pane's, the tab's of an unlabelled pane, or the
//     workspace's; errLabelMismatch): the recorded id now names something
//     else, so the pane gets no C-c and no close, and spawn_failed says
//     `ctrl_c=skipped pane=left untouched, labelled differently: <err>`.
//     Spawn goes on: if the old pane still holds the herdr agent name under
//     another id, the new spawn's agent_start fails with agent_name_taken
//     and closes its own pane.
//   - confirmed: closeSpawnPane's words, `ctrl_c=ok` or `ctrl_c=failed:
//     <err>`, then `pane=closed` or `pane=already closed` (not found by the
//     close), and spawn_failed; or, when the close failed, `pane=close
//     failed: <err>` and the refusal below.
//   - not confirmed (a get failed or timed out, or herdr has the pane but
//     not its tab or its workspace): `ctrl_c=skipped: pane not confirmed
//     pane=not closed: <err>`, the words stopSeatPane (verbs.go) gives a
//     stop_failed in the same case, and the refusal below.
//
// The refusal, when the pane was not confirmed or its close failed: the
// pane may still run the seat, so the spawn is refused with
// SpawnOutcomeFailed: no spawn_started and no rejected, but the non-state
// spawn_close_failed (refuseStaleRespawn; Details `respawn refused
// (previous_event=<event> compensation=<words>)`), so the seat stays active
// on its recorded pane, and the error says how to close it.
//
// The caller's own pane (existing.PaneID equals HERDR_PANE_ID, read via
// o.Getenv) is neither confirmed nor sent anything, since closing it would
// end the command that runs this: the spawn is a plain rejection with
// nothing written, and the error says to stop the seat from another pane.
func (o *Org) compensateStale(p SpawnParams, existing SeatStatus) *SpawnResult {
	paneID := existing.PaneID
	compensation := "no pane to compensate"
	if paneID != "" {
		if paneID == o.getenv(herdrPaneIDEnv) {
			r := SpawnResult{Outcome: SpawnOutcomeRejected, Err: fmt.Errorf("org: spawn: seat %q in org_id %q has an unfinished spawn on pane %q, the pane running this command, so it is left as it is: run %s from another pane",
				p.SeatID, p.OrgID, paneID, stopSeatCommand(p.OrgID, p.SeatID, o.InboxHintStateDir))}
			return &r
		}
		createdTabID := ""
		if existing.Event == EventSpawnStep {
			createdTabID, _ = paneCreatedTab(existing.Details)
		}
		gone, err := o.confirmStaleSeatPane(p.OrgID, p.SeatID, paneID, createdTabID)
		var closeErr error
		switch {
		case gone:
			compensation = "ctrl_c=skipped pane=already closed"
		case errors.Is(err, errLabelMismatch):
			compensation = fmt.Sprintf("ctrl_c=skipped pane=left untouched, labelled differently: %v", err)
		case err != nil:
			compensation, closeErr = fmt.Sprintf("ctrl_c=skipped: pane not confirmed pane=not closed: %v", err), err
		default:
			compensation, closeErr = o.closeSpawnPane(paneID)
		}
		if closeErr != nil {
			return o.refuseStaleRespawn(p, existing, compensation, closeErr)
		}
	}
	details := fmt.Sprintf("superseded by respawn (previous_event=%s compensation=%s)", existing.Event, compensation)
	_ = o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnFailed,
		Role: existing.Role, Driver: existing.Driver, Model: existing.Model, Worktree: existing.Worktree,
		PaneID: existing.PaneID, AgmsgTeam: existing.AgmsgTeam, Details: details,
	})
	return nil
}

// refuseStaleRespawn is compensateStale's refusal when the stale seat's pane
// was not closed (closeErr: the reason it was not confirmed, or the close's
// error): it records spawn_close_failed with existing's seat fields and
// external ids, and returns SpawnOutcomeFailed with an error that names the
// pane and says how to close it. A failed append is joined to that error.
func (o *Org) refuseStaleRespawn(p SpawnParams, existing SeatStatus, compensation string, closeErr error) *SpawnResult {
	err := fmt.Errorf("org: spawn: seat %q in org_id %q has an unfinished spawn on pane %q, not closed, so this spawn was refused and the seat left active: %w; close it with: herdr pane close %s, or %s",
		p.SeatID, p.OrgID, existing.PaneID, closeErr, existing.PaneID, stopSeatCommand(p.OrgID, p.SeatID, o.InboxHintStateDir))
	if appendErr := o.appendEvent(ManifestEvent{
		TS: o.now(), OrgID: p.OrgID, SeatID: p.SeatID, Event: EventSpawnCloseFailed,
		Role: existing.Role, Driver: existing.Driver, Model: existing.Model, Worktree: existing.Worktree,
		PaneID: existing.PaneID, AgmsgTeam: existing.AgmsgTeam,
		Details: fmt.Sprintf("respawn refused (previous_event=%s compensation=%s)", existing.Event, compensation),
	}); appendErr != nil {
		err = errors.Join(err, fmt.Errorf("org: spawn: record %s: %w", EventSpawnCloseFailed, appendErr))
	}
	r := SpawnResult{Outcome: SpawnOutcomeFailed, Err: err}
	return &r
}

// afterStaleCompensation is a no-op by default; tests reassign it (mirroring
// absPath's "package-level var, test reassigns" seam above) to inject a
// manifest mutation in the lock-free window between compensateStale's own
// write (the line just above this call site in Spawn) and Phase 2's
// re-acquire -- simulating a racer's Spawn call for the same seat that
// takes no spawn lock (an older binary) landing in that exact window, so
// Phase 2's idempotent re-check
// (self-review Cycle-2 M-2 fix) is deterministically testable without a
// real goroutine race.
var afterStaleCompensation = func() {}

// closeSpawnPane is the failStep-path compensation: a best-effort C-c to
// paneID, the pane this spawn made (placeSeatPane: the root pane of a new
// workspace, a split, or a tab's pane), then `herdr pane close` on it, each
// call under its own driverCallTimeout deadline (callWithTimeout), never the
// spawn's ctx, which has already expired when the step failed by running out
// of time. There is no label check, since the id came from this spawn's own
// herdr call moments ago. compensateStale uses
// it too, once confirmStaleSeatPane has confirmed a stale seat's pane.
// It returns the compensation outcome for Details (see failStepWithNote for
// its wording) and the reason the pane was not closed: nil when it closed,
// when herdr reported it not found (already closed), and when paneID is ""
// (no pane yet, or a dry run), which makes no driver call. A failed C-c
// alone does not count as not closed when the close succeeds.
func (o *Org) closeSpawnPane(paneID string) (string, error) {
	if paneID == "" {
		return "no pane to compensate", nil
	}
	ctrlCNote := "ctrl_c=ok"
	if err := o.callWithTimeout(func(ctx context.Context) error {
		return o.Herdr.PaneSendKeys(ctx, paneID, "C-c")
	}); err != nil {
		ctrlCNote = fmt.Sprintf("ctrl_c=failed: %v", err)
	}
	err := o.callWithTimeout(func(ctx context.Context) error {
		return o.Herdr.PaneClose(ctx, paneID)
	})
	switch {
	case err == nil:
		return ctrlCNote + " pane=closed", nil
	case isNotFound(err):
		return ctrlCNote + " pane=already closed", nil
	default:
		return fmt.Sprintf("%s pane=close failed: %v", ctrlCNote, err), err
	}
}
