package org

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/yoshpy-dev/ralph/internal/org/protocol"
)

// The episodes of the cross-org watch's alerts (plan
// 2026-11-12-watch-alert-dedupe, D1 and D2): a condition that fires again
// while its earlier ALERT is pending, or while its ALERT item is not
// resolved, is recorded as a recurrence of it instead of a new ALERT.
// raiseOrClear and escalateToInbox (watch.go) call these. result_missing's
// raiseResultMissing records its recurrences with its own copy,
// recordResultMissingRecurrence (watch_result_missing.go; see
// recordRecurrence). A stall or a result_missing that stays up after its
// episode has ended is raised again after watchRepeatAfter (repeatDue; plan
// 2027-01-01-watch-stall, Scope 4).

// alertIDKey returns the conditionKey part of an alert_id of watchAlertID's
// shape, everything before its last "@", or "" when alertID has no "@". The
// watch finds the open episode of a key by it (pendingAlertForKey,
// openAlertItemForKey; plan 2026-11-12-watch-alert-dedupe, D1 and D2), so
// it must stay in step with watchAlertID, as alertIDConditionType does.
func alertIDKey(alertID string) string {
	at := strings.LastIndex(alertID, "@")
	if at < 0 {
		return ""
	}
	return alertID[:at]
}

// pendingAlertForKey returns the pending alert of status whose alert_id has
// key as its conditionKey part (alertIDKey), with that alert_id (its key in
// PendingAlerts), or "" and nil when there is none. A status file written
// before plan 2026-11-12-watch-alert-dedupe can hold several for one key;
// then it returns the oldest by the time in its alert_id
// (escalatedTimestamp, ties by alert_id), the one the deadman sweep
// escalates first, so the result does not depend on map order.
func pendingAlertForKey(status *watchStatusFile, key string) (string, *watchPendingAlert) {
	var bestID string
	var best *watchPendingAlert
	for alertID, pending := range status.PendingAlerts {
		if pending == nil || alertIDKey(alertID) != key {
			continue
		}
		if best == nil || escalatedTimestamp(alertID) < escalatedTimestamp(bestID) ||
			(escalatedTimestamp(alertID) == escalatedTimestamp(bestID) && alertID < bestID) {
			bestID, best = alertID, pending
		}
	}
	return bestID, best
}

// alertItemWithRecurredID returns the first item in items, in any state,
// that holds a recurred event whose alert_id is alertID, and whether there
// is one. An alert escalated as a recurrence has its alert_id only there,
// so escalateToInbox reads it to tell an alert already recorded (a watch
// that ended before it saved its status file, whose pending alert keeps its
// alert_id) from a new one (plan 2026-11-12-watch-alert-dedupe, D2).
func alertItemWithRecurredID(items []InboxItem, alertID string) (InboxItem, bool) {
	for _, item := range items {
		if slices.ContainsFunc(item.Events, func(ev InboxEvent) bool { return ev.Event == InboxEventRecurred && ev.AlertID == alertID }) {
			return item, true
		}
	}
	return InboxItem{}, false
}

// openAlertItemForKey returns the TYPE ALERT item of orgID in items whose
// alert_id has key as its conditionKey part (alertIDKey) and that is not
// resolved (open or acked), and whether there is one. items are in ID order
// (InboxStore.Read); an inbox written before plan
// 2026-11-12-watch-alert-dedupe can hold several such items, and then it
// returns the latest.
func openAlertItemForKey(items []InboxItem, orgID, key string) (InboxItem, bool) {
	for i := len(items) - 1; i >= 0; i-- {
		item := items[i]
		if item.Type == protocol.TypeAlert && item.OrgID == orgID && item.State != InboxStateResolved && alertIDKey(item.AlertID) == key {
			return item, true
		}
	}
	return InboxItem{}, false
}

