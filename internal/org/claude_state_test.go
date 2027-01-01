package org

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/yoshpy-dev/ralph/internal/org/driver"
)

// claudeStateHerdr is a herdr client for readClaudeState: the session ID it
// reports per agent name and the foreground process group per pane. Its
// calls, in order, are in log, as are those of the reader
// claudeStateFixture wires.
type claudeStateHerdr struct {
	*fakeHerdr
	log       *[]string
	sessions  map[string]string // herdr agent name -> session ID ("" or no entry: agent_session is null)
	agentErr  error             // AgentGet's error
	agentOut  string            // AgentGet's reply in place of the one built from sessions
	panePIDs  map[string]int    // pane id -> foreground process group (no entry: pane_not_found)
	hangAgent bool              // AgentGet does not answer until its ctx ends
	hangPane  bool              // PaneProcessInfo does not answer until its ctx ends
}

func (h *claudeStateHerdr) AgentGet(ctx context.Context, target string) (string, error) {
	*h.log = append(*h.log, "agent get "+target)
	switch {
	case h.hangAgent:
		<-ctx.Done()
		return "", ctx.Err()
	case h.agentErr != nil:
		return "", h.agentErr
	case h.agentOut != "":
		return h.agentOut, nil
	}
	session := "null"
	if id := h.sessions[target]; id != "" {
		session = fmt.Sprintf(`{"agent":"claude","kind":"id","source":"herdr:claude","value":%q}`, id)
	}
	return fmt.Sprintf(`{"id":"cli:agent:get","result":{"agent":{"agent":"claude","agent_session":%s,"agent_status":"done","cwd":"/work/a","name":%q},"type":"agent_info"}}`, session, target), nil
}

func (h *claudeStateHerdr) PaneProcessInfo(ctx context.Context, paneID string) (int, error) {
	*h.log = append(*h.log, "pane process-info "+paneID)
	if h.hangPane {
		<-ctx.Done()
		return 0, ctx.Err()
	}
	pid, ok := h.panePIDs[paneID]
	if !ok {
		return 0, driver.NewHerdrError(driver.HerdrCodePaneNotFound, "pane not found")
	}
	return pid, nil
}

// claudeListRunner is a driver.Runner that prints out for `claude agents
// --json`.
type claudeListRunner struct{ out string }

func (r claudeListRunner) Run(context.Context, string, ...string) (string, error) { return r.out, nil }

// The two seats of claudeStateFixture, which run in one cwd.
var (
	claudeSeatA = claudeSeat{driver: "claude", agentName: "org_a", paneID: "w1:p1"}
	claudeSeatB = claudeSeat{driver: "claude", agentName: "org_b", paneID: "w1:p2"}
)

// claudeStateFixture is an Org whose `claude agents --json` prints list, read
// by driver.ListClaudeAgents, and whose herdr knows the session and the pid
// of claudeSeatA (session-a, 101) and claudeSeatB (session-b, 102).
func claudeStateFixture(list string) (*Org, *claudeStateHerdr) {
	h := &claudeStateHerdr{
		fakeHerdr: &fakeHerdr{},
		log:       &[]string{},
		sessions:  map[string]string{"org_a": "session-a", "org_b": "session-b"},
		panePIDs:  map[string]int{"w1:p1": 101, "w1:p2": 102},
	}
	o := &Org{Herdr: h, ClaudeAgents: func(ctx context.Context) ([]driver.ClaudeAgent, error) {
		*h.log = append(*h.log, "claude agents")
		return driver.ListClaudeAgents(ctx, claudeListRunner{list}, driver.ClaudeConfigDir{})
	}}
	return o, h
}

// claudeRow is a row of `claude agents --json`, in the one cwd every row of
// these tests has.
func claudeRow(pid int, sessionID, rest string) string {
	return fmt.Sprintf(`{"pid":%d,"cwd":"/work/a","kind":"interactive","startedAt":1798700000000,"sessionId":%q,"name":"n",%s}`, pid, sessionID, rest)
}

