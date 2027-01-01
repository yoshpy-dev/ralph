package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/yoshpy-dev/ralph/internal/insights"
	"github.com/yoshpy-dev/ralph/internal/org"
)

// writeTestEvent writes one JSON event line to a file in dir.
func writeTestEvent(t *testing.T, dir, filename, line string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(filepath.Join(dir, filename), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.WriteString(line + "\n"); err != nil {
		t.Fatal(err)
	}
}

// runInsightsCmd runs "ralph insights" with the given args and returns stdout.
func runInsightsCmd(t *testing.T, args ...string) string {
	t.Helper()
	root := NewRootCmd()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs(append([]string{"insights"}, args...))
	if err := root.Execute(); err != nil {
		t.Fatalf("command error: %v (output: %s)", err, buf.String())
	}
	return buf.String()
}

func TestInsightsCmd_NoData(t *testing.T) {
	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")
	receiptsPath := filepath.Join(dir, "receipts.jsonl")

	out := runInsightsCmd(t,
		"--events-dir", eventsDir,
		"--receipts", receiptsPath,
	)

	if !strings.Contains(out, "No insight data yet") {
		t.Errorf("expected 'No insight data yet', got:\n%s", out)
	}
	if !strings.Contains(out, eventsDir) {
		t.Errorf("expected events dir %q in output, got:\n%s", eventsDir, out)
	}
	if !strings.Contains(out, receiptsPath) {
		t.Errorf("expected receipts path %q in output, got:\n%s", receiptsPath, out)
	}
}

// TestInsightsCmd_JSONZeroData verifies that --json on an empty data dir
// emits valid JSON (not the human-readable "no data yet" message). Fix 4.
func TestInsightsCmd_JSONZeroData(t *testing.T) {
	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")
	receiptsPath := filepath.Join(dir, "receipts.jsonl")

	out := runInsightsCmd(t,
		"--events-dir", eventsDir,
		"--receipts", receiptsPath,
		"--json",
	)

	// Must be parseable JSON, not a human message.
	var agg insights.AggregateResult
	if err := json.Unmarshal([]byte(out), &agg); err != nil {
		t.Fatalf("--json zero-data output is not valid JSON: %v\noutput:\n%s", err, out)
	}
	if agg.TotalEvents != 0 {
		t.Errorf("TotalEvents = %d, want 0 (empty events dir)", agg.TotalEvents)
	}
	// Must NOT contain human-mode text.
	if strings.Contains(out, "No insight data yet") {
		t.Errorf("--json mode must not emit human message, got:\n%s", out)
	}
}

func TestInsightsCmd_HumanOutput(t *testing.T) {
	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")

	// Write a valid event.
	line := `{"schema":1,"ts":"2026-07-13T01:00:00Z","run_id":"r1","slug":"my-task","flow":"loop","phase":"verify","cycle":1,"verdict":"pass","findings":{"critical":0,"high":0,"medium":0,"low":0},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"driver":"claude","requested_model":"sonnet","effective_model":"sonnet","honored":true,"source":"pipeline"}`
	writeTestEvent(t, eventsDir, "2026-07-13-my-task.jsonl", line)

	out := runInsightsCmd(t,
		"--events-dir", eventsDir,
		"--receipts", filepath.Join(dir, "nonexistent-receipts.jsonl"),
	)

	if !strings.Contains(out, "Events") {
		t.Errorf("expected 'Events' section, got:\n%s", out)
	}
	if !strings.Contains(out, "verify") {
		t.Errorf("expected 'verify' phase in output, got:\n%s", out)
	}
	// 1 event, 1 pass
	if !strings.Contains(out, "1") {
		t.Errorf("expected count '1' in output, got:\n%s", out)
	}
	if !strings.Contains(out, "Routing") {
		t.Errorf("expected 'Routing' section, got:\n%s", out)
	}
	if !strings.Contains(out, "100%") {
		t.Errorf("expected '100%%' honored-rate, got:\n%s", out)
	}
}

func TestInsightsCmd_JSONOutput(t *testing.T) {
	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")

	line := `{"schema":1,"ts":"2026-07-13T02:00:00Z","run_id":"r2","slug":"json-task","flow":"loop","phase":"self_review","cycle":1,"verdict":"pass","findings":{"critical":0,"high":1,"medium":2,"low":3},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"driver":"claude","requested_model":"opus","effective_model":"opus","honored":true,"source":"pipeline"}`
	writeTestEvent(t, eventsDir, "2026-07-13-json-task.jsonl", line)

	out := runInsightsCmd(t,
		"--events-dir", eventsDir,
		"--receipts", filepath.Join(dir, "nonexistent.jsonl"),
		"--json",
	)

	var agg insights.AggregateResult
	if err := json.Unmarshal([]byte(out), &agg); err != nil {
		t.Fatalf("json.Unmarshal: %v\noutput:\n%s", err, out)
	}
	if agg.TotalEvents != 1 {
		t.Errorf("TotalEvents = %d, want 1", agg.TotalEvents)
	}
	sr := agg.PerPhase["self_review"]
	if sr == nil {
		t.Fatal("PerPhase[self_review] = nil")
	}
	if sr.Findings.High != 1 {
		t.Errorf("findings.high = %d, want 1", sr.Findings.High)
	}
	if sr.Findings.Medium != 2 {
		t.Errorf("findings.medium = %d, want 2", sr.Findings.Medium)
	}
	if sr.Findings.Low != 3 {
		t.Errorf("findings.low = %d, want 3", sr.Findings.Low)
	}
}

func TestInsightsCmd_EscalationShown(t *testing.T) {
	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")

	// cycle 1 fail, cycle 2 pass
	lines := []string{
		`{"schema":1,"ts":"2026-07-13T03:00:00Z","run_id":"r3","slug":"esc-task","flow":"loop","phase":"verify","cycle":1,"verdict":"fail","findings":{"critical":0,"high":0,"medium":0,"low":0},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"driver":"claude","requested_model":"sonnet","effective_model":"sonnet","honored":true,"source":"pipeline"}`,
		`{"schema":1,"ts":"2026-07-13T03:10:00Z","run_id":"r4","slug":"esc-task","flow":"loop","phase":"verify","cycle":2,"verdict":"pass","findings":{"critical":0,"high":0,"medium":0,"low":0},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"driver":"claude","requested_model":"opus","effective_model":"opus","honored":true,"source":"pipeline"}`,
	}
	for _, l := range lines {
		writeTestEvent(t, eventsDir, "2026-07-13-esc-task.jsonl", l)
	}

	out := runInsightsCmd(t,
		"--events-dir", eventsDir,
		"--receipts", filepath.Join(dir, "nonexistent.jsonl"),
	)

	if !strings.Contains(out, "esc-task") {
		t.Errorf("expected 'esc-task' in escalation section, got:\n%s", out)
	}
	if !strings.Contains(out, "cycle1=fail") {
		t.Errorf("expected 'cycle1=fail', got:\n%s", out)
	}
	if !strings.Contains(out, "final=pass") {
		t.Errorf("expected 'final=pass', got:\n%s", out)
	}
}

// TestInsightsCmd_HistoricalLoopFlowEventStillReadable is a read-compat
// regression test for org-runtime-retire-loop plan AC-6b: `ralph insights`
// must keep aggregating historical committed events recorded before Ralph
// Loop's execution scripts (scripts/ralph-orchestrator.sh,
// scripts/ralph-pipeline.sh) were retired -- flow="loop"/source="pipeline"
// is historical schema vocabulary, not an active code path. internal/insights
// has no import of any package deleted in this plan (internal/state,
// internal/action, internal/watcher, internal/ui, cmd/ralph-tui); this test
// pins that the deletion did not also break reading their historical output.
func TestInsightsCmd_HistoricalLoopFlowEventStillReadable(t *testing.T) {
	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")

	// Shaped exactly as ralph-pipeline.sh's claude -p agents used to emit
	// it pre-retirement.
	line := `{"schema":1,"ts":"2026-06-01T00:00:00Z","run_id":"legacy-1","slug":"legacy-loop-task","flow":"loop","phase":"verify","cycle":1,"verdict":"pass","findings":{"critical":0,"high":0,"medium":0,"low":0},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"driver":"claude","requested_model":"sonnet","effective_model":"sonnet","honored":true,"source":"pipeline"}`
	writeTestEvent(t, eventsDir, "2026-06-01-legacy-loop-task.jsonl", line)

	out := runInsightsCmd(t,
		"--events-dir", eventsDir,
		"--receipts", filepath.Join(dir, "nonexistent-receipts.jsonl"),
		"--json",
	)

	var agg insights.AggregateResult
	if err := json.Unmarshal([]byte(out), &agg); err != nil {
		t.Fatalf("json.Unmarshal: %v\noutput:\n%s", err, out)
	}
	if agg.TotalEvents != 1 {
		t.Errorf("TotalEvents = %d, want 1 (historical flow=loop event should still be read)", agg.TotalEvents)
	}
	verify := agg.PerPhase["verify"]
	if verify == nil {
		t.Fatal("PerPhase[verify] = nil; historical loop-flow event was not aggregated")
	}
	if verify.Verdicts.Pass != 1 {
		t.Errorf("verify.pass = %d, want 1", verify.Verdicts.Pass)
	}
}

// --- Finding kinds ---

// writeMixedKindEvents writes events with finding_kinds, without the field,
// and with an empty one, over two tasks and two phases, and returns the
// events directory.
func writeMixedKindEvents(t *testing.T) string {
	t.Helper()
	eventsDir := filepath.Join(t.TempDir(), "events")
	const (
		head = `{"schema":1,"ts":"2026-12-31T00:00:00Z","flow":"standard","cycle":1,"verdict":"pass","findings":{"critical":0,"high":0,"medium":1,"low":2},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"source":"skill"`
		old  = `,"slug":"old-task","phase":"self_review"}`
	)
	writeTestEvent(t, eventsDir, "2026-07-13-old-task.jsonl", head+old)
	writeTestEvent(t, eventsDir, "2026-12-31-new-task.jsonl", head+`,"slug":"new-task","phase":"self_review","finding_kinds":{"naming":1,"error-handling":2}}`)
	writeTestEvent(t, eventsDir, "2026-12-31-new-task.jsonl", head+`,"slug":"new-task","phase":"sync_docs","finding_kinds":{}}`)
	writeTestEvent(t, eventsDir, "2026-12-31-new-task.jsonl", head+`,"slug":"new-task","phase":"cross_review","finding_kinds":{"error-handling":1,"stale-doc":1}}`)
	return eventsDir
}

func TestInsightsCmd_FindingKindsTable(t *testing.T) {
	eventsDir := writeMixedKindEvents(t)

	out := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", filepath.Join(eventsDir, "none"))

	if !strings.Contains(out, "=== Events (4 total, 0 lines skipped) ===") {
		t.Errorf("expected all 4 events to be read, got:\n%s", out)
	}
	_, section, found := strings.Cut(out, "=== Finding kinds ===\n\n")
	if !found {
		t.Fatalf("expected a finding kinds section, got:\n%s", out)
	}
	section, _, _ = strings.Cut(section, "\n\n")
	var rows []string
	for line := range strings.Lines(section) {
		rows = append(rows, strings.Join(strings.Fields(line), " "))
	}
	want := []string{"Kind Count", "--- ---", "error-handling 3", "naming 1", "stale-doc 1"}
	if !slices.Equal(rows, want) {
		t.Errorf("finding kinds rows = %q, want %q", rows, want)
	}
}

func TestInsightsCmd_FindingKindsJSON(t *testing.T) {
	eventsDir := writeMixedKindEvents(t)

	out := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", filepath.Join(eventsDir, "none"), "--json")

	var payload struct {
		TotalEvents  int               `json:"total_events"`
		FindingKinds []json.RawMessage `json:"finding_kinds"`
	}
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("json.Unmarshal: %v\noutput:\n%s", err, out)
	}
	if payload.TotalEvents != 4 {
		t.Errorf("total_events = %d, want 4", payload.TotalEvents)
	}
	var got []string
	for _, raw := range payload.FindingKinds {
		var b bytes.Buffer
		if err := json.Compact(&b, raw); err != nil {
			t.Fatal(err)
		}
		got = append(got, b.String())
	}
	want := []string{
		`{"kind":"error-handling","count":3}`,
		`{"kind":"naming","count":1}`,
		`{"kind":"stale-doc","count":1}`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("finding_kinds = %q, want %q", got, want)
	}
}

