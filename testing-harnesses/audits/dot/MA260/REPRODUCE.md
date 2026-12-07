# Reproduce MA260

Base `zeros3.go`: MA252 exact SHA-256 `07a02e3744092941709c82ac6d7e7488b8a4aec4b9969c5e0e817d497f1bcb0e`. Independently apply either patch with `patch --fuzz=0 -p1`; the exact result is `745c8367f94ebb3a9a1dafd5da7aaa15fe327c055552497b9cf0b866d8a8f4e3`. Retain root tests/testdata from the closed DF46 commit and inherited MA252 tests for qualification. Use Go 1.27, `GOMAXPROCS=2 GOGC=73`, ext4-backed `TMPDIR` and a single pinned two-CPU mask. Copy only the test files of the intended arm into the checkout.

- Isolated lab: `go test -v -count=1 -run '^TestMA260ManifestProofProvenance$' zeros3.go ma260_proof_test.go`.
- Exact native: `go test -v -count=1 -run '^(TestMA260Exact.*|TestMA252ForgoesInvalidatedOrOversizedProjection|TestMA252SelectedManifests|TestDF45ProducerIdentity|TestVerify_.*|TestInspect_SnapshotPinnedSharing_SurvivesLiveDeletion)$'`.
- Race: run the exact tests, the MA252 oversize/invalidation guard and the snapshot sharing regression under `go test -race`.
- Exact confirmation: `go test -v -count=1 -run '^TestMA260ConfirmTiming$' zeros3.go ma260_exact_test.go ma260_confirm_test.go`.
- Single file: `go build zeros3.go && go vet zeros3.go`.

Native arm 0 and two A/A controls call the baseline verification wrapper. Arm 2 is the exact owned preview candidate. In confirmation, arm 1 is the candidate and arm 2 is the one A/A control. Report paired median arm/base, not best times. The lab isolates dispatch, duplicate SHA, and removal separately; large manifests intentionally cross the inline threshold.
