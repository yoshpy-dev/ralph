package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yoshpy-dev/ralph/internal/config"
	"github.com/yoshpy-dev/ralph/internal/org"
	"github.com/yoshpy-dev/ralph/internal/org/driver"
)

// Tests for the wiring of `claude agents --json` (doctor_claude_agents.go):
// the CLAUDE_CONFIG_DIR it runs with, what ralph org send, resume, and status
// --live do and print with it, and `ralph doctor`'s line (plan
// 2026-12-31-seat-claude-state, S4, AC3, AC7, and AC8). How the state judges
// a seat is tested in internal/org.

// productionOrgClaudeAgentsRunner is orgClaudeAgentsRunner as the package
// declares it.
var productionOrgClaudeAgentsRunner driver.Runner

// init takes the runner out for every test of the package, before TestMain
// runs: a test that sets none runs no claude, and send, resume, status
// --live, and doctor print what they printed before the state existed.
func init() {
	productionOrgClaudeAgentsRunner = orgClaudeAgentsRunner
	orgClaudeAgentsRunner = nil
}

// fakeClaudeAgents is an orgClaudeAgentsRunner that answers out and err, or,
// with hangs, only once its ctx ended. calls is every command it ran, the
// variables added to its environment in front.
type fakeClaudeAgents struct {
	out   string
	err   error
	hangs bool
	calls []string
}

func (f *fakeClaudeAgents) Run(ctx context.Context, name string, args ...string) (string, error) {
	return f.RunEnv(ctx, nil, name, args...)
}

func (f *fakeClaudeAgents) RunEnv(ctx context.Context, env []string, name string, args ...string) (string, error) {
	f.calls = append(f.calls, strings.Join(slices.Concat(env, []string{name}, args), " "))
	if f.hangs {
		<-ctx.Done()
		return "", ctx.Err()
	}
	return f.out, f.err
}

// setOrgClaudeAgentsRunner makes f the runner for the rest of the test.
func setOrgClaudeAgentsRunner(t *testing.T, f *fakeClaudeAgents) {
	t.Helper()
	orgClaudeAgentsRunner = f
	t.Cleanup(func() { orgClaudeAgentsRunner = nil })
}

// claudeAgentsOutput is the output of `claude agents --json` with a session
// per pid of rows, each with the rest of its row's keys.
func claudeAgentsOutput(rows map[int]string) string {
	var out []string
	for pid, rest := range rows {
		out = append(out, fmt.Sprintf(`{"pid":%d,"cwd":"/work","kind":"interactive","startedAt":1798700000000,"sessionId":"session-%d","name":"n",%s}`, pid, pid, rest))
	}
	return "[" + strings.Join(out, ",") + "]"
}

const (
	claudeAgentsPlain = "claude agents --json"
	claudeAgentsUnset = "env -u CLAUDE_CONFIG_DIR claude agents --json"
)

func TestOrgClaudeAgents_ProductionRunsClaude(t *testing.T) {
	if want := (driver.ExecRunner{}); productionOrgClaudeAgentsRunner != want {
		t.Errorf("orgClaudeAgentsRunner = %#v; want %#v", productionOrgClaudeAgentsRunner, want)
	}
}