func TestInsightsCmd_NoFindingKinds(t *testing.T) {
	eventsDir := filepath.Join(t.TempDir(), "events")
	writeTestEvent(t, eventsDir, "2026-07-13-old-task.jsonl",
		`{"schema":1,"slug":"old-task","flow":"standard","phase":"self_review","cycle":1,"verdict":"pass","findings":{"critical":0,"high":0,"medium":1,"low":0},"source":"skill"}`)

	out := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", filepath.Join(eventsDir, "none"))

	if want := "=== Finding kinds ===\n\n  (no events with finding kinds)\n"; !strings.Contains(out, want) {
		t.Errorf("expected %q, got:\n%s", want, out)
	}
}

// --- Receipts (org runtime) tests: AC-3 output contract ---

// TestInsightsCmd_ReceiptsDefaultPathFromOrgStateDir pins that omitting
// --receipts resolves the same way "ralph org" verbs resolve their state
// dir (here the default ledger of a directory outside git), landing on
// org.ReceiptsPathIn(stateDir) -- not the retired
// .harness/state/pipeline/model-receipts.jsonl path.
func TestInsightsCmd_ReceiptsDefaultPathFromOrgStateDir(t *testing.T) {
	t.Chdir(t.TempDir())
	stateDir, source, err := org.ResolveOrgStateDir("", false)
	if err != nil || source != "cwd" {
		t.Fatalf("the default ledger = %q, %q, %v; want the cwd's, outside git", stateDir, source, err)
	}

	receiptsPath := org.ReceiptsPathIn(stateDir)
	store := org.NewReceiptStoreAtPath(receiptsPath)
	if err := store.Append(org.Receipt{
		TS:             "2026-08-03T01:00:00Z",
		OrgID:          "demo",
		SeatID:         "lead",
		Driver:         "claude",
		CommandedModel: "opus",
		Honored:        org.HonoredTrue,
	}); err != nil {
		t.Fatalf("append receipt: %v", err)
	}

	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")

	out := runInsightsCmd(t, "--events-dir", eventsDir)

	if !strings.Contains(out, "ORG demo") || !strings.Contains(out, "SEAT lead") {
		t.Errorf("expected default-path receipts (resolved to the default ledger) to be read, got:\n%s", out)
	}
	if !strings.Contains(out, receiptsPath) {
		t.Errorf("expected resolved receipts path %q in output, got:\n%s", receiptsPath, out)
	}
}

