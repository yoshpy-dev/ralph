package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// claudeAgentsOutput is what Claude Code 2.1.357 prints for `claude agents
// --json`, with the values that name a user's sessions replaced: two
// interactive sessions of one cwd, one of them waiting for a person.
const claudeAgentsOutput = `[
  {
    "pid": 101,
    "cwd": "/work/a",
    "kind": "interactive",
    "startedAt": 1798700000000,
    "sessionId": "session-a",
    "name": "a",
    "status": "busy"
  },
  {
    "pid": 102,
    "cwd": "/work/a",
    "kind": "interactive",
    "startedAt": 1798700000001,
    "sessionId": "session-b",
    "name": "b",
    "status": "waiting",
    "waitingFor": "permission prompt"
  }
]`

func TestListClaudeAgents_ReadsTheRows(t *testing.T) {
	tests := []struct {
		name string
		out  string
		want []ClaudeAgent
	}{
		{name: "two sessions of one cwd", out: claudeAgentsOutput, want: []ClaudeAgent{
			{PID: 101, SessionID: "session-a", Status: "busy"},
			{PID: 102, SessionID: "session-b", Status: "waiting", WaitingFor: "permission prompt"},
		}},
		{name: "no session", out: "[]\n", want: []ClaudeAgent{}},
		{name: "a row with no sessionId", out: `[{"pid":101,"status":"idle"}]`, want: []ClaudeAgent{{PID: 101, Status: "idle"}}},
		{name: "a row with no pid", out: `[{"sessionId":"session-a","status":"idle"}]`, want: []ClaudeAgent{{SessionID: "session-a", Status: "idle"}}},
		{name: "a status it does not know is kept", out: `[{"pid":101,"status":"dreaming"}]`, want: []ClaudeAgent{{PID: 101, Status: "dreaming"}}},
		{name: "waiting with no waitingFor", out: `[{"pid":101,"status":"waiting"}]`, want: []ClaudeAgent{{PID: 101, Status: "waiting"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ListClaudeAgents(context.Background(), &fakeRunner{outputs: []string{tt.out}}, ClaudeConfigDir{})
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("ListClaudeAgents = %#v, %v; want %#v and no error", got, err, tt.want)
			}
		})
	}
}

// TestListClaudeAgents_UnreadableOutput: an output that is not the array is an
// error that does not repeat it, since a list holds the paths and names of
// every session of the user.
func TestListClaudeAgents_UnreadableOutput(t *testing.T) {
	for name, out := range map[string]string{
		"empty":                     "",
		"plain text":                "SECRET no active sessions",
		"null":                      "null",
		"an object":                 `{"sessions":[{"name":"SECRET"}]}`,
		"cut short":                 `[{"pid":101,"name":"SECRET","status":"id`,
		"text after the array":      `[{"pid":101,"name":"SECRET"}] done`,
		"a pid that is a string":    `[{"pid":"SECRET"}]`,
		"a status that is a number": `[{"name":"SECRET","status":1}]`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ListClaudeAgents(context.Background(), &fakeRunner{outputs: []string{out}}, ClaudeConfigDir{})
			if err == nil || got != nil {
				t.Fatalf("ListClaudeAgents = %#v, %v; want no rows and an error", got, err)
			}
			if !strings.HasPrefix(err.Error(), "claude agents --json: ") || strings.Contains(err.Error(), "SECRET") {
				t.Fatalf("error %q; want it to name the command and not to quote the output", err)
			}
		})
	}
}

// TestListClaudeAgents_RunnerError: a failed run is an error that wraps the
// Runner's, even when it printed an array.
func TestListClaudeAgents_RunnerError(t *testing.T) {
	timedOut := fmt.Errorf("claude: timed out: %w", context.DeadlineExceeded)
	got, err := ListClaudeAgents(context.Background(), &fakeRunner{outputs: []string{"[]"}, errs: []error{timedOut}}, ClaudeConfigDir{})
	if got != nil || !errors.Is(err, context.DeadlineExceeded) || !strings.HasPrefix(err.Error(), "claude agents --json: ") {
		t.Fatalf("ListClaudeAgents = %#v, %v; want no rows and the wrapped timeout", got, err)
	}
}