func claudeList(rows ...string) string { return "[" + strings.Join(rows, ",") + "]" }

// TestReadClaudeState_TwoSeatsOfOneCwd: each of two seats of the same cwd
// gets its own row, whichever order the rows are in, by the session ID and,
// with none from herdr, by the pid (AC1).
func TestReadClaudeState_TwoSeatsOfOneCwd(t *testing.T) {
	rowA := claudeRow(101, "session-a", `"status":"busy"`)
	rowB := claudeRow(102, "session-b", `"status":"waiting","waitingFor":"dialog open"`)
	for _, order := range []struct {
		name string
		list string
	}{
		{"a first", claudeList(rowA, rowB)},
		{"b first", claudeList(rowB, rowA)},
	} {
		for _, by := range []string{"session ID", "pid"} {
			t.Run(order.name+" by "+by, func(t *testing.T) {
				o, h := claudeStateFixture(order.list)
				if by == "pid" {
					h.sessions = nil
				}
				if got, want := o.readClaudeState(context.Background(), claudeSeatA), (claudeState{status: claudeStatusBusy}); got != want {
					t.Errorf("seat a = %+v, want %+v", got, want)
				}
				if got, want := o.readClaudeState(context.Background(), claudeSeatB), (claudeState{status: claudeStatusWaiting, reason: "dialog open"}); got != want {
					t.Errorf("seat b = %+v, want %+v", got, want)
				}
			})
		}
	}
}

// TestReadClaudeState_Match pins which row is the seat's (claudeSeatA), and
// which calls it takes to find it. An unreadable state's reason must hold
// every text of wantReason.
func TestReadClaudeState_Match(t *testing.T) {
	bySession := []string{"agent get org_a", "claude agents"}
	byPID := []string{"agent get org_a", "claude agents", "pane process-info w1:p1"}
	other := claudeRow(900, "session-x", `"status":"idle"`)
	tests := []struct {
		name       string
		list       string
		herdr      func(h *claudeStateHerdr)
		want       claudeState
		wantReason []string
		wantCalls  []string
	}{
		{
			name: "by session ID, with a pid herdr is not asked about",
			list: claudeList(other, claudeRow(555, "session-a", `"status":"idle"`)),
			want: claudeState{status: claudeStatusIdle}, wantCalls: bySession,
		},
		{
			name:  "herdr has no session ID",
			list:  claudeList(other, claudeRow(101, "session-a", `"status":"busy"`)),
			herdr: func(h *claudeStateHerdr) { h.sessions = nil },
			want:  claudeState{status: claudeStatusBusy}, wantCalls: byPID,
		},
		{
			name:  "herdr has no session ID and a row has none either",
			list:  claudeList(claudeRow(900, "", `"status":"busy"`), claudeRow(101, "session-a", `"status":"idle"`)),
			herdr: func(h *claudeStateHerdr) { h.sessions = nil },
			want:  claudeState{status: claudeStatusIdle}, wantCalls: byPID,
		},
		{
			name:  "herdr's session ID is an old one",
			list:  claudeList(other, claudeRow(101, "session-new", `"status":"busy"`)),
			herdr: func(h *claudeStateHerdr) { h.sessions["org_a"] = "session-old" },
			want:  claudeState{status: claudeStatusBusy}, wantCalls: byPID,
		},
		{
			name: "two rows have the session ID, one the pid",
			list: claudeList(claudeRow(900, "session-a", `"status":"busy"`), claudeRow(101, "session-a", `"status":"waiting","waitingFor":"input needed"`)),
			want: claudeState{status: claudeStatusWaiting, reason: "input needed"}, wantCalls: byPID,
		},
		{
			name:  "herdr does not know the agent",
			list:  claudeList(claudeRow(101, "session-a", `"status":"idle"`)),
			herdr: func(h *claudeStateHerdr) { h.agentErr = driver.NewHerdrError(driver.HerdrCodeAgentNotFound, "gone") },
			want:  claudeState{status: claudeStatusIdle}, wantCalls: byPID,
		},
		{
			name:  "herdr's reply is not JSON",
			list:  claudeList(claudeRow(101, "session-a", `"status":"idle"`)),
			herdr: func(h *claudeStateHerdr) { h.agentOut = "done" },
			want:  claudeState{status: claudeStatusIdle}, wantCalls: byPID,
		},
		{
			name: "no session at all", list: "[]",
			wantReason: []string{"0 rows have the session ID", "0 rows have the pid 101"}, wantCalls: byPID,
		},
		{
			name: "no row of the seat", list: claudeList(other),
			wantReason: []string{"0 rows have the session ID", "0 rows have the pid 101"}, wantCalls: byPID,
		},
		{
			name:       "two rows have the session ID and two the pid",
			list:       claudeList(claudeRow(101, "session-a", `"status":"idle"`), claudeRow(101, "session-a", `"status":"idle"`)),
			wantReason: []string{"2 rows have the session ID", "2 rows have the pid 101"}, wantCalls: byPID,
		},
		{
			name:       "no session ID and no pid from herdr",
			list:       claudeList(claudeRow(101, "session-a", `"status":"idle"`), `{"status":"idle"}`),
			herdr:      func(h *claudeStateHerdr) { h.sessions, h.panePIDs = nil, nil },
			wantReason: []string{"no session ID from herdr", "agent_session.value", "no pid from herdr", "pane_not_found"}, wantCalls: byPID,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o, h := claudeStateFixture(tt.list)
			if tt.herdr != nil {
				tt.herdr(h)
			}
			got := o.readClaudeState(context.Background(), claudeSeatA)
			if tt.wantReason != nil {
				wantClaudeUnreadable(t, got, tt.wantReason...)
			} else if got != tt.want {
				t.Errorf("state = %+v, want %+v", got, tt.want)
			}
			if !slices.Equal(*h.log, tt.wantCalls) {
				t.Errorf("calls = %q, want %q", *h.log, tt.wantCalls)
			}
		})
	}
}