// reconcilePendingAlertsWithInbox escalates now, with escalateAlert, each
// pending alert of status that the inbox already holds: an item whose
// alert_id is the alert's, or an item, in any state, with a recurred event
// of that alert_id (alertItemWithRecurredID). escalateAlert records an
// escalation in the inbox first, and evaluateCycle saves the watch-status
// file only at the end of the cycle, so a watch that stopped between the
// two left in the file an alert it had already escalated, and the next
// watch loads it as pending (cycle 3 cross-review of plan
// 2026-11-12-watch-alert-dedupe). The escalation is the one the deadman
// sweep would make of it later in the cycle, escalateToInbox's replay of
// such an alert: no second item and no second recurred event, one stderr
// line naming the alert and the item, and the send to the human of an item
// that is open with no notified event when this watch cannot leave it to
// the director (escalateRecordedItem; D4 of plan
// 2026-10-23-watch-escalation-inbox). escalateAlert then records the alert
// in status.Escalated and deletes it from status.PendingAlerts, whatever
// the leader did since and however long ago the alert was sent: it has
// been escalated already.
//
// evaluateCycle runs it before any seat is evaluated. Left pending, the
// alert would take a new firing of its (org, seat, condition) as a
// recurrence (foldIntoPendingAlert), and the deadman sweep's replay would
// then delete it with nothing sent or recorded for that firing: a firing
// after the director resolved the item would be lost, and the key,
// recorded as Active, would raise nothing until it cleared. With the alert
// gone, the firing reaches recordRecurrence's inbox branch, which goes by
// the item's state now: a recurrence of an item that is open or acked, a
// new ALERT once it is resolved.
//
// The inbox is read once here; escalateToInbox reads it again for each
// alert escalated, and only a watch that stopped in that window leaves
// one. With no inbox store, no pending alert, or an inbox that cannot be
// read (the deadline sweep at the start of the cycle already says so on
// stderr), it does nothing, and the pending alerts go on as before.
func (w *watchRun) reconcilePendingAlertsWithInbox(status *watchStatusFile, now time.Time) {
	if w.org.Inbox == nil || len(status.PendingAlerts) == 0 {
		return
	}
	inbox, err := w.org.Inbox.Read()
	if err != nil {
		return
	}
	for alertID, pending := range status.PendingAlerts {
		if pending == nil {
			continue
		}
		held := slices.ContainsFunc(inbox.Items, func(item InboxItem) bool { return item.AlertID == alertID })
		if !held {
			_, held = alertItemWithRecurredID(inbox.Items, alertID)
		}
		if held {
			// No batch: a send here is notified on its own (plan
			// 2026-11-12-alert-notify-batch, D2).
			w.escalateAlert(status, alertID, pending, now, nil)
		}
	}
}

// beforeAppendRecurred is a no-op by default; tests reassign it (the
// package-level seam of afterStopRequestTaken) to change the inbox between
// the read that found an open ALERT item of a key and the append of its
// recurred event, which is the window in which the director can resolve
// the item, or ack it, which matters for a grown usage_limited condition
// (recordUsageLimitRecurrence appends it with AppendRecurredIfOpen, which
// refuses an acked item).
var beforeAppendRecurred = func() {}

// recordRecurrence records a rising edge of (orgID, seatID, condType) as a
// recurrence of that key's open episode, if there is one (plan
// 2026-11-12-watch-alert-dedupe, D1), and reports whether it did:
//
//   - a pending alert of the key whose episode has not ended
//     (foldIntoPendingAlert) gets one more Recurrences, which
//     escalateToInbox carries to the alert's item in one recurred event
//     recorded at escalation time, so the item's last_recurred_at for that
//     event is the escalation time, not now;
//   - otherwise an ALERT item of orgID for the key that is not resolved
//     (openAlertItemForKey, in the inbox read once here) gets a recurred
//     event with a new alert_id of the firing (watchAlertID), count 1, and
//     note, and one stderr line names the item.
//
// It reports false, and the caller sends a new ALERT, when there is
// neither, when there is no inbox store or the inbox cannot be read (the
// deadline sweep at the start of the cycle already says so on stderr), and
// when the append fails: the director resolved the item meanwhile
// (ErrInboxResolved) with no line, any other failure with one stderr line.
// A failure goes toward a new ALERT, never toward silence.
//
// recordResultMissingRecurrence (watch_result_missing.go) records a rise of
// result_missing the same way, for one ALERT's episode only (plan
// 2026-11-22-org-result-missing, self-review M1 and R2-L3): it copies this
// function's inbox branch (the recurred event's alert_id from watchAlertID,
// beforeAppendRecurred, the handling of ErrInboxResolved, the stderr lines)
// and foldIntoPendingAlert's test of the leader. A change to one of them
// changes that copy too.
func (w *watchRun) recordRecurrence(status *watchStatusFile, orgID, seatID, condType string, now time.Time, note string) bool {
	key := conditionKey(orgID, seatID, condType)
	org, seat := PrintableInboxText(orgID, false), PrintableInboxText(seatID, false)
	if w.foldIntoPendingAlert(status, orgID, seatID, condType) {
		return true
	}
	if w.org.Inbox == nil {
		return false
	}
	inbox, err := w.org.Inbox.Read()
	if err != nil {
		return false
	}
	item, ok := openAlertItemForKey(inbox.Items, orgID, key)
	if !ok {
		return false
	}
	beforeAppendRecurred()
	if err := w.org.Inbox.AppendRecurred(item.ID, watchAlertID(key, now), note, 1); err != nil {
		if !errors.Is(err, ErrInboxResolved) {
			_, _ = fmt.Fprintf(w.stderr, "watchdog: org=%s seat=%s condition=%s fired again while inbox item %s is not resolved, "+
				"but the recurrence was not recorded (%v); sending a new ALERT\n", org, seat, condType, item.ID, err)
		}
		return false
	}
	_, _ = fmt.Fprintf(w.stderr, "watchdog: org=%s seat=%s condition=%s fired again; recorded as a recurrence on inbox item %s (recurrences=%d)\n",
		org, seat, condType, item.ID, item.Recurrences+1)
	return true
}