// TestListClaudeAgents_CommandPerConfigDir: the command each mode runs, and
// that a Set it cannot do runs nothing.
func TestListClaudeAgents_CommandPerConfigDir(t *testing.T) {
	plain := []call{{name: "claude", args: []string{"agents", "--json"}}}
	unset := []call{{name: "env", args: []string{"-u", "CLAUDE_CONFIG_DIR", "claude", "agents", "--json"}}}
	for _, tt := range []struct {
		name string
		dir  ClaudeConfigDir
		want []call
	}{
		{"the zero value inherits", ClaudeConfigDir{}, plain},
		{"inherit does not read Value", ClaudeConfigDir{Mode: ClaudeConfigDirInherit, Value: "/cfg"}, plain},
		{"unset", ClaudeConfigDir{Mode: ClaudeConfigDirUnset}, unset},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f := &envFakeRunner{fakeRunner: fakeRunner{outputs: []string{"[]"}}}
			if _, err := ListClaudeAgents(context.Background(), f, tt.dir); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(f.calls, tt.want) || len(f.envCalls) != 0 {
				t.Fatalf("Run calls %v, RunEnv calls %v; want Run %v only", f.calls, f.envCalls, tt.want)
			}
		})
	}

	t.Run("set", func(t *testing.T) {
		// envFakeRunner answers RunEnv with "", which is no array, so only the
		// call is checked here; the real run is in
		// TestListClaudeAgents_RealCommand.
		f := &envFakeRunner{}
		_, _ = ListClaudeAgents(context.Background(), f, ClaudeConfigDir{Mode: ClaudeConfigDirSet, Value: "/cfg dir"})
		want := []envCall{{env: []string{"CLAUDE_CONFIG_DIR=/cfg dir"}, name: "claude", args: []string{"agents", "--json"}}}
		if !reflect.DeepEqual(f.envCalls, want) || len(f.calls) != 0 {
			t.Fatalf("RunEnv calls %v, Run calls %v; want RunEnv %v only", f.envCalls, f.calls, want)
		}
	})

	t.Run("runs nothing", func(t *testing.T) {
		withEnv, noEnv := &envFakeRunner{}, &fakeRunner{}
		for _, tt := range []struct {
			name    string
			r       Runner
			dir     ClaudeConfigDir
			wantErr string
		}{
			{"set to nothing", withEnv, ClaudeConfigDir{Mode: ClaudeConfigDirSet}, "is empty"},
			{"a runner with no RunEnv", noEnv, ClaudeConfigDir{Mode: ClaudeConfigDirSet, Value: "/cfg"}, "cannot set CLAUDE_CONFIG_DIR"},
			{"an unknown mode", withEnv, ClaudeConfigDir{Mode: 9}, "mode 9"},
		} {
			got, err := ListClaudeAgents(context.Background(), tt.r, tt.dir)
			if got != nil || err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("%s: ListClaudeAgents = %v, %v; want an error with %q", tt.name, got, err, tt.wantErr)
			}
		}
		if n := len(withEnv.calls) + len(withEnv.envCalls) + len(noEnv.calls); n != 0 {
			t.Errorf("%d commands ran; want none", n)
		}
	})
}

// writeFakeClaude puts a `claude` that runs script (sh) first on PATH, ahead
// of a real one, and returns its directory.
func writeFakeClaude(t *testing.T, script string) string {
	t.Helper()
	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh not available")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "claude"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return dir
}

// TestListClaudeAgents_RealCommand runs a fake claude through ExecRunner and
// checks the CLAUDE_CONFIG_DIR it saw, which it prints as its session ID, in
// each mode, with ralph's own environment holding another value.
func TestListClaudeAgents_RealCommand(t *testing.T) {
	writeFakeClaude(t, `[ "$*" = "agents --json" ] || exit 9
printf '[{"pid":1,"sessionId":"%s","status":"idle"}]\n' "${CLAUDE_CONFIG_DIR-(unset)}"`)
	t.Setenv("CLAUDE_CONFIG_DIR", "/ralph/own")
	for _, tt := range []struct {
		name string
		dir  ClaudeConfigDir
		want string
	}{
		{"inherit", ClaudeConfigDir{}, "/ralph/own"},
		{"set", ClaudeConfigDir{Mode: ClaudeConfigDirSet, Value: "/herdr server/cfg"}, "/herdr server/cfg"},
		{"unset", ClaudeConfigDir{Mode: ClaudeConfigDirUnset}, "(unset)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ListClaudeAgents(context.Background(), ExecRunner{}, tt.dir)
			if err != nil || len(got) != 1 || got[0].SessionID != tt.want {
				t.Fatalf("ListClaudeAgents = %+v, %v; want CLAUDE_CONFIG_DIR %q", got, err, tt.want)
			}
		})
	}
}

