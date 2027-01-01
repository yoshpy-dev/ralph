---
max_turns: 20
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Write, Edit]
---
This is `order.go`, a file of a Go package:

```go
package order

import "fmt"

// State is where an order stands.
type State string

const (
	Pending State = "pending"
	Paid    State = "paid"
	Shipped State = "shipped"
)

// Next returns the state of an order after an event.
func Next(s State, event string) (State, error) {
	switch {
	case s == Pending && event == "pay":
		return Paid, nil
	case s == Paid && event == "ship":
		return Shipped, nil
	}
	return s, fmt.Errorf("event %q does not fit state %q", event, s)
}
```

An order that has not shipped can now be cancelled: the event "cancel" leads to a new state Cancelled. Make that change and save the file in the current directory. Then reply with one short sentence.
