# MA768: Compact replay UUID scratch — qualified

Exact standalone review patch for closed DF63 `ed7845dbe22cbea82ff60203d6208f77333a4e24`. Only compact root UUID rendering uses stack scratch. The final Go strings still own the same text. Both ordinary and distinct version UUIDs have exact field parity. ETag scratch was neutral and is not included. No record, format, namespace, or replay policy change.

[Native interleaved screening](SCREEN.md) showed **about 5.1% fewer allocated bytes and 14.4% fewer allocations** on both overwrite-heavy flat and grouped compact journals. Insert-only bytes improved 2.5%, and JSON-only control was neutral. No CPU or latency improvement claimed. The benefit is largely from removing one intermediate allocation per UUID during compact replay, not from reading less.

Six focused amd64 race tests passed: distinct UUID/ETag wire cases, compact flat replay, namespace seal and checkpoint reopening, clean journal reopening, grouped replay, and producer identity. Reapplied the patch at zero fuzz to a second pinned source and confirmed exact reconstruction. Qualified source SHA-256 `9e99f9bde2bb80997534b5e2f3efc173a69641d0e284497b464fd9172a043a8d`. No full-suite or production merge.

Reproduction: [screen](SCREEN.md) has the instrumented source, test and matrix. For qualification apply the patch to pinned DF63, add qualify_test.go, and run the tests from qualify.sh with Go 1.27.0 (or use the pinned setup). The standalone source-digest helper is included if editing the patch.
