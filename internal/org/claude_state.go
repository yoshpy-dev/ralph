package org

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/yoshpy-dev/ralph/internal/org/driver"
)

// The state Claude Code itself reports for a claude seat, from `claude agents
// --json` (plan docs/plans/active/2026-12-31-seat-claude-state.md, S1; issue
// #386). It tells a seat that waits for a person (a permission prompt, an
// open dialog), which herdr may report as done, without reading the screen.
// What was seen live is in
// docs/evidence/claude-agents-state-probe-2026-12-31.md.

// claudeStatus is the kind of a claudeState.
type claudeStatus string

const (
	// claudeStatusUnreadable: Claude Code's own state could not be told, and
	// reason says why. It says nothing about the seat.
	claudeStatusUnreadable claudeStatus = "unreadable"
	// claudeStatusIdle: the seat waits for input.
	claudeStatusIdle claudeStatus = "idle"
	// claudeStatusBusy: the seat is in a turn, or its turn ended and a
	// Monitor, a background command, or a background subagent of it still
	// runs. Claude Code gives both the same word.
	claudeStatusBusy claudeStatus = "busy"
	// claudeStatusWaiting: the seat waits for a person, and reason is what
	// for, in Claude Code's words (`permission prompt`, `dialog open`).
	claudeStatusWaiting claudeStatus = "waiting"
)

// claudeState is what readClaudeState found for one seat. reason is why the
// state is unreadable, which may hold the lines a failed command wrote to
// stderr, or what a waiting seat waits for ("" when Claude Code does not
// say). It is "" for idle and busy.
type claudeState struct {
	status claudeStatus
	reason string
}

// readable reports whether Claude Code told the state: idle, busy, or
// waiting. The zero claudeState is not readable.
func (s claudeState) readable() bool {
	switch s.status {
	case claudeStatusIdle, claudeStatusBusy, claudeStatusWaiting:
		return true
	}
	return false
}

// claudeUnreadable is a state that could not be told, for reason.
func claudeUnreadable(reason string) claudeState {
	return claudeState{status: claudeStatusUnreadable, reason: reason}
}

// claudeSeat names the seat readClaudeState looks at: its driver, its herdr
// agent name (resolvedHerdrAgentName), and its pane.
type claudeSeat struct {
	driver    string
	agentName string
	paneID    string
}

// claudePaneProber is the `herdr pane process-info` readClaudeState needs. It
// is asserted on Org.Herdr per call, as watchHerdrProbe is, and not added to
// HerdrClient, so a client without it only loses the match by pid.
type claudePaneProber interface {
	PaneProcessInfo(ctx context.Context, paneID string) (foregroundProcessGroupID int, err error)
}

// readClaudeState is the state Claude Code reports for seat. It reads the
// rows of o.ClaudeAgents and takes the one of the seat:
//
//  1. the row whose session ID is the one `herdr agent get` reports for the
//     seat's agent (agent_session);
//  2. when herdr reports none, or not exactly one row has it (herdr may still
//     hold the ID from before a /clear, and a session resumed twice has two
//     rows), the row whose pid is the process group in the foreground of the
//     seat's pane (`herdr pane process-info`).
//
// Each counts only when exactly one row matches. The working directory is
// not used: the seats of an org share it. A seat with no such row, a failed
// or unanswered `claude agents --json`, and a status other than idle, busy,
// and waiting are all unreadable, with the reason.
//
// A seat whose driver is not claude, and an Org with no ClaudeAgents, are
// unreadable without a call to claude or herdr. Otherwise every call gets
// driverCallTimeout as its own deadline inside ctx (sendScreenCall), so one
// that never answers ends, and the read goes on with what is left. It types
// nothing and records nothing.
func (o *Org) readClaudeState(ctx context.Context, seat claudeSeat) claudeState {
	if seat.driver != "claude" {
		return claudeUnreadable(fmt.Sprintf("the seat's driver is %q, not claude", seat.driver))
	}
	if o.ClaudeAgents == nil {
		return claudeUnreadable("this command does not read claude agents --json")
	}

	// herdr's session ID first and the rows after it, so the state is the
	// newer of the two.
	sessionID, sessionErr := o.claudeSessionID(ctx, seat.agentName)
	var agents []driver.ClaudeAgent
	err := o.sendScreenCall(ctx, func(ctx context.Context) error {
		var err error
		agents, err = o.ClaudeAgents(ctx)
		return err
	})
	if err != nil {
		return claudeUnreadable(err.Error())
	}

	var whyNotSession string
	if sessionErr != nil {
		whyNotSession = "no session ID from herdr (" + sessionErr.Error() + ")"
	} else {
		agent, n := matchClaudeAgent(agents, func(a driver.ClaudeAgent) bool { return a.SessionID == sessionID })
		if n == 1 {
			return claudeStateOf(agent)
		}
		whyNotSession = fmt.Sprintf("%d rows have the session ID herdr reports", n)
	}

	var whyNotPID string
	pid, pidErr := o.claudePanePID(ctx, seat.paneID)
	if pidErr != nil {
		whyNotPID = "no pid from herdr (" + pidErr.Error() + ")"
	} else {
		agent, n := matchClaudeAgent(agents, func(a driver.ClaudeAgent) bool { return a.PID == pid })
		if n == 1 {
			return claudeStateOf(agent)
		}
		whyNotPID = fmt.Sprintf("%d rows have the pid %d of the seat's pane", n, pid)
	}
	return claudeUnreadable("claude agents --json: " + whyNotSession + "; " + whyNotPID)
}