// TestInsightsCmd_ReceiptsExplicitFlagOverridesDefault pins that an explicit
// --receipts always wins over the org-state-dir default, even when
// --state-dir names a different (receipts-less) directory.
func TestInsightsCmd_ReceiptsExplicitFlagOverridesDefault(t *testing.T) {
	emptyStateDir := t.TempDir()

	dir := t.TempDir()
	explicitPath := filepath.Join(dir, "explicit-receipts.jsonl")
	store := org.NewReceiptStoreAtPath(explicitPath)
	if err := store.Append(org.Receipt{
		TS:             "2026-08-03T02:00:00Z",
		OrgID:          "acme",
		SeatID:         "reviewer",
		Driver:         "codex",
		CommandedModel: "sonnet",
		Honored:        org.HonoredFalse,
	}); err != nil {
		t.Fatalf("append receipt: %v", err)
	}

	eventsDir := filepath.Join(dir, "events")
	out := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", explicitPath, "--state-dir", emptyStateDir)

	if !strings.Contains(out, "ORG acme") || !strings.Contains(out, "SEAT reviewer") {
		t.Errorf("expected explicit --receipts file to be read, got:\n%s", out)
	}
	defaultPath := org.ReceiptsPathIn(emptyStateDir)
	if strings.Contains(out, defaultPath) {
		t.Errorf("expected the --state-dir path %q to be ignored when --receipts is explicit, got:\n%s", defaultPath, out)
	}
}

