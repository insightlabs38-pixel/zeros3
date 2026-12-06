# Reproduce LR106

Go 1.27, selected MA167 base (92c9f45b630c678add6e57e3969e13e957c1bd0afa95066a192e8763c8c5deba).
Generate an instrumented source with code/gen.py BASE and gofmt. Add
wrapper_test.go, put_test.go and flush_test.go. Run TestLR106NativeFlushCost
at pinned P4. Modes 0/1/2 are no delay, 250 µs on journal sync, and 250 µs
on the watermark. Counter wall time includes the actual scheduler delay.
For v1 use gen-v1-control.py BASE and v1_test.go.fixture as v1_test.go
instead, P2. For compact control instrument the independent MA168
preview and use compact_test.go.fixture instead (0/1 unshaped JSON/compact,
2/3 shaped JSON/compact; P2). Fence is written outside timing.
Use barrier_test.go for the native part/abort replay race; auth group
checking is read-only after fixture close. No engine patch in LR106.