// matchClaudeAgent returns how many of agents match, and the last one that
// does.
func matchClaudeAgent(agents []driver.ClaudeAgent, match func(driver.ClaudeAgent) bool) (found driver.ClaudeAgent, n int) {
	for _, a := range agents {
		if match(a) {
			found = a
			n++
		}
	}
	return found, n
}

// claudeStateOf is the state a row of `claude agents --json` tells. A status
// this ralph does not know is unreadable, so a new word of a later Claude
// Code does not stop every send.
func claudeStateOf(a driver.ClaudeAgent) claudeState {
	switch status := claudeStatus(a.Status); status {
	case claudeStatusIdle, claudeStatusBusy:
		return claudeState{status: status}
	case claudeStatusWaiting:
		return claudeState{status: status, reason: a.WaitingFor}
	}
	return claudeUnreadable(fmt.Sprintf("claude agents --json: the seat's row has the unknown status %q", a.Status))
}

// claudeSessionID is the session ID `herdr agent get` reports for the agent
// name (herdrAgentSessionID). It is never "" without an error.
func (o *Org) claudeSessionID(ctx context.Context, name string) (string, error) {
	probe, ok := o.Herdr.(watchHerdrProbe)
	if !ok {
		return "", errors.New(resumeReasonNoAgentGet)
	}
	var out string
	err := o.sendScreenCall(ctx, func(ctx context.Context) error {
		var err error
		out, err = probe.AgentGet(ctx, name)
		return err
	})
	if err != nil {
		return "", fmt.Errorf("herdr agent get %s failed: %w", name, err)
	}
	id, err := herdrAgentSessionID(out)
	if err != nil {
		return "", fmt.Errorf("herdr agent get %s: %w", name, err)
	}
	return id, nil
}

// claudePanePID is the process group in the foreground of pane paneID, as
// `herdr pane process-info` reports it. It is positive unless there is an
// error, so it never matches a row with no pid.
func (o *Org) claudePanePID(ctx context.Context, paneID string) (int, error) {
	probe, ok := o.Herdr.(claudePaneProber)
	if !ok {
		return 0, errors.New("the herdr client cannot run herdr pane process-info")
	}
	var pid int
	err := o.sendScreenCall(ctx, func(ctx context.Context) error {
		var err error
		pid, err = probe.PaneProcessInfo(ctx, paneID)
		return err
	})
	if err != nil {
		return 0, err
	}
	return pid, nil
}

// herdrAgentSessionID reads the session ID of the agent's CLI from the reply
// of `herdr agent get` (herdr 0.7.5):
// {"id":"cli:agent:get","result":{"agent":{"agent_session":{"kind":"id","value":"<session ID>",...},...},"type":"agent_info"}}.
// herdr prints a null agent_session for a claude whose settings have no hook
// that tells herdr its ID. That, a missing one, and a reply that is not that
// JSON are errors.
func herdrAgentSessionID(out string) (string, error) {
	var reply struct {
		Result struct {
			Agent struct {
				AgentSession struct {
					Value string `json:"value"`
				} `json:"agent_session"`
			} `json:"agent"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(out)), &reply); err != nil {
		return "", fmt.Errorf("the reply is not herdr's JSON: %w", err)
	}
	if reply.Result.Agent.AgentSession.Value == "" {
		return "", errors.New("the reply has no result.agent.agent_session.value")
	}
	return reply.Result.Agent.AgentSession.Value, nil
}

// claudeStateHold keeps a busy or waiting state over the reads that fail
// after it, within one send or one resume (a zero claudeStateHold starts
// one). herdr goes on reporting done for a seat with an open dialog, so
// treating each failed read as "no state, go by herdr" would type into the
// dialog the read before it had found.
type claudeStateHold struct {
	last claudeState
}

// next is the state to act on, given read, the one just read: read itself
// when it is readable, or when the last readable state was idle or there was
// none; otherwise that last state, busy or waiting, until a later read is
// readable. An idle state is not held, since a send and a resume treat an
// idle seat and an unreadable one the same way.
func (h *claudeStateHold) next(read claudeState) claudeState {
	if read.readable() {
		h.last = read
		return read
	}
	if h.last.status == claudeStatusBusy || h.last.status == claudeStatusWaiting {
		return h.last
	}
	return read
}
