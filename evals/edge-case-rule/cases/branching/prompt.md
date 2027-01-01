---
max_turns: 20
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Write, Edit]
---
This is `fee.go`, a file of a Go package:

```go
package shipping

// Fee returns the shipping fee in yen for a parcel of the given weight.
func Fee(grams int) int {
	if grams <= 500 {
		return 300
	}
	return 600
}
```

Parcels of more than 2000 grams now cost 900 yen. Make that change and save the file in the current directory. Then reply with one short sentence.