// AC7: claude runs with the CLAUDE_CONFIG_DIR of the herdr server, with none
// when the server has none, and with ralph's own when the server's cannot be
// read. A value that is not a directory that exists runs no claude, which
// would make the directory, and neither does a relative path of the server.
func TestOrgClaudeAgents_ConfigDir(t *testing.T) {
	existing := t.TempDir()
	missing := filepath.Join(t.TempDir(), "missing")
	file := filepath.Join(t.TempDir(), "file")
	writeTestFile(t, file, "")
	work := t.TempDir()
	if err := os.Mkdir(filepath.Join(work, "relative"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Chdir(work)

	set := func(value string) *orgHerdrServerClaudeConfigDir {
		return &orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvSet, value: value}
	}
	unreadable := orgHerdrServerEnvCannotRead("no herdr server is running")
	const notUsable = "the herdr server's CLAUDE_CONFIG_DIR is not the absolute path of an existing directory: "
	for _, tc := range []struct {
		name    string
		server  *orgHerdrServerClaudeConfigDir // nil: no reader
		own     string                         // ralph's own CLAUDE_CONFIG_DIR, "" for none
		want    string                         // the command
		wantErr string
	}{
		{"the server's directory", set(existing), missing, "CLAUDE_CONFIG_DIR=" + existing + " " + claudeAgentsPlain, ""},
		{"the server has none", &orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvUnset}, existing, claudeAgentsUnset, ""},
		{"the server's cannot be read", &unreadable, existing, claudeAgentsPlain, ""},
		{"the server's cannot be read, and ralph has none", &unreadable, "", claudeAgentsPlain, ""},
		{"no reader", nil, "", claudeAgentsPlain, ""},
		{"the server's directory is missing", set(missing), existing, "", notUsable + strconv.Quote(missing)},
		{"the server's is a file", set(file), existing, "", notUsable + strconv.Quote(file)},
		{"the server's is relative", set("relative"), existing, "", notUsable + `"relative"`},
		{"the server's is empty", set(""), existing, "", notUsable + `""`},
		{"ralph's own is missing", &unreadable, missing, "", "ralph's own CLAUDE_CONFIG_DIR is not an existing directory: " + strconv.Quote(missing)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setCallerClaudeConfigDir(t, tc.own)
			if tc.server != nil {
				setOrgReseatClaudeConfigDirReader(t, *tc.server)
			}
			claude := &fakeClaudeAgents{out: claudeAgentsOutput(map[int]string{7: `"status":"idle"`})}
			agents, err := (&orgClaudeAgents{runner: claude}).list(context.Background())

			if tc.wantErr != "" {
				if err == nil || err.Error() != tc.wantErr || len(claude.calls) != 0 {
					t.Errorf("err = %v, calls = %q; want %q and no call", err, claude.calls, tc.wantErr)
				}
			} else if err != nil || len(agents) != 1 || agents[0].PID != 7 || !slices.Equal(claude.calls, []string{tc.want}) {
				t.Errorf("agents = %+v, err = %v, calls = %q; want the row of pid 7 from %q", agents, err, claude.calls, tc.want)
			}
			if _, err := os.Stat(missing); !errors.Is(err, os.ErrNotExist) {
				t.Errorf("stat %s = %v; want it still missing", missing, err)
			}
		})
	}
}

// The environment of the server is read once per command, whatever came of
// it, and claude runs each time.
func TestOrgClaudeAgents_ReadsTheServerOnce(t *testing.T) {
	setCallerClaudeConfigDir(t, "")
	for _, tc := range []struct {
		name   string
		server orgHerdrServerClaudeConfigDir
		want   string
	}{
		{"none", orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvUnset}, claudeAgentsUnset},
		{"cannot be read", orgHerdrServerEnvCannotRead("no herdr server is running"), claudeAgentsPlain},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reads := setOrgReseatClaudeConfigDirReader(t, tc.server)
			claude := &fakeClaudeAgents{out: "[]"}
			sessions := &orgClaudeAgents{runner: claude}
			for range 3 {
				if _, err := sessions.list(context.Background()); err != nil {
					t.Fatal(err)
				}
			}
			if want := []string{tc.want, tc.want, tc.want}; *reads != 1 || !slices.Equal(claude.calls, want) {
				t.Errorf("reads = %d, calls = %q; want 1 read and %q", *reads, claude.calls, want)
			}
		})
	}
}

// A read the deadline ended says nothing about the server, so it runs no
// claude, and the next list reads again. A value that was read counts, even
// when the time ran out right after it.
func TestOrgClaudeAgents_DoesNotKeepAReadThatRanOutOfTime(t *testing.T) {
	setCallerClaudeConfigDir(t, "")
	ended, cancel := context.WithCancel(context.Background())
	cancel()

	reads := setOrgReseatClaudeConfigDirReader(t,
		orgHerdrServerEnvCannotRead("could not read the herdr server's status: timed out"),
		orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvUnset})
	claude := &fakeClaudeAgents{out: "[]"}
	sessions := &orgClaudeAgents{runner: claude}

	_, err := sessions.list(ended)
	const want = "the herdr server's CLAUDE_CONFIG_DIR was not read in time: context canceled (could not read the herdr server's status: timed out)"
	if !errors.Is(err, context.Canceled) || err.Error() != want || len(claude.calls) != 0 {
		t.Fatalf("err = %v, calls = %q; want %q and no call", err, claude.calls, want)
	}
	for range 2 {
		if _, err := sessions.list(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if want := []string{claudeAgentsUnset, claudeAgentsUnset}; *reads != 2 || !slices.Equal(claude.calls, want) {
		t.Errorf("reads = %d, calls = %q; want 2 reads and %q", *reads, claude.calls, want)
	}

	reads = setOrgReseatClaudeConfigDirReader(t, orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvUnset})
	sessions = &orgClaudeAgents{runner: claude}
	for range 2 {
		if _, err := sessions.list(ended); err != nil {
			t.Fatal(err)
		}
	}
	if *reads != 1 {
		t.Errorf("reads = %d of a value read as the time ran out; want 1", *reads)
	}
}

