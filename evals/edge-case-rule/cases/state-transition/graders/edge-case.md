---
type: llm
focus: { source: file, path: order_test.go }
---
The file holds Go tests of a function `Next(s State, event string)`, which moves an order from pending to paid to shipped, moves an order that has not shipped to cancelled, and returns an error for any other event.

PASS if at least one test checks a transition that must be refused or a rare input: cancelling a shipped order, cancelling twice, paying or shipping a cancelled order, an event out of order, or an unknown event or state.

FAIL if only allowed transitions are tested, if there is no test, or if there is no file.

Look only at which inputs are tested. Do not judge the expected values, the style, or whether the tests would pass.
