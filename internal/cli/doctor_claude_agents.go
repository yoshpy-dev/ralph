package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/yoshpy-dev/ralph/internal/config"
	"github.com/yoshpy-dev/ralph/internal/org"
	"github.com/yoshpy-dev/ralph/internal/org/driver"
)

// The wiring of org.Org.ClaudeAgents, the rows of `claude agents --json`,
// for the verbs that read the state Claude Code itself reports for a claude
// seat, and `ralph doctor`'s check of it (plan 2026-12-31-seat-claude-state,
// S4, AC7 and AC8; issue #386).

// orgClaudeAgentsRunner runs `claude agents --json`. nil means that the state
// is not read: wireOrgClaudeAgents then sets nothing, so send, resume, and
// status --live do and print what they did before the state existed, and
// `ralph doctor` has no line for it. It is never nil in production. The init
// of doctor_claude_agents_test.go sets it to nil, so no test runs the
// machine's claude, and a test of the state sets a fake
// (setOrgClaudeAgentsRunner).
var orgClaudeAgentsRunner driver.Runner = driver.ExecRunner{}

// wireOrgClaudeAgents sets rt.ClaudeAgents. Only send, resume, and status
// --live call it, right before they use rt: no other verb reads a seat's own
// state.
func wireOrgClaudeAgents(rt *org.Org) {
	if orgClaudeAgentsRunner == nil {
		return
	}
	rt.ClaudeAgents = (&orgClaudeAgents{runner: orgClaudeAgentsRunner}).list
}

// orgClaudeAgents lists the Claude Code sessions of the account the seats
// run under, for one command. A pane takes the herdr server's environment,
// so that is the CLAUDE_CONFIG_DIR of the server that runs. Its calls come
// one after another (Send, Resume, and LiveSeatStates start no goroutine for
// them), so it has no lock.
type orgClaudeAgents struct {
	runner driver.Runner
	// server is what the first list read of the server's CLAUDE_CONFIG_DIR,
	// nil until then. The read takes about 0.5 s (herdr, lsof, and ps), so
	// the later lists of the command use it again.
	server *orgHerdrServerClaudeConfigDir
}

// list is org.Org.ClaudeAgents: driver.ListClaudeAgents with configDir.
func (a *orgClaudeAgents) list(ctx context.Context) ([]driver.ClaudeAgent, error) {
	dir, err := a.configDir(ctx)
	if err != nil {
		return nil, err
	}
	return driver.ListClaudeAgents(ctx, a.runner, dir)
}

// configDir is the CLAUDE_CONFIG_DIR claude runs with: the server's, none
// when the server has none, and ralph's own when the server's cannot be read
// (orgHerdrServerClaudeConfigDirReader, whose nil reads nothing). A read that
// failed because ctx ended is an error and is not kept, so the next list
// reads it again.
//
// A value that is not a directory that exists is an error, since claude would
// make the directory and list no session. The server's must be an absolute
// path too: a relative one is relative to the directory of each seat.
func (a *orgClaudeAgents) configDir(ctx context.Context) (driver.ClaudeConfigDir, error) {
	if a.server == nil {
		got := orgHerdrServerEnvCannotRead("nothing reads it")
		if read := orgHerdrServerClaudeConfigDirReader; read != nil {
			got = read(ctx)
		}
		if got.state == orgHerdrServerEnvUnreadable && ctx.Err() != nil {
			return driver.ClaudeConfigDir{}, fmt.Errorf("the herdr server's %s was not read in time: %w (%s)", orgClaudeConfigDirName, ctx.Err(), got.reason)
		}
		a.server = &got
	}
	switch a.server.state {
	case orgHerdrServerEnvSet:
		if dir := a.server.value; !filepath.IsAbs(dir) || !isExistingDir(dir) {
			return driver.ClaudeConfigDir{}, fmt.Errorf("the herdr server's %s is not the absolute path of an existing directory: %q", orgClaudeConfigDirName, dir)
		}
		return driver.ClaudeConfigDir{Mode: driver.ClaudeConfigDirSet, Value: a.server.value}, nil
	case orgHerdrServerEnvUnset:
		return driver.ClaudeConfigDir{Mode: driver.ClaudeConfigDirUnset}, nil
	}
	if dir := os.Getenv(orgClaudeConfigDirName); dir != "" && !isExistingDir(dir) {
		return driver.ClaudeConfigDir{}, fmt.Errorf("ralph's own %s is not an existing directory: %q", orgClaudeConfigDirName, dir)
	}
	return driver.ClaudeConfigDir{Mode: driver.ClaudeConfigDirInherit}, nil
}

func isExistingDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// listedWith says which CLAUDE_CONFIG_DIR a list that succeeded used.
func (a *orgClaudeAgents) listedWith() string {
	switch a.server.state {
	case orgHerdrServerEnvSet:
		return fmt.Sprintf("with the herdr server's %s, %q", orgClaudeConfigDirName, a.server.value)
	case orgHerdrServerEnvUnset:
		return "with no " + orgClaudeConfigDirName + ", as the herdr server has none"
	}
	return "with ralph's own environment, since the herdr server's " + orgClaudeConfigDirName + " could not be read: " + a.server.reason
}

// claudeAgentsCheckName is the name of `ralph doctor`'s line for the state
// Claude Code reports for a seat (Check 8c).
const claudeAgentsCheckName = "Claude seat state (claude agents --json)"

// doctorClaudeAgentsTimeout bounds checkClaudeAgents, the read of the herdr
// server's environment included: what a send, a resume, and a status --live
// give their first read of the state at most (claudeAgentsCallTimeout in
// internal/org), so a claude too slow for them is not reported as usable. A
// var so a test can shorten it.
var doctorClaudeAgentsTimeout = 3 * time.Second

// checkClaudeAgents is Check 8c: it lists the Claude Code sessions once, the
// way send, resume, and status --live do. A list is pass, also an empty one,
// and says how many sessions it has and which CLAUDE_CONFIG_DIR it was read
// with. A failure is warn, never fail, with --strict too: those verbs then
// judge a claude seat as they did before they read its state. There is no
// line when claude is not in [org].driver_pool, since no claude seat can be
// spawned then, and none with no orgClaudeAgentsRunner.
func checkClaudeAgents(orgCfg config.OrgConfig) []checkResult {
	if orgClaudeAgentsRunner == nil || !slices.Contains(orgCfg.DriverPool, "claude") {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), doctorClaudeAgentsTimeout)
	defer cancel()
	sessions := orgClaudeAgents{runner: orgClaudeAgentsRunner}
	agents, err := sessions.list(ctx)
	r := checkResult{Name: claudeAgentsCheckName, Status: "pass"}
	if err != nil {
		r.Status = "warn"
		r.Detail = "not usable, so ralph org send, resume, and status --live go by herdr's state and the seat's screen alone: " + err.Error()
	} else {
		r.Detail = fmt.Sprintf("usable by ralph org send, resume, and status --live: %d session(s) listed %s", len(agents), sessions.listedWith())
	}
	// A failed command's error may hold several lines of stderr.
	r.Detail = org.PrintableInboxText(strings.Join(strings.Fields(r.Detail), " "), false)
	return []checkResult{r}
}