// foldIntoPendingAlert adds one Recurrences to the pending alert of the key
// of (orgID, seatID, condType) (conditionKey, pendingAlertForKey) and
// reports true, so the rising edge sends no new ALERT (plan
// 2026-11-12-watch-alert-dedupe, D1). A pending alert whose subject is not
// the leader first gets the test it shares with checkDeadman, which clears
// it by that test (leaderActedSinceAlert), against the manifest read again
// here, since checkDeadman reads it after every seat of the cycle: when the leader has
// acted since that alert was sent, its episode has ended, so the alert is
// deleted, as checkDeadman would delete it later in the cycle, and the next
// pending alert of the key, if any, is tried. Otherwise the leader would
// never hear of this firing: the deadman sweep would clear the alert that
// holds it, and the key, recorded as Active, would raise nothing until it
// cleared. A pending alert about the leader takes the recurrence with no
// test, as the deadman sweep escalates it in the cycle that sent it. A
// pending alert the inbox already held when the cycle started does not get
// here: evaluateCycle escalated it, and so dropped it, before the seats
// (reconcilePendingAlertsWithInbox), unless the inbox could not be read.
//
// It reports false when no pending alert of the key is left, and also,
// with one stderr line naming the alert and leaving it as it is, when the
// manifest cannot be read, so the watch cannot tell whether the leader
// acted: the caller then goes on as for a key with no pending alert, toward
// a new ALERT. The org and seat in that line are escaped for stderr.
func (w *watchRun) foldIntoPendingAlert(status *watchStatusFile, orgID, seatID, condType string) bool {
	key := conditionKey(orgID, seatID, condType)
	var events []ManifestEvent
	read := false
	for {
		alertID, pending := pendingAlertForKey(status, key)
		if pending == nil {
			return false
		}
		if pending.Subject != LeaderIdentity {
			if !read {
				rr, err := w.org.Manifest.Read()
				if err != nil {
					_, _ = fmt.Fprintf(w.stderr, "watchdog: org=%s seat=%s condition=%s fired again while its ALERT %s is pending, "+
						"but the manifest could not be read to tell whether the leader acted since (%v); not recorded as a recurrence of it\n",
						PrintableInboxText(orgID, false), PrintableInboxText(seatID, false), condType, PrintableInboxText(alertID, false), err)
					return false
				}
				events, read = rr.Events, true
			}
			if w.leaderActedSinceAlert(orgID, pending, events) {
				delete(status.PendingAlerts, alertID) // the leader answered it: the episode has ended
				continue
			}
		}
		pending.Recurrences++
		return true
	}
}

// watchRepeatAfter is how long a stall or a result_missing that stays up goes
// without a new ALERT once its last one has ended (plan
// 2027-01-01-watch-stall, Scope 4 and D3): a condition is raised once until it
// clears, so without a repeat nothing would tell of a seat that stays stopped
// after the leader answered its ALERT or the item of it was resolved. For the
// leader's stall it is also how long the state that item was closed in is not
// raised again when the stall clears and rises (leaderStallAsClosed).
// Liveness, scope_change, and usage_limited are not repeated, nor is the stall
// of a seat the leader waits for nothing from (seatTaskIsOver).
const watchRepeatAfter = 30 * time.Minute

// repeatWaitOver reports whether watchRepeatAfter has passed at now since ts.
// A ts that is not RFC3339, which only a hand edit writes, does not hold an
// ALERT back.
func repeatWaitOver(ts string, now time.Time) bool {
	at, err := time.Parse(time.RFC3339, ts)
	return err != nil || now.Sub(at) >= watchRepeatAfter
}