// wantClaudeUnreadable fails the test unless got is unreadable for a reason
// that holds every one of parts.
func wantClaudeUnreadable(t *testing.T, got claudeState, parts ...string) {
	t.Helper()
	if got.status != claudeStatusUnreadable || got.readable() {
		t.Fatalf("state = %+v, want an unreadable one", got)
	}
	for _, part := range parts {
		if !strings.Contains(got.reason, part) {
			t.Errorf("reason %q does not hold %q", got.reason, part)
		}
	}
}

// TestReadClaudeState_Status: what each status of the seat's row is read as.
func TestReadClaudeState_Status(t *testing.T) {
	for _, tt := range []struct {
		rest string
		want claudeState
	}{
		{`"status":"idle"`, claudeState{status: claudeStatusIdle}},
		{`"status":"busy"`, claudeState{status: claudeStatusBusy}},
		{`"status":"waiting","waitingFor":"permission prompt"`, claudeState{status: claudeStatusWaiting, reason: "permission prompt"}},
		{`"status":"waiting"`, claudeState{status: claudeStatusWaiting}},
	} {
		o, _ := claudeStateFixture(claudeList(claudeRow(101, "session-a", tt.rest)))
		got := o.readClaudeState(context.Background(), claudeSeatA)
		if got != tt.want || !got.readable() {
			t.Errorf("%s: state = %+v, want the readable %+v", tt.rest, got, tt.want)
		}
	}
	for _, rest := range []string{`"status":"dreaming"`, `"status":""`, `"status":"Busy"`, `"status":"unreadable"`, `"waitingFor":"dialog open"`} {
		o, h := claudeStateFixture(claudeList(claudeRow(101, "session-a", rest)))
		wantClaudeUnreadable(t, o.readClaudeState(context.Background(), claudeSeatA), "unknown status")
		if want := []string{"agent get org_a", "claude agents"}; !slices.Equal(*h.log, want) {
			t.Errorf("%s: calls = %q, want %q: the row was found, so its pid is not looked up", rest, *h.log, want)
		}
	}
}