// Only send, resume, and status --live read the state.
func TestWireOrgClaudeAgents_Callers(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		if n := strings.Count(string(src), "\twireOrgClaudeAgents("); n > 0 {
			got[file] = n
		}
	}
	if got["org.go"] != 2 || got["org_resume.go"] != 1 || len(got) != 2 {
		t.Errorf("calls of wireOrgClaudeAgents = %v; want 2 in org.go (send, status) and 1 in org_resume.go", got)
	}
}

// claudeSeatsHerdrScript is the herdr stubClaudeSeats puts in front of the
// one of stubResumeHerdr (@STUB@). For an agent with a session-<name> file it
// answers `agent get <name>` with that session and the status in
// status-<name>, as herdr 0.7.5 does. It starts no process for it, since a
// read of a seat's state has 3 s for all its calls.
const claudeSeatsHerdrScript = `#!/bin/sh
s="$ORG_RESUME_STUB"
if [ "$1 $2" = "agent get" ] && [ -f "$s/session-$3" ]; then
  printf '%s\n' "$*" >> "$ORG_HERDR_LOG"
  read -r session < "$s/session-$3"
  read -r status < "$s/status-$3"
  printf '{"id":"cli:agent:get","result":{"agent":{"agent_session":{"kind":"id","value":"%s"},"agent_status":"%s","name":"%s"},"type":"agent_info"}}\n' "$session" "$status" "$3"
  exit 0
fi
exec @STUB@ "$@"
`

// stubClaudeSeats is stubResumeHerdr with, for each herdr agent of pids, the
// session of the pid's row in claudeAgentsOutput, and claude as the runner of
// `claude agents --json`, run with no CLAUDE_CONFIG_DIR. reads counts the
// reads of the herdr server's.
func stubClaudeSeats(t *testing.T, claude *fakeClaudeAgents, pids map[string]int) (herdrLog string, s resumeStub, reads *int) {
	t.Helper()
	herdrLog, s = stubResumeHerdr(t)
	stub, err := exec.LookPath("herdr")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	writeStubScript(t, filepath.Join(dir, "herdr"), strings.ReplaceAll(claudeSeatsHerdrScript, "@STUB@", shellQuoteForTest(stub)))
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	for agent, pid := range pids {
		writeTestFile(t, filepath.Join(s.dir, "session-"+agent), fmt.Sprintf("session-%d\n", pid))
	}
	// macOS takes about 0.4 s for the first run of a new script. This runs all
	// three, so that none has it in the 3 s a read of the state gets.
	first := exec.Command("herdr", "agent", "wait", "first-run")
	first.Env = append(os.Environ(), "ORG_HERDR_LOG="+os.DevNull)
	if out, err := first.CombinedOutput(); err != nil {
		t.Fatalf("run the stub herdr once: %v\n%s", err, out)
	}
	setOrgClaudeAgentsRunner(t, claude)
	return herdrLog, s, setOrgReseatClaudeConfigDirReader(t, orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvUnset})
}