// appendInsightsReceipt appends one honored receipt for orgID's seatID to
// the receipts file at path.
func appendInsightsReceipt(t *testing.T, path, orgID, seatID string) {
	t.Helper()
	if err := org.NewReceiptStoreAtPath(path).Append(org.Receipt{
		TS:             "2026-10-30T00:00:00Z",
		OrgID:          orgID,
		SeatID:         seatID,
		Driver:         "claude",
		CommandedModel: "opus",
		Honored:        org.HonoredTrue,
	}); err != nil {
		t.Fatalf("append a receipt to %s: %v", path, err)
	}
}

// TestInsightsCmd_StateDirFlagNamesTheReceiptsLedger pins that, without
// --receipts, --state-dir names the ledger whose model-receipts.jsonl is
// read (plan 2026-10-30-org-state-dir-local, AC7).
func TestInsightsCmd_StateDirFlagNamesTheReceiptsLedger(t *testing.T) {
	stateDir := t.TempDir()
	receiptsPath := org.ReceiptsPathIn(stateDir)
	appendInsightsReceipt(t, receiptsPath, "demo", "lead")

	out := runInsightsCmd(t, "--events-dir", filepath.Join(t.TempDir(), "events"), "--state-dir", stateDir)

	if !strings.Contains(out, "ORG demo  SEAT lead") {
		t.Errorf("expected the receipts of --state-dir's ledger to be read, got:\n%s", out)
	}
	if !strings.Contains(out, "=== Receipts (org runtime model-receipts: "+receiptsPath+") ===") {
		t.Errorf("expected the receipts path %q in the section header, got:\n%s", receiptsPath, out)
	}
}

