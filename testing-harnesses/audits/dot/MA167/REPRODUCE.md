# Reproduce MA167

Use the detached DF44 scratch module with selected source through MA166
(4153db675288bf65623cd1e8b4cfb459598377afa8ea55c52f2c6ea1ec095a3e).
Generate the benchmark source with code/gen.py BASE and gofmt. Use
replay_test.go with wrapper_test.go for the P2 discovery panel.
Bits 1/2/4 are verified decode reuse, digest interning and read scratch.
The witness count is high bits shifted right by eight.
For held P4 and concurrent tests apply code/select.py GENERATED paired
and gofmt, then use bounded_test.go.fixture (as replay_test.go) or
concurrent_test.go separately. Use GOGC=73; GOMEMLIMIT=64MiB for the
concurrent panel. Cold uses cold_test.go and verifies no twice-written
recipe. Instrumented atomics count same-page reads in both arms.
To regenerate selected.patch: code/select.py GENERATED selected and
gofmt, or apply the patch directly to the original BASE.
Native suite uses prepared full tests, code/qualification_test.go and
code/signed_test.go; testdata symlink must be visible from the scratch module.