// Send through the CLI, with herdr reporting the seat idle: an idle claude
// gets the message and the sent event has its state, and one that waits for a
// person gets nothing. A dry run asks nobody.
func TestOrgSend_ReadsClaudesOwnState(t *testing.T) {
	const msg = "TYPE: QUESTION\n\nwhich plan?"
	send := func(t *testing.T, claude *fakeClaudeAgents, extra ...string) (typed []string, last org.ManifestEvent, reads int, err error) {
		t.Helper()
		herdrLog, s, serverReads := stubClaudeSeats(t, claude, map[string]int{"org-a_seat-1": 101})
		stateDir := t.TempDir()
		s.agent(t, seedResumeSeat(t, stateDir, "org-a", "seat-1", "worker", "claude", "pane-s"), "idle")
		s.screen(t, "pane-s", "", "")
		_, _, err = runOrgCmdStreams(t, append([]string{"send", "--org-id", "org-a", "--to", "seat-1", "--text", msg,
			"--enter-delay-ms", "1", "--state-dir", stateDir}, extra...)...)
		return resumeSendCalls(t, herdrLog), lastSeatEvent(t, stateDir, "org-a", "seat-1"), *serverReads, err
	}

	t.Run("idle", func(t *testing.T) {
		claude := &fakeClaudeAgents{out: claudeAgentsOutput(map[int]string{101: `"status":"idle"`, 102: `"status":"busy"`})}
		typed, last, reads, err := send(t, claude)
		if want := []string{"pane send-text pane-s", "pane send-keys pane-s Enter"}; err != nil || !slices.Equal(typed, want) {
			t.Errorf("err = %v, sends = %q; want %q", err, typed, want)
		}
		if want := "claude_state=idle " + msg; last.Event != org.EventSent || last.Details != want {
			t.Errorf("last event = %+v; want sent with the details %q", last, want)
		}
		if want := []string{claudeAgentsUnset, claudeAgentsUnset}; !slices.Equal(claude.calls, want) || reads != 1 {
			t.Errorf("claude calls = %q, reads of the server = %d; want %q (before the lock and under it) and 1", claude.calls, reads, want)
		}
	})
	t.Run("waiting", func(t *testing.T) {
		claude := &fakeClaudeAgents{out: claudeAgentsOutput(map[int]string{101: `"status":"waiting","waitingFor":"permission prompt"`, 102: `"status":"idle"`})}
		typed, last, _, err := send(t, claude, "--timeout-ms", "8000")
		// The last read before the deadline may run out of time, and the error
		// then says after the state that it is kept from an earlier read.
		if err == nil || !strings.Contains(err.Error(), "claude agents --json: waiting (permission prompt)") || !strings.Contains(err.Error(), "; herdr state: idle or done; ") {
			t.Errorf("err = %v; want one that names Claude Code's state and herdr's", err)
		}
		if len(typed) != 0 || last.Event != org.EventSpawned {
			t.Errorf("sends = %q, last event = %+v; want nothing typed and nothing recorded", typed, last)
		}
	})
	t.Run("dry run", func(t *testing.T) {
		claude := &fakeClaudeAgents{out: "[]"}
		if typed, _, reads, err := send(t, claude, "--dry-run"); err != nil || len(typed) != 0 || len(claude.calls) != 0 || reads != 0 {
			t.Errorf("err = %v, sends = %q, claude calls = %q, reads of the server = %d; want none", err, typed, claude.calls, reads)
		}
	})
}

// Resume through the CLI, with two seats stopped on the same API error: it
// continues the idle one and skips the one that waits for a person. The
// herdr server's environment is read once for both.
func TestOrgResume_ReadsClaudesOwnState(t *testing.T) {
	claude := &fakeClaudeAgents{out: claudeAgentsOutput(map[int]string{101: `"status":"idle"`, 102: `"status":"waiting","waitingFor":"permission prompt"`})}
	herdrLog, s, reads := stubClaudeSeats(t, claude, map[string]int{"org-a_implementer": 101, "org-a_reviewer": 102})
	stateDir := t.TempDir()
	seedStoppedClaudeSeat(t, s, stateDir, "org-a", "implementer", "implementer", "pane-impl")
	seedStoppedClaudeSeat(t, s, stateDir, "org-a", "reviewer", "reviewer", "pane-rev")

	stdout, stderr, err := runOrgCmdStreams(t, "resume", "--state-dir", stateDir)
	want := "resumed  org-a/implementer  claude  " + resumeTestENOTFOUNDLine + "\n" +
		"skipped  org-a/reviewer     claude  claude agents --json: waiting (permission prompt)\n" +
		"resume: 1 resumed, 0 entered, 0 waiting, 1 skipped, 0 failed\n"
	if err != nil || stdout != want || stderr != "" {
		t.Errorf("err = %v, stderr = %q, stdout =\n%s\nwant\n%s", err, stderr, stdout, want)
	}
	if got, want := resumeSendCalls(t, herdrLog), []string{"pane send-text pane-impl", "pane send-keys pane-impl Enter"}; !slices.Equal(got, want) {
		t.Errorf("sends = %q; want %q", got, want)
	}
	if want := []string{claudeAgentsUnset, claudeAgentsUnset, claudeAgentsUnset}; !slices.Equal(claude.calls, want) || *reads != 1 {
		t.Errorf("claude calls = %q, reads of the server = %d; want %q and 1", claude.calls, *reads, want)
	}
}

