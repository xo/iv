# D12. A test skips when its tool, its library support or its file is missing

Status: Proposed. Amended by D27.

The tests call `t.Skip` when an external command is not in `$PATH`, when
libmagic is not available, when a test file is missing, when the network is not
available (`blitz.ErrFetch`), and when this build of libvips cannot read or
write a format (`ErrUnsupportedFormat`). `19c8f46` gives one case: the libvips
of MSYS2 has no pdf loader. The rule holds in every test that needs one of
these. Nothing shows that a maintainer chose it as a rule, so ask a maintainer.

A maintainer did not make it a rule. D27 replaces it: a test fails.
