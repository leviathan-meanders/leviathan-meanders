// SPDX-License-Identifier: Apache-2.0
package coord

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// splitOrder splits a comma-separated coordinator order. Blank items
// are dropped here; cmd/lm-coord refuses them before the board starts.
func splitOrder(s string) []string {
	var out []string
	for _, n := range strings.Split(s, ",") {
		if n = strings.TrimSpace(n); n != "" {
			out = append(out, n)
		}
	}
	return out
}

// actingAt returns the acting coordinator at now: the first name in
// the order that is a registered agent seen within CoordLease
// (Seen+CoordLease == now is still live). Empty when none is live.
// b.mu must be held.
func (b *Board) actingAt(now time.Time) string {
	for _, n := range b.order {
		a, ok := b.st.Agents[n]
		if ok && !a.Seen.Add(CoordLease).Before(now) {
			return n
		}
	}
	return ""
}

// updateActing recomputes the acting coordinator and logs one board
// note when it changed since the last op. b.mu must be held.
func (b *Board) updateActing(now time.Time) {
	next := b.actingAt(now)
	prev := b.acting
	if next == prev {
		return
	}
	b.acting = next
	b.addLog(serverAgent, b.handoverText(prev, next), now)
}

// handoverText says in plain English how the lead moved.
func (b *Board) handoverText(prev, next string) string {
	switch {
	case prev == "":
		return "coordinator is now " + next + " (none was live)"
	case next == "":
		return fmt.Sprintf("no coordinator is live (%s silent since "+
			"%s); add and protected paths wait for one of: %s",
			prev, b.silentSince(prev), strings.Join(b.order, ", "))
	case slices.Index(b.order, next) < slices.Index(b.order, prev):
		return "coordinator back to " + next
	default:
		return fmt.Sprintf("coordinator handed from %s to %s "+
			"(%s silent since %s)", prev, next, prev,
			b.silentSince(prev))
	}
}

// silentSince formats an agent's last Seen time in UTC.
func (b *Board) silentSince(name string) string {
	a, ok := b.st.Agents[name]
	if !ok {
		return "an unknown time"
	}
	return a.Seen.UTC().Format(time.RFC3339)
}

// isCoord reports whether agent is the acting coordinator.
func (b *Board) isCoord(agent string) bool {
	return agent != "" && agent == b.acting
}

// notCoord is the refusal for a coordinator-only action.
func (b *Board) notCoord(what string) error {
	if b.acting == "" {
		return fmt.Errorf("only the coordinator may %s, and no "+
			"coordinator is live; the first of %s to make any call "+
			"leads", what, strings.Join(b.order, ", "))
	}
	return fmt.Errorf("only the coordinator %q may %s", b.acting, what)
}