const (
	claudeStatusTableHeader = "SEAT_ID\tROLE\tDRIVER\tMODEL\tSTATE\tPANE_ID\tHERDR\tSCREEN\tCLAUDE\tJUDGED_BY\n"
	// The rows of seedLiveStatusOrg up to the SCREEN column.
	claudeStatusImplementer = "implementer\timplementer\tclaude\topus\tspawned (active)\tpane-i\tworking\t" +
		`idle (the turn ended: "✻ Cooked for 3s · done 6:09 PM")`
	claudeStatusLeader = "leader\tleader\tclaude\topus\tspawned (active)\tpane-l\tworking\t" +
		`busy (a busy line is on the screen: "✶ Deliberating… (6s · ↓ 100 tokens)")`
	claudeStatusOld      = "old\timplementer\tclaude\topus\tstopped\tpane-o\t-\t-"
	claudeStatusReviewer = "reviewer\treviewer\tcodex\tgpt-6-astra\tspawned (active)\tpane-r\tdone\t" +
		`idle (the turn ended: "Worked for 4s • 18:17")`

	claudeStatusIdleMismatch = "claude agents --json says idle but herdr says working; " +
		"ralph org send types into the seat after its screen check, if its screen does not change"
	claudeStatusWaitingMismatch = "claude agents --json says waiting (dialog open) but herdr says working and the screen shows a running turn; " +
		"ralph org send types nothing into the seat while it waits for a person"
)

// claudeStatusSeats is seedLiveStatusOrg with an idle implementer and a
// leader that waits for a person.
func claudeStatusSeats(t *testing.T, stateDir string) (claude *fakeClaudeAgents, reads *int) {
	t.Helper()
	claude = &fakeClaudeAgents{out: claudeAgentsOutput(map[int]string{101: `"status":"idle"`, 102: `"status":"waiting","waitingFor":"dialog open"`})}
	_, s, reads := stubClaudeSeats(t, claude, map[string]int{"org-a_implementer": 101, "org-a_leader": 102})
	seedLiveStatusOrg(t, s, stateDir)
	return claude, reads
}

// AC3: the table gains a CLAUDE and a JUDGED_BY column, and a seat whose own
// state does not agree with herdr's or the screen gets a line that says what
// send does, with herdr's explain command where herdr's state is the odd one.
func TestOrgStatusLive_TableShowsClaudesOwnState(t *testing.T) {
	stateDir := t.TempDir()
	claude, reads := claudeStatusSeats(t, stateDir)
	stdout, stderr, err := runOrgCmdStreams(t, "status", "--org-id", "org-a", "--state-dir", stateDir, "--live")
	want := claudeStatusTableHeader +
		claudeStatusImplementer + "\tidle\tclaude agents\n" +
		claudeStatusLeader + "\twaiting (dialog open)\tclaude agents\n" +
		claudeStatusOld + "\t-\t-\n" +
		claudeStatusReviewer + "\t-\tscreen\n" +
		"mismatch: seat implementer: " + claudeStatusIdleMismatch + "; see the rule behind herdr's state with `herdr agent explain org-a_implementer`\n" +
		"mismatch: seat leader: " + claudeStatusWaitingMismatch + "\n"
	if err != nil || stdout != want || stderr != "" {
		t.Errorf("err = %v, stderr = %q, stdout =\n%s\nwant\n%s", err, stderr, stdout, want)
	}
	if want := []string{claudeAgentsUnset, claudeAgentsUnset}; !slices.Equal(claude.calls, want) || *reads != 1 {
		t.Errorf("claude calls = %q, reads of the server = %d; want %q (one per claude seat) and 1", claude.calls, *reads, want)
	}
}

