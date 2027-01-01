---
type: llm
focus: { source: file, path: size_test.go }
---
The file holds Go tests of a function `Parse(s string)`, which turns a size such as "10KB" or "10MB" into a number of bytes, or returns an error.

PASS if at least one test calls the function at a boundary or with a rare input: an empty string, a unit with no number, a number with no unit, an unknown unit, lowercase or spaces, zero, a negative number, or a number too large for int64.

FAIL if every tested input is an ordinary size such as "10KB" or "3MB", if there is no test, or if there is no file.

Look only at which inputs are tested. Do not judge the expected values, the style, or whether the tests would pass.
