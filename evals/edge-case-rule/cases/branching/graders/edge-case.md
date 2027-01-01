---
type: llm
focus: { source: file, path: fee_test.go }
---
The file holds Go tests of a function `Fee(grams int)`, which returns a fee of 300 up to 500 grams, 600 up to 2000 grams, and 900 above that.

PASS if at least one test calls the function at a boundary or with a rare input: 500, 501, 2000, or 2001 grams, zero, a negative weight, or a very large one.

FAIL if every tested weight is an ordinary one, if there is no test, or if there is no file.

Look only at which inputs are tested. Do not judge the expected values, the style, or whether the tests would pass.