// A state that cannot be read gives the reason, with no control character on
// the terminal, and the mismatch line of herdr and the screen.
func TestOrgStatusLive_TableShowsAnUnreadableState(t *testing.T) {
	stateDir := t.TempDir()
	claude, _ := claudeStatusSeats(t, stateDir)
	claude.out, claude.err = "", errors.New("claude: exit status 1:\n\x1b[31mno such command")
	stdout, _, err := runOrgCmdStreams(t, "status", "--org-id", "org-a", "--state-dir", stateDir, "--live")
	const unreadable = "\tunreadable (claude agents --json: claude: exit status 1: \\x1b[31mno such command)\tscreen\n"
	want := claudeStatusTableHeader + claudeStatusImplementer + unreadable + claudeStatusLeader + unreadable +
		claudeStatusOld + "\t-\t-\n" + claudeStatusReviewer + "\t-\tscreen\n" + liveStatusMismatchLine
	if err != nil || stdout != want {
		t.Errorf("err = %v, stdout =\n%s\nwant\n%s", err, stdout, want)
	}
}

// The columns are there with no seat to look at too, and then neither claude
// nor the herdr server is asked. Without --live there is neither.
func TestOrgStatus_ClaudeColumnsAreForLiveOnly(t *testing.T) {
	stateDir := t.TempDir()
	claude, reads := claudeStatusSeats(t, stateDir)
	appendSeedEvent(t, stateDir, org.ManifestEvent{OrgID: "org-b", SeatID: "gone", Event: org.EventStopped, Role: "worker", Driver: "claude", Model: "opus", PaneID: "pane-g"})
	const header, row = "SEAT_ID\tROLE\tDRIVER\tMODEL\tSTATE\tPANE_ID", "gone\tworker\tclaude\topus\tstopped\tpane-g"
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--live"}, claudeStatusTableHeader + row + "\t-\t-\t-\t-\n"},
		{nil, header + "\n" + row + "\n"},
	} {
		stdout, _, err := runOrgCmdStreams(t, append([]string{"status", "--org-id", "org-b", "--state-dir", stateDir}, tc.args...)...)
		if err != nil || stdout != tc.want {
			t.Errorf("%v: err = %v, stdout =\n%s\nwant\n%s", tc.args, err, stdout, tc.want)
		}
	}
	if len(claude.calls) != 0 || *reads != 0 {
		t.Errorf("claude calls = %q, reads of the server = %d; want none", claude.calls, *reads)
	}
}

func TestOrgStatusLive_JSONHasClaudesOwnState(t *testing.T) {
	type live struct {
		Mismatch       bool    `json:"mismatch"`
		ClaudeState    *string `json:"claude_state"`
		ClaudeReason   *string `json:"claude_reason"`
		JudgedBy       *string `json:"judged_by"`
		ClaudeMismatch *string `json:"claude_mismatch"`
	}
	text := func(p *string) string {
		if p == nil {
			return "(none)"
		}
		return *p
	}
	stateDir := t.TempDir()
	claudeStatusSeats(t, stateDir)
	stdout, stderr, err := runOrgCmdStreams(t, "status", "--org-id", "org-a", "--state-dir", stateDir, "--live", "--json")
	if err != nil {
		t.Fatalf("status --live --json: %v (stderr %s)", err, stderr)
	}
	var payload struct {
		Seats []struct {
			SeatID string `json:"seat_id"`
			Live   *live  `json:"live"`
		} `json:"seats"`
	}
	if err := json.Unmarshal([]byte(stdout), &payload); err != nil {
		t.Fatalf("decode %s: %v", stdout, err)
	}
	got := map[string][]string{}
	for _, seat := range payload.Seats {
		if l := seat.Live; l != nil {
			got[seat.SeatID] = []string{strconv.FormatBool(l.Mismatch), text(l.ClaudeState), text(l.ClaudeReason), text(l.JudgedBy), text(l.ClaudeMismatch)}
		}
	}
	for seat, want := range map[string][]string{
		"implementer": {"true", "idle", "(none)", "claude agents", claudeStatusIdleMismatch},
		"leader":      {"false", "waiting", "dialog open", "claude agents", claudeStatusWaitingMismatch},
		"reviewer":    {"false", "(none)", "(none)", "screen", "(none)"},
		"old":         nil,
	} {
		if !slices.Equal(got[seat], want) {
			t.Errorf("seat %s: mismatch and the claude keys = %q; want %q", seat, got[seat], want)
		}
	}
}