// risenCondition returns the record of a condition that rises at now, after
// rec, its record until now (nil for none). AlertTS stays that of rec, or is
// now without one; a caller that sends an ALERT for the rise puts its time
// there.
func risenCondition(rec *watchConditionRecord, now time.Time) *watchConditionRecord {
	ts := now.UTC().Format(time.RFC3339)
	risen := &watchConditionRecord{Active: true, FirstTS: ts, AlertTS: ts}
	if rec != nil && rec.AlertTS != "" {
		risen.AlertTS = rec.AlertTS
	}
	return risen
}

// repeatDue reports whether a condition that has stayed up is to be raised
// again at now: watchRepeatAfter has passed since its last ALERT (AlertTS of
// rec, or FirstTS in a record an earlier ralph wrote) and since the inbox item
// of that ALERT was resolved, if it became one. pending is that ALERT while it
// waits for the leader, and itemOf finds its item in the inbox: while either
// is open, it stands for the condition and nothing is due. An inbox that
// cannot be read counts as one without the item, toward an ALERT (D4 of the
// plan).
//
// The caller drops rec when it raises the condition again, so the wait counts
// from now even if the firing ends as a recurrence: otherwise the next cycle
// would find it due again.
func (w *watchRun) repeatDue(rec *watchConditionRecord, pending *watchPendingAlert, itemOf func([]InboxItem) (InboxItem, bool), now time.Time) bool {
	if rec == nil || !rec.Active || pending != nil || !repeatWaitOver(cmp.Or(rec.AlertTS, rec.FirstTS), now) {
		return false
	}
	item, ok := w.alertItem(itemOf)
	return !ok || (item.State == InboxStateResolved && repeatWaitOver(item.ResolvedAt, now))
}

// stallRepeatDue is repeatDue for the stall of seatID of orgID. A stall's
// ALERT and its item go by the key, as in recordRecurrence.
func (w *watchRun) stallRepeatDue(status *watchStatusFile, orgID, seatID string, now time.Time) bool {
	key := conditionKey(orgID, seatID, condStall)
	_, pending := pendingAlertForKey(status, key)
	return w.repeatDue(status.Conditions[key], pending, func(items []InboxItem) (InboxItem, bool) {
		return lastAlertItemForKey(items, orgID, key)
	}, now)
}

// alertItem returns the item find picks from the inbox, and whether there is
// one. ok is false too when there is no inbox store or it cannot be read.
func (w *watchRun) alertItem(find func([]InboxItem) (InboxItem, bool)) (item InboxItem, ok bool) {
	if w.org.Inbox == nil {
		return InboxItem{}, false
	}
	inbox, err := w.org.Inbox.Read()
	if err != nil {
		return InboxItem{}, false
	}
	return find(inbox.Items)
}

// lastAlertItemForKey returns the ALERT item of orgID for key that is not
// resolved (openAlertItemForKey), or else the latest resolved one, and whether
// there is either.
func lastAlertItemForKey(items []InboxItem, orgID, key string) (InboxItem, bool) {
	if item, ok := openAlertItemForKey(items, orgID, key); ok {
		return item, true
	}
	for _, item := range slices.Backward(items) {
		if item.Type == protocol.TypeAlert && item.OrgID == orgID && alertIDKey(item.AlertID) == key {
			return item, true
		}
	}
	return InboxItem{}, false
}

// escalateAsRecurrence is escalateToInbox for an alert whose (org, seat,
// condition) has item, an ALERT item that is not resolved and holds another
// alert_id (plan 2026-11-12-watch-alert-dedupe, D2). It appends one recurred
// event to item with alertID and a count of 1 plus the alert's own
// Recurrences (a negative one, which only a hand edit writes, counts as 0),
// writes one stderr line naming item, and reports true; it sends nothing to
// the human, so item keeps its own deadlines. It reports false, so the
// caller records a new item, when the append fails: with no line when the
// director resolved item meanwhile (ErrInboxResolved), with one line
// otherwise.
func (w *watchRun) escalateAsRecurrence(alertID string, pending *watchPendingAlert, item InboxItem, head string) bool {
	beforeAppendRecurred()
	if err := w.org.Inbox.AppendRecurred(item.ID, alertID, "", 1+max(pending.Recurrences, 0)); err != nil {
		if !errors.Is(err, ErrInboxResolved) {
			_, _ = fmt.Fprintf(w.stderr, "%s -- not recorded as a recurrence on inbox item %s, which is not resolved (%v); recording a new item\n",
				head, item.ID, err)
		}
		return false
	}
	_, _ = fmt.Fprintf(w.stderr, "%s -- recorded as a recurrence on inbox item %s (state=%s), an ALERT of the same seat and condition that is not resolved; "+
		"no new item is recorded or sent; read it with: %s\n", head, item.ID, item.State, InboxCommand("show", item.ID, w.org.InboxHintStateDir))
	return true
}