// TestReadClaudeState_ListFails: every failure of `claude agents --json` is
// unreadable, and the pid, which has no row to match, is not looked up.
func TestReadClaudeState_ListFails(t *testing.T) {
	o, _ := claudeStateFixture("no active sessions")
	wantClaudeUnreadable(t, o.readClaudeState(context.Background(), claudeSeatA), "claude agents --json", "JSON")

	o, h := claudeStateFixture("[]")
	o.ClaudeAgents = func(context.Context) ([]driver.ClaudeAgent, error) {
		// The rows of a failed call must not count.
		return []driver.ClaudeAgent{{PID: 101, SessionID: "session-a", Status: "idle"}}, errors.New("claude: exit status 1: boom")
	}
	wantClaudeUnreadable(t, o.readClaudeState(context.Background(), claudeSeatA), "exit status 1: boom")
	if want := []string{"agent get org_a"}; !slices.Equal(*h.log, want) {
		t.Errorf("calls = %q, want %q", *h.log, want)
	}
}

// TestReadClaudeState_CallsNothing: with no reader, and for a seat that is
// not claude's, neither claude nor herdr is called.
func TestReadClaudeState_CallsNothing(t *testing.T) {
	list := claudeList(claudeRow(101, "session-a", `"status":"idle"`))
	o, h := claudeStateFixture(list)
	o.ClaudeAgents = nil
	wantClaudeUnreadable(t, o.readClaudeState(context.Background(), claudeSeatA), "does not read claude agents --json")
	if len(*h.log) != 0 {
		t.Errorf("no reader: calls = %q, want none", *h.log)
	}
	for _, name := range []string{"codex", ""} {
		o, h := claudeStateFixture(list)
		seat := claudeSeatA
		seat.driver = name
		wantClaudeUnreadable(t, o.readClaudeState(context.Background(), seat), fmt.Sprintf("driver is %q", name))
		if len(*h.log) != 0 {
			t.Errorf("driver %q: calls = %q, want none", name, *h.log)
		}
	}
}

// TestReadClaudeState_HerdrClientWithoutTheProbes: a client that runs
// neither `agent get` nor `pane process-info` leaves nothing to match by.
func TestReadClaudeState_HerdrClientWithoutTheProbes(t *testing.T) {
	o, _ := claudeStateFixture(claudeList(claudeRow(101, "session-a", `"status":"idle"`)))
	o.Herdr = &fakeHerdr{}
	wantClaudeUnreadable(t, o.readClaudeState(context.Background(), claudeSeatA),
		"cannot run herdr agent get", "cannot run herdr pane process-info")
}