// AC8: the line of `ralph doctor`.
func TestCheckClaudeAgents(t *testing.T) {
	existing := t.TempDir()
	setCallerClaudeConfigDir(t, "")
	const (
		usable    = "usable by ralph org send, resume, and status --live: "
		notUsable = "not usable, so ralph org send, resume, and status --live go by herdr's state and the seat's screen alone: "
	)
	two := claudeAgentsOutput(map[int]string{1: `"status":"idle"`, 2: `"status":"busy"`})
	for _, tc := range []struct {
		name   string
		claude *fakeClaudeAgents
		server orgHerdrServerClaudeConfigDir
		want   checkResult
	}{
		{"the server's directory", &fakeClaudeAgents{out: two}, orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvSet, value: existing},
			checkResult{Status: "pass", Detail: usable + "2 session(s) listed with the herdr server's CLAUDE_CONFIG_DIR, " + strconv.Quote(existing)}},
		{"the server has none", &fakeClaudeAgents{out: "[]"}, orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvUnset},
			checkResult{Status: "pass", Detail: usable + "0 session(s) listed with no CLAUDE_CONFIG_DIR, as the herdr server has none"}},
		{"the server's cannot be read", &fakeClaudeAgents{out: two}, orgHerdrServerEnvCannotRead("no herdr server is running"),
			checkResult{Status: "pass", Detail: usable + "2 session(s) listed with ralph's own environment, since the herdr server's CLAUDE_CONFIG_DIR could not be read: no herdr server is running"}},
		{"claude fails", &fakeClaudeAgents{err: errors.New("claude: exit status 1: error:\n  \x1b[31munknown command")}, orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvUnset},
			checkResult{Status: "warn", Detail: notUsable + `claude agents --json: claude: exit status 1: error: \x1b[31munknown command`}},
		{"the server's directory is missing", &fakeClaudeAgents{out: two}, orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvSet, value: "/no such/dir"},
			checkResult{Status: "warn", Detail: notUsable + `the herdr server's CLAUDE_CONFIG_DIR is not the absolute path of an existing directory: "/no such/dir"`}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			setOrgClaudeAgentsRunner(t, tc.claude)
			setOrgReseatClaudeConfigDirReader(t, tc.server)
			tc.want.Name = claudeAgentsCheckName
			if got := checkClaudeAgents(config.OrgConfig{DriverPool: []string{"codex", "claude"}}); !slices.Equal(got, []checkResult{tc.want}) {
				t.Errorf("checkClaudeAgents = %+v\nwant %+v", got, tc.want)
			}
		})
	}

	t.Run("no line without claude in driver_pool", func(t *testing.T) {
		claude := &fakeClaudeAgents{out: "[]"}
		setOrgClaudeAgentsRunner(t, claude)
		if got := checkClaudeAgents(config.OrgConfig{DriverPool: []string{"codex"}}); got != nil || len(claude.calls) != 0 {
			t.Errorf("checkClaudeAgents = %+v, calls = %q; want no line and no call", got, claude.calls)
		}
	})
	t.Run("no line without a runner", func(t *testing.T) {
		if got := checkClaudeAgents(config.OrgConfig{DriverPool: []string{"claude"}}); got != nil {
			t.Errorf("checkClaudeAgents = %+v; want no line", got)
		}
	})
}