// TestInsightsCmd_ReceiptsFlagOverridesStateDir pins that --receipts wins
// over --state-dir: the explicit file is read, and the ledger's receipts
// are not (plan 2026-10-30-org-state-dir-local, AC7).
func TestInsightsCmd_ReceiptsFlagOverridesStateDir(t *testing.T) {
	stateDir := t.TempDir()
	appendInsightsReceipt(t, org.ReceiptsPathIn(stateDir), "demo", "lead")
	explicitPath := filepath.Join(t.TempDir(), "explicit-receipts.jsonl")
	appendInsightsReceipt(t, explicitPath, "acme", "reviewer")

	out := runInsightsCmd(t, "--events-dir", filepath.Join(t.TempDir(), "events"),
		"--state-dir", stateDir, "--receipts", explicitPath)

	if !strings.Contains(out, "ORG acme  SEAT reviewer") || !strings.Contains(out, explicitPath) {
		t.Errorf("expected the --receipts file %s to be read, got:\n%s", explicitPath, out)
	}
	if ledgerReceipts := org.ReceiptsPathIn(stateDir); strings.Contains(out, "ORG demo") || strings.Contains(out, ledgerReceipts) {
		t.Errorf("expected --state-dir's receipts %s to be ignored when --receipts is passed, got:\n%s", ledgerReceipts, out)
	}
}

// TestInsightsCmd_ReceiptsTextContractExample pins the exact text-output
// contract from the plan (AC-3): "ORG demo  SEAT lead  commanded=opus
// honored: true=3 false=1 unknown=2  rate=75% (unknown 2 excluded)".
func TestInsightsCmd_ReceiptsTextContractExample(t *testing.T) {
	dir := t.TempDir()
	receiptsPath := filepath.Join(dir, "model-receipts.jsonl")
	store := org.NewReceiptStoreAtPath(receiptsPath)

	ts := []string{
		"2026-08-03T01:00:00Z", "2026-08-03T01:01:00Z", "2026-08-03T01:02:00Z",
		"2026-08-03T01:03:00Z", "2026-08-03T01:04:00Z", "2026-08-03T01:05:00Z",
	}
	honored := []string{org.HonoredTrue, org.HonoredTrue, org.HonoredTrue, org.HonoredFalse, org.HonoredUnknown, org.HonoredUnknown}
	for i := range ts {
		if err := store.Append(org.Receipt{
			TS:             ts[i],
			OrgID:          "demo",
			SeatID:         "lead",
			Driver:         "claude",
			CommandedModel: "opus",
			Honored:        honored[i],
		}); err != nil {
			t.Fatalf("append receipt %d: %v", i, err)
		}
	}

	eventsDir := filepath.Join(dir, "events")
	out := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", receiptsPath)

	want := "ORG demo  SEAT lead  commanded=opus  honored: true=3 false=1 unknown=2  rate=75% (unknown 2 excluded)"
	if !strings.Contains(out, want) {
		t.Errorf("expected AC-3 contract line:\n  %s\ngot:\n%s", want, out)
	}
}