// TestReadClaudeState_CallThatNeverAnswers: each of the three calls ends at
// driverCallTimeout, and what the others found still counts. The caller's
// ctx here has no deadline of its own.
func TestReadClaudeState_CallThatNeverAnswers(t *testing.T) {
	list := claudeList(claudeRow(101, "session-a", `"status":"busy"`))
	hangList := func(o *Org, _ *claudeStateHerdr) {
		o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
			<-ctx.Done()
			return nil, ctx.Err()
		}
	}
	for _, tt := range []struct {
		name       string
		hang       func(o *Org, h *claudeStateHerdr)
		want       claudeState
		wantReason []string
	}{
		{name: "claude agents", hang: hangList, wantReason: []string{"deadline exceeded"}},
		{name: "herdr agent get", hang: func(_ *Org, h *claudeStateHerdr) { h.hangAgent = true }, want: claudeState{status: claudeStatusBusy}},
		{name: "herdr pane process-info", hang: func(_ *Org, h *claudeStateHerdr) { h.sessions, h.hangPane = nil, true }, wantReason: []string{"no pid from herdr", "deadline exceeded"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			o, h := claudeStateFixture(list)
			o.DriverCallTimeout = 20 * time.Millisecond
			tt.hang(o, h)
			got := readClaudeStateWithin(t, o, context.Background(), 5*time.Second)
			if tt.wantReason != nil {
				wantClaudeUnreadable(t, got, tt.wantReason...)
			} else if got != tt.want {
				t.Errorf("state = %+v, want %+v", got, tt.want)
			}
		})
	}

	// The caller's ctx ends the read too, when it is the shorter one.
	t.Run("the caller's deadline", func(t *testing.T) {
		o, h := claudeStateFixture(list)
		o.DriverCallTimeout = time.Hour
		hangList(o, h)
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
		defer cancel()
		wantClaudeUnreadable(t, readClaudeStateWithin(t, o, ctx, 5*time.Second), "deadline exceeded")
	})
}

// TestReadClaudeState_ClaudesOwnDeadline: `claude agents --json` gets
// claudeAgentsCallTimeout, or driverCallTimeout when that is shorter, and only
// its own time running out marks the state timedOut.
func TestReadClaudeState_ClaudesOwnDeadline(t *testing.T) {
	for _, tt := range []struct{ call, want time.Duration }{
		{0, claudeAgentsCallTimeout}, // the default, 10 s
		{time.Hour, claudeAgentsCallTimeout},
		{time.Second, time.Second},
	} {
		o, _ := claudeStateFixture("[]")
		o.DriverCallTimeout = tt.call
		o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
			deadline, ok := ctx.Deadline()
			if left := time.Until(deadline); !ok || left > tt.want || left < tt.want-500*time.Millisecond {
				t.Errorf("DriverCallTimeout %v: claude has %v (%v), want %v", tt.call, left, ok, tt.want)
			}
			return nil, errors.New("claude: exit status 1")
		}
		if got := o.readClaudeState(context.Background(), claudeSeatA); got.timedOut {
			t.Errorf("state = %+v; want a failure that is no time-out", got)
		}
	}

	o, h := claudeStateFixture("[]")
	o.DriverCallTimeout = 20 * time.Millisecond
	h.sessions, h.hangPane = nil, true
	if got := readClaudeStateWithin(t, o, context.Background(), 5*time.Second); got.timedOut {
		t.Errorf("herdr did not answer: state = %+v; want no time-out of claude", got)
	}
	o.ClaudeAgents = func(ctx context.Context) ([]driver.ClaudeAgent, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	if got := readClaudeStateWithin(t, o, context.Background(), 5*time.Second); !got.timedOut || got.readable() {
		t.Errorf("claude did not answer: state = %+v; want an unreadable one, timed out", got)
	}
}

// readClaudeStateWithin is o's readClaudeState of claudeSeatA, and fails the
// test when it takes longer than limit, rather than hang.
func readClaudeStateWithin(t *testing.T, o *Org, ctx context.Context, limit time.Duration) claudeState {
	t.Helper()
	done := make(chan claudeState, 1)
	go func() { done <- o.readClaudeState(ctx, claudeSeatA) }()
	select {
	case got := <-done:
		return got
	case <-time.After(limit):
		t.Fatalf("readClaudeState did not return within %v", limit)
		return claudeState{}
	}
}

