package driver

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// claudeConfigDirEnv is the variable that picks the directory Claude Code
// keeps its settings and sessions in.
const claudeConfigDirEnv = "CLAUDE_CONFIG_DIR"

// ClaudeAgent is what ListClaudeAgents reads from one row of `claude agents
// --json`: a running Claude Code session. A field the row does not have is
// its zero value, and the other keys Claude Code prints (cwd, kind, name,
// startedAt) are not kept: two seats of one org run in the same cwd, so none
// of them tells the sessions apart
// (docs/evidence/claude-agents-state-probe-2026-12-31.md).
type ClaudeAgent struct {
	// PID is the session's process, which is also the process group in the
	// foreground of the terminal it runs in.
	PID int `json:"pid"`
	// SessionID is the session's id. It changes when the session is cleared.
	SessionID string `json:"sessionId"`
	// Status is Claude Code's word for the session's state, as it is.
	// Claude Code 2.1.357 prints idle, busy, and waiting.
	Status string `json:"status"`
	// WaitingFor says what a waiting session waits for, such as `permission
	// prompt`, `input needed`, or `dialog open`.
	WaitingFor string `json:"waitingFor"`
}

// ClaudeConfigDirMode is how ListClaudeAgents gives claude its
// CLAUDE_CONFIG_DIR.
type ClaudeConfigDirMode int

const (
	// ClaudeConfigDirInherit leaves the variable as ralph's own environment
	// has it. It is the zero value.
	ClaudeConfigDirInherit ClaudeConfigDirMode = iota
	// ClaudeConfigDirSet sets it to ClaudeConfigDir.Value.
	ClaudeConfigDirSet
	// ClaudeConfigDirUnset removes it, so claude reads its default
	// directory whatever ralph's own environment holds.
	ClaudeConfigDirUnset
)

// ClaudeConfigDir is the CLAUDE_CONFIG_DIR ListClaudeAgents runs claude
// with. Claude Code lists only the sessions of its own configuration
// directory, so the caller picks the one the sessions it looks for use.
type ClaudeConfigDir struct {
	Mode ClaudeConfigDirMode
	// Value is the directory of ClaudeConfigDirSet, and is not read in the
	// other modes. The caller checks that it exists: Claude Code 2.1.357
	// makes a directory that does not, and lists no session with exit 0.
	Value string
}

// ListClaudeAgents runs `claude agents --json` through r and returns its
// rows, in its order. dir picks the CLAUDE_CONFIG_DIR it runs with:
//
//   - ClaudeConfigDirInherit runs the command as it is.
//   - ClaudeConfigDirSet runs it with the variable added, through r's
//     EnvRunner. An empty Value, and an r that is no EnvRunner, are errors
//     and run nothing, since claude would then list the sessions of another
//     directory.
//   - ClaudeConfigDirUnset runs it as `env -u CLAUDE_CONFIG_DIR claude agents
//     --json`, since an EnvRunner can only add a variable.
//
// An empty list is not an error. A command that fails (claude is not on
// PATH, exits non-zero, or does not end by ctx's deadline) is one, which
// wraps r's, and so is an output that is not a JSON array of such rows. The
// error does not quote the output, which holds the paths and the names of
// every session of the user.
func ListClaudeAgents(ctx context.Context, r Runner, dir ClaudeConfigDir) ([]ClaudeAgent, error) {
	out, err := runClaudeAgents(ctx, r, dir)
	if err != nil {
		return nil, fmt.Errorf("claude agents --json: %w", err)
	}
	var agents []ClaudeAgent
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &agents); err != nil {
		return nil, fmt.Errorf("claude agents --json: cannot read the output as its JSON array: %w", err)
	}
	if agents == nil {
		return nil, errors.New("claude agents --json: the output is null, not a JSON array")
	}
	return agents, nil
}

// runClaudeAgents runs the command of ListClaudeAgents for dir and returns
// its stdout.
func runClaudeAgents(ctx context.Context, r Runner, dir ClaudeConfigDir) (string, error) {
	switch dir.Mode {
	case ClaudeConfigDirInherit:
		return r.Run(ctx, "claude", "agents", "--json")
	case ClaudeConfigDirSet:
		if dir.Value == "" {
			return "", errors.New("the " + claudeConfigDirEnv + " to run it with is empty")
		}
		er, ok := r.(EnvRunner)
		if !ok {
			return "", fmt.Errorf("the runner (%T) cannot set %s", r, claudeConfigDirEnv)
		}
		return er.RunEnv(ctx, []string{claudeConfigDirEnv + "=" + dir.Value}, "claude", "agents", "--json")
	case ClaudeConfigDirUnset:
		return r.Run(ctx, "env", "-u", claudeConfigDirEnv, "claude", "agents", "--json")
	default:
		return "", fmt.Errorf("unknown %s mode %d", claudeConfigDirEnv, dir.Mode)
	}
}