// TestInsightsCmd_ReceiptsNoCommandedModelShowsCLIDefault pins self-review
// N1 of plan 2026-11-05-org-role-models: a seat whose receipts all commanded
// "" (started without --model, on its driver CLI's default) is shown as
// commanded=(CLI default) in the text, as spawn's line shows it, not with an
// empty value; --json keeps its commanded_models empty, and a seat with a
// commanded model is shown as before.
func TestInsightsCmd_ReceiptsNoCommandedModelShowsCLIDefault(t *testing.T) {
	dir := t.TempDir()
	receiptsPath := filepath.Join(dir, "model-receipts.jsonl")
	store := org.NewReceiptStoreAtPath(receiptsPath)
	for _, r := range []org.Receipt{
		{TS: "2026-11-05T01:00:00Z", OrgID: "demo", SeatID: "reviewer", Driver: "codex", CommandedModel: "", Honored: org.HonoredUnknown},
		{TS: "2026-11-05T01:01:00Z", OrgID: "demo", SeatID: "reviewer", Driver: "codex", CommandedModel: "", Honored: org.HonoredUnknown},
		{TS: "2026-11-05T01:02:00Z", OrgID: "demo", SeatID: "leader", Driver: "claude", CommandedModel: "opus", Honored: org.HonoredTrue},
	} {
		if err := store.Append(r); err != nil {
			t.Fatalf("append receipt: %v", err)
		}
	}
	eventsDir := filepath.Join(dir, "events")

	out := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", receiptsPath)
	for _, want := range []string{
		"ORG demo  SEAT reviewer  commanded=" + org.CLIDefaultModelText + "  honored: true=0 false=0 unknown=2  rate=n/a (unknown 2 excluded)",
		"ORG demo  SEAT leader  commanded=opus  honored: true=1 false=0 unknown=0  rate=100% (unknown 0 excluded)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("expected the line:\n  %s\ngot:\n%s", want, out)
		}
	}
	if strings.Contains(out, "commanded=  ") {
		t.Errorf("a seat is shown with an empty commanded model:\n%s", out)
	}

	jsonOut := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", receiptsPath, "--json")
	var payload struct {
		Receipts struct {
			Orgs []struct {
				OrgID string `json:"org_id"`
				Seats []struct {
					SeatID          string   `json:"seat_id"`
					CommandedModels []string `json:"commanded_models"`
				} `json:"seats"`
			} `json:"orgs"`
		} `json:"receipts"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &payload); err != nil {
		t.Fatalf("json.Unmarshal: %v\noutput:\n%s", err, jsonOut)
	}
	found := false
	for _, o := range payload.Receipts.Orgs {
		for _, s := range o.Seats {
			if o.OrgID == "demo" && s.SeatID == "reviewer" {
				found = true
				if len(s.CommandedModels) != 0 {
					t.Errorf("--json commanded_models of demo/reviewer = %q; want it empty, as recorded", s.CommandedModels)
				}
			}
		}
	}
	if !found {
		t.Errorf("--json has no seat demo/reviewer:\n%s", jsonOut)
	}
}

// TestInsightsCmd_ReceiptsZeroMessage pins the "no org receipts found
// (path)" single-line message for a receipts file with zero lines.
func TestInsightsCmd_ReceiptsZeroMessage(t *testing.T) {
	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")
	// At least one event so the top-level "No insight data yet" early
	// return does not mask the receipts-section message under test.
	writeTestEvent(t, eventsDir, "2026-08-03-task.jsonl",
		`{"schema":1,"ts":"2026-08-03T00:00:00Z","run_id":"r1","slug":"task","flow":"loop","phase":"verify","cycle":1,"verdict":"pass","findings":{"critical":0,"high":0,"medium":0,"low":0},"triage":{"action_required":0,"worth_considering":0,"dismissed":0},"driver":"claude","requested_model":"sonnet","effective_model":"sonnet","honored":true,"source":"pipeline"}`)

	receiptsPath := filepath.Join(dir, "missing-receipts.jsonl")
	out := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", receiptsPath)

	wantMsg := "no org receipts found (" + receiptsPath + ")"
	if !strings.Contains(out, wantMsg) {
		t.Errorf("expected %q, got:\n%s", wantMsg, out)
	}
}

// TestInsightsCmd_ReceiptsJSONSchema pins the AC-3 JSON schema for the
// receipts section: {"path":...,"orgs":[...],"skipped_lines":N}, identical
// shape whether or not any receipts were found.
func TestInsightsCmd_ReceiptsJSONSchema(t *testing.T) {
	dir := t.TempDir()
	eventsDir := filepath.Join(dir, "events")
	receiptsPath := filepath.Join(dir, "missing-receipts.jsonl")

	out := runInsightsCmd(t, "--events-dir", eventsDir, "--receipts", receiptsPath, "--json")

	var payload map[string]json.RawMessage
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("json.Unmarshal: %v\noutput:\n%s", err, out)
	}
	var receiptsSection map[string]json.RawMessage
	if err := json.Unmarshal(payload["receipts"], &receiptsSection); err != nil {
		t.Fatalf("json.Unmarshal receipts section: %v\nreceipts: %s", err, payload["receipts"])
	}
	for _, key := range []string{"path", "orgs", "skipped_lines"} {
		if _, ok := receiptsSection[key]; !ok {
			t.Errorf("receipts JSON missing key %q, got: %s", key, payload["receipts"])
		}
	}
	// Orgs must be an empty array, not null -- pretty-printed output
	// (enc.SetIndent) inserts whitespace, so parse rather than substring-match.
	rawOrgs := strings.TrimSpace(string(receiptsSection["orgs"]))
	if rawOrgs == "null" {
		t.Errorf("expected empty orgs array (not null), got: %s", payload["receipts"])
	}
	var orgs []json.RawMessage
	if err := json.Unmarshal(receiptsSection["orgs"], &orgs); err != nil {
		t.Fatalf("json.Unmarshal orgs: %v", err)
	}
	if len(orgs) != 0 {
		t.Errorf("orgs = %d entries, want 0", len(orgs))
	}
}

// runBackfillCmd runs "ralph insights backfill" with the given args and returns stdout.
func runBackfillCmd(t *testing.T, args ...string) string {
	t.Helper()
	root := NewRootCmd()
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetErr(&buf)
	root.SetArgs(append([]string{"insights", "backfill"}, args...))
	if err := root.Execute(); err != nil {
		t.Fatalf("command error: %v (output: %s)", err, buf.String())
	}
	return buf.String()
}

func TestBackfillCmd_DryRun(t *testing.T) {
	// Use the package testdata/reports fixtures as the reports dir.
	reportsDir := filepath.Join("..", "insights", "testdata", "reports")
	eventsDir := t.TempDir()

	out := runBackfillCmd(t,
		"--reports-dir", reportsDir,
		"--events-dir", eventsDir,
	)

	if !strings.Contains(out, "dry-run") {
		t.Errorf("expected 'dry-run' in output, got:\n%s", out)
	}
	// At least some events should be derivable.
	if !strings.Contains(out, "verify") && !strings.Contains(out, "self_review") {
		t.Errorf("expected phase names in output, got:\n%s", out)
	}
	// Dry-run must not write any files.
	entries, err := os.ReadDir(eventsDir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("dry-run wrote %d files, want 0", len(entries))
	}
}

func TestBackfillCmd_Apply(t *testing.T) {
	reportsDir := filepath.Join("..", "insights", "testdata", "reports")
	eventsDir := t.TempDir()

	out := runBackfillCmd(t,
		"--reports-dir", reportsDir,
		"--events-dir", eventsDir,
		"--apply",
	)

	if !strings.Contains(out, "applied") {
		t.Errorf("expected 'applied' in output, got:\n%s", out)
	}

	// At least one event file should exist.
	entries, err := os.ReadDir(eventsDir)
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}
	if len(entries) == 0 {
		t.Error("apply wrote 0 files, expected at least 1")
	}
}

func TestBackfillCmd_Idempotent(t *testing.T) {
	reportsDir := filepath.Join("..", "insights", "testdata", "reports")
	eventsDir := t.TempDir()

	// First apply.
	runBackfillCmd(t, "--reports-dir", reportsDir, "--events-dir", eventsDir, "--apply")

	// Second apply: output must say 0 new events written.
	out := runBackfillCmd(t, "--reports-dir", reportsDir, "--events-dir", eventsDir, "--apply")
	if !strings.Contains(out, "0 new events") {
		t.Errorf("second apply: expected '0 new events', got:\n%s", out)
	}
}