func TestHerdrAgentSessionID(t *testing.T) {
	// The reply docs/evidence/org-recheck-2026-10-24/watch-status-hooks-matcher.json
	// recorded, cut to what is read.
	real := `{"id":"cli:agent:get","result":{"agent":{"agent":"claude","agent_session":{"agent":"claude","kind":"id","source":"herdr:claude","value":"session-4"},"agent_status":"done"},"type":"agent_info"}}` + "\n"
	if got, err := herdrAgentSessionID(real); err != nil || got != "session-4" {
		t.Fatalf("herdrAgentSessionID(real reply) = %q, %v; want session-4", got, err)
	}
	for _, bad := range []string{"", "session-4", `{"result":{}}`, `{"result":{"agent":{"agent_session":null}}}`,
		`{"result":{"agent":{"agent_session":{"value":""}}}}`, `{"result":{"agent":{"agent_session":"session-4"}}}`} {
		if got, err := herdrAgentSessionID(bad); err == nil || got != "" {
			t.Errorf("herdrAgentSessionID(%q) = %q, %v; want an error", bad, got, err)
		}
	}
}

// TestClaudeStateHold: a failed read after busy or waiting keeps that state,
// and only a later readable state replaces it (AC2).
func TestClaudeStateHold(t *testing.T) {
	idle := claudeState{status: claudeStatusIdle}
	busy := claudeState{status: claudeStatusBusy}
	waiting := claudeState{status: claudeStatusWaiting, reason: "dialog open"}
	failed := claudeUnreadable("claude: timed out")
	for _, tt := range []struct {
		name        string
		reads, want []claudeState
	}{
		{"never readable", []claudeState{failed, failed}, []claudeState{failed, failed}},
		{"waiting, then failures", []claudeState{waiting, failed, failed}, []claudeState{waiting, waiting, waiting}},
		{"busy, then a failure", []claudeState{busy, failed}, []claudeState{busy, busy}},
		{"a failure before waiting", []claudeState{failed, waiting, failed}, []claudeState{failed, waiting, waiting}},
		{"the latest one is held", []claudeState{waiting, busy, failed}, []claudeState{waiting, busy, busy}},
		{"a readable state ends the hold", []claudeState{waiting, failed, idle, failed}, []claudeState{waiting, waiting, idle, failed}},
		{"idle is not held", []claudeState{idle, failed}, []claudeState{idle, failed}},
		{"the zero state is a failed read", []claudeState{waiting, {}}, []claudeState{waiting, waiting}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var hold claudeStateHold
			for i, read := range tt.reads {
				if got := hold.next(read); got != tt.want[i] {
					t.Fatalf("next #%d of %+v = %+v, want %+v", i+1, read, got, tt.want[i])
				}
			}
		})
	}
}

// TestClaudeStateHold_Text: what an error says of the state next returned,
// with the reason of the latest failed read when the state is kept over it,
// each reason on one line and cut.
func TestClaudeStateHold_Text(t *testing.T) {
	waiting := claudeState{status: claudeStatusWaiting, reason: "dialog open"}
	failed := claudeUnreadable("claude: exit status 1:\n  boom")
	long := claudeUnreadable(strings.Repeat("あ", claudeReasonMaxRunes+1))
	for _, tt := range []struct {
		reads []claudeState
		want  string
	}{
		{[]claudeState{{status: claudeStatusIdle}}, "idle"},
		{[]claudeState{waiting}, "waiting (dialog open)"},
		{[]claudeState{{status: claudeStatusWaiting}}, "waiting"},
		{[]claudeState{failed}, "unreadable (claude: exit status 1: boom)"},
		{[]claudeState{waiting, failed}, "waiting (dialog open), kept from an earlier read since the latest one failed (claude: exit status 1: boom)"},
		{[]claudeState{waiting, failed, {status: claudeStatusBusy}}, "busy"},
		{[]claudeState{long}, "unreadable (" + strings.Repeat("あ", claudeReasonMaxRunes-1) + "…)"},
	} {
		var hold claudeStateHold
		var s claudeState
		for _, read := range tt.reads {
			s = hold.next(read)
		}
		if got := hold.text(s); got != tt.want {
			t.Errorf("text after %+v = %q, want %q", tt.reads, got, tt.want)
		}
	}
}