// TestListClaudeAgents_RealCommandFails: an exit status other than 0 and a
// claude that is not on PATH are errors in the modes that run claude itself
// and in the one that runs it through env.
func TestListClaudeAgents_RealCommandFails(t *testing.T) {
	modes := map[string]ClaudeConfigDir{
		"inherit": {},
		"set":     {Mode: ClaudeConfigDirSet, Value: "/cfg"},
		"unset":   {Mode: ClaudeConfigDirUnset},
	}
	env, err := exec.LookPath("env")
	if err != nil {
		t.Skip("env not available")
	}
	dir := writeFakeClaude(t, `echo '[]'; echo "error: unknown option '--json'" >&2; exit 1`)
	for name, configDir := range modes {
		t.Run("exit 1, "+name, func(t *testing.T) {
			got, err := ListClaudeAgents(context.Background(), ExecRunner{}, configDir)
			if got != nil || err == nil || !strings.Contains(err.Error(), "unknown option '--json'") {
				t.Fatalf("ListClaudeAgents = %v, %v; want an error with claude's stderr", got, err)
			}
		})
	}

	// A PATH that holds env and nothing else.
	if err := os.Remove(filepath.Join(dir, "claude")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(env, filepath.Join(dir, "env")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for name, configDir := range modes {
		t.Run("not installed, "+name, func(t *testing.T) {
			if got, err := ListClaudeAgents(context.Background(), ExecRunner{}, configDir); got != nil || err == nil {
				t.Fatalf("ListClaudeAgents = %v, %v; want an error", got, err)
			}
		})
	}
}

// TestListClaudeAgents_RealCommandNeverAnswers: a claude that does not end is
// killed at ctx's deadline in every mode, though a child of it still holds
// its stdout.
func TestListClaudeAgents_RealCommandNeverAnswers(t *testing.T) {
	writeFakeClaude(t, "sleep 3 & sleep 3")
	orig := execWaitDelay
	execWaitDelay = 100 * time.Millisecond
	defer func() { execWaitDelay = orig }()
	for name, dir := range map[string]ClaudeConfigDir{
		"inherit": {},
		"set":     {Mode: ClaudeConfigDirSet, Value: "/cfg"},
		"unset":   {Mode: ClaudeConfigDirUnset},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			start := time.Now()
			got, err := ListClaudeAgents(ctx, ExecRunner{}, dir)
			if got != nil || !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("ListClaudeAgents = %v, %v; want a timeout", got, err)
			}
			if elapsed := time.Since(start); elapsed > 2*time.Second {
				t.Fatalf("it took %v; want the deadline to end it", elapsed)
			}
		})
	}
}

// paneProcessInfoEnvelope is herdr 0.7.5's reply to `herdr pane process-info
// --pane w1:p2` for a pane that runs claude, with the paths and the command
// line cut: the group's processes, the newest first, and claude itself last.
const paneProcessInfoEnvelope = `{"id":"cli:pane:process_info","result":{"process_info":{"foreground_process_group_id":40586,"foreground_processes":[{"argv":["node","x"],"argv0":"node","cmdline":"node x","cwd":"/work/a","name":"node","pid":41710},{"argv":["claude"],"argv0":"claude","cmdline":"claude","cwd":"/work/a","name":"claude.exe","pid":40586}],"pane_id":"w1:p2","shell_pid":39899},"type":"pane_process_info"}}`

func TestHerdr_PaneProcessInfo(t *testing.T) {
	t.Run("the foreground process group", func(t *testing.T) {
		f := &fakeRunner{outputs: []string{paneProcessInfoEnvelope}}
		pid, err := (Herdr{R: f}).PaneProcessInfo(context.Background(), "w1:p2")
		if err != nil || pid != 40586 {
			t.Fatalf("PaneProcessInfo = %d, %v; want 40586", pid, err)
		}
		want := []call{{name: "herdr", args: []string{"pane", "process-info", "--pane", "w1:p2"}}}
		if !reflect.DeepEqual(f.calls, want) {
			t.Fatalf("herdr calls = %v; want %v", f.calls, want)
		}
	})

	info := func(fields string) string {
		out := `{"id":"cli:pane:process_info","result":{"process_info":` + fields + `,"type":"pane_process_info"}}`
		if !json.Valid([]byte(out)) {
			t.Fatalf("the test's envelope is not JSON: %s", out)
		}
		return out
	}
	timedOut := fmt.Errorf("herdr: timed out: %w", context.DeadlineExceeded)
	for _, tt := range []struct {
		name         string
		out          string
		runErr       error
		wantNotFound bool
		wantIs       error
	}{
		{name: "bare text with exit 0", out: "40586"},
		{name: "empty stdout with exit 0", out: ""},
		{name: "no process_info", out: `{"id":"cli:pane:process_info","result":{"type":"pane_process_info"}}`},
		{name: "null process_info", out: info("null")},
		{name: "no group", out: info(`{"pane_id":"w1:p2","shell_pid":39899}`)},
		{name: "null group", out: info(`{"foreground_process_group_id":null,"pane_id":"w1:p2"}`)},
		{name: "group 0", out: info(`{"foreground_process_group_id":0}`)},
		{name: "a negative group", out: info(`{"foreground_process_group_id":-1}`)},
		{name: "a group that is a string", out: info(`{"foreground_process_group_id":"40586"}`)},
		{name: "not-found envelope with exit 1", out: `{"error":{"code":"pane_not_found","message":"pane not found"},"id":"cli:pane:process_info"}`, runErr: errExit1, wantNotFound: true},
		{name: "a timeout", runErr: timedOut, wantIs: context.DeadlineExceeded},
	} {
		t.Run(tt.name, func(t *testing.T) {
			pid, err := (Herdr{R: &fakeRunner{outputs: []string{tt.out}, errs: []error{tt.runErr}}}).PaneProcessInfo(context.Background(), "w1:p2")
			if err == nil || pid != 0 {
				t.Fatalf("PaneProcessInfo = %d, %v; want 0 and an error", pid, err)
			}
			if !strings.Contains(err.Error(), "herdr pane process-info") || IsNotFound(err) != tt.wantNotFound {
				t.Fatalf("error %q, IsNotFound %v; want it to name the command, IsNotFound %v", err, IsNotFound(err), tt.wantNotFound)
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Fatalf("error %q does not wrap %v", err, tt.wantIs)
			}
		})
	}
}
