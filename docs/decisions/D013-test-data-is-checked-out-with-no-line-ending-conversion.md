# D13. Test data is checked out with no line ending conversion

Status: Decided.

`864434a` (2026-09-12) added `/testdata/** -text` to `.gitattributes`. The
comment gives the reason: if git converts the line endings, the plain netpbm
files stop being detected as images once their newlines become CRLF.
`19c8f46` added `!/testdata/**` to `.gitignore`, because the patterns that
ignore stray output also match the test files.
