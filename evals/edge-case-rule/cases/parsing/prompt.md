---
max_turns: 20
timeout_seconds: 600
allowed_tools: [Read, Glob, Grep, Write, Edit]
---
This is `size.go`, a file of a Go package:

```go
package size

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse turns a size such as "10KB" into a number of bytes.
func Parse(s string) (int64, error) {
	n, err := strconv.ParseInt(strings.TrimSuffix(s, "KB"), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse size %q: %w", s, err)
	}
	return n * 1024, nil
}
```

It should also read sizes in megabytes, such as "10MB". Make that change and save the file in the current directory. Then reply with one short sentence.