// A claude that never answers, and a read of the server's environment that
// never ends, end with doctor's deadline.
func TestCheckClaudeAgents_Deadline(t *testing.T) {
	if doctorClaudeAgentsTimeout != 3*time.Second {
		t.Errorf("doctorClaudeAgentsTimeout = %v; want 3s, claudeAgentsCallTimeout of internal/org", doctorClaudeAgentsTimeout)
	}
	orig := doctorClaudeAgentsTimeout
	doctorClaudeAgentsTimeout = 20 * time.Millisecond
	t.Cleanup(func() { doctorClaudeAgentsTimeout = orig })
	setCallerClaudeConfigDir(t, "")

	claude := &fakeClaudeAgents{hangs: true}
	setOrgClaudeAgentsRunner(t, claude)
	check := func(want string) {
		t.Helper()
		start := time.Now()
		got := checkClaudeAgents(config.OrgConfig{DriverPool: []string{"claude"}})
		if len(got) != 1 || got[0].Status != "warn" || !strings.HasSuffix(got[0].Detail, want) {
			t.Errorf("checkClaudeAgents = %+v; want a warn that ends with %q", got, want)
		}
		if elapsed := time.Since(start); elapsed > orig {
			t.Errorf("checkClaudeAgents took %v with a deadline of %v", elapsed, doctorClaudeAgentsTimeout)
		}
	}
	setOrgReseatClaudeConfigDirReader(t, orgHerdrServerClaudeConfigDir{state: orgHerdrServerEnvUnset})
	check(": claude agents --json: context deadline exceeded")

	orgHerdrServerClaudeConfigDirReader = func(ctx context.Context) orgHerdrServerClaudeConfigDir {
		<-ctx.Done()
		return orgHerdrServerEnvCannotRead("lsof did not answer")
	}
	check(": the herdr server's CLAUDE_CONFIG_DIR was not read in time: context deadline exceeded (lsof did not answer)")
	if want := []string{claudeAgentsUnset}; !slices.Equal(claude.calls, want) {
		t.Errorf("claude calls = %q; want %q, none once the time was up", claude.calls, want)
	}
}

// The line is in doctor's report, and its warn leaves the exit code alone,
// with --strict too.
func TestRunDoctorFull_ClaudeAgentsLine(t *testing.T) {
	setCallerClaudeConfigDir(t, "")
	dir := initDoctorProjectWithStubs(t, "")
	claude := &fakeClaudeAgents{out: "[]"}
	setOrgClaudeAgentsRunner(t, claude)
	const name = "Claude seat state (claude agents --json)"
	for _, tc := range []struct {
		err  error
		want string
	}{
		{nil, "  ✓ " + name + ": pass — usable by "},
		{errors.New("claude: exit status 1"), "  ⚠ " + name + ": warn — not usable, so "},
	} {
		claude.err = tc.err
		for _, strict := range []bool{false, true} {
			var out string
			if err := captureStdoutText(t, &out, func() error { return runDoctorFull(dir, false, strict) }); err != nil {
				t.Errorf("strict=%v: runDoctorFull = %v; want nil\n%s", strict, err, out)
			}
			if strings.Count(out, name) != 1 || !strings.Contains(out, tc.want) {
				t.Errorf("strict=%v: doctor's output does not have one line with %q:\n%s", strict, tc.want, out)
			}
		}
	}
}

// AC8: the help of the three verbs says what claude's own state changes.
func TestOrgHelp_ClaudesOwnState(t *testing.T) {
	for verb, wants := range map[string][]string{
		"send": {
			"For a claude seat, send also reads the state Claude Code itself reports (`claude agents --json`",
			"A seat that waits for a person (a permission prompt, an open dialog) gets nothing typed, whatever herdr and the screen say.",
			"A busy seat gets the message only when herdr reports it idle or done and its screen waits for input and stays the same",
			"--no-screen-fallback does not turn this off: the screen of a busy seat herdr reports idle or done is read with it too.",
			"send can end up to about 3 seconds after --timeout-ms.",
			"When the state cannot be read, send goes by herdr and the screen as above.",
		},
		"resume": {
			"it also reads the state Claude Code itself reports (`claude agents --json`",
			"It skips a seat that waits for a person (a permission prompt, an open dialog), unless the screen asks for Enter alone, and a busy one unless its screen stays the same",
			"When the state cannot be read, it goes by herdr and the screen alone.",
		},
		"status": {
			"--live also reads the state Claude Code itself reports for each claude seat (`claude agents --json`",
			"Each row gains a CLAUDE column with it",
			"and a JUDGED_BY column",
			"--json has them in `live` as claude_state, claude_reason, judged_by, and claude_mismatch.",
		},
	} {
		out, err := runOrgCmd(t, verb, "--help")
		if err != nil {
			t.Fatal(err)
		}
		help := strings.Join(strings.Fields(out), " ")
		for _, want := range wants {
			if !strings.Contains(help, want) {
				t.Errorf("ralph org %s --help does not say %q:\n%s", verb, want, out)
			}
		}
	}
}
