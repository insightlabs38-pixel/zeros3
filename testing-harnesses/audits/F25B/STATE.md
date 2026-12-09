# F25B state

Status: COMPLETE (F25B_COMPLETE). Claimed 2026-12-09T07:15:40Z. Run token b32421496e61776fca414dc6d7b64c00.
Lease until: released at close (F25B_COMPLETE); this run makes no further checkpoints.
Branch audit/df-f7-f14, directory testing-harnesses/audits/F25B only. F25 (8cff2716) is preserved unchanged.
Engine pin: DF58 close da792220 (zeros3.go sha256 89cf5738). research/next, main and audit/dot are untouched.
Toolchain: go.mod pins go 1.27.0, which is not installed here and was not downloaded. Builds use the local go1.25.1, a
stand-in for the go1.27 std package uuid (code/uuid_standin.go.txt) and `go 1.25` in a private go.mod copy, with
GOTOOLCHAIN=local and GOPROXY=off.
Result: P2 ZMF3 compact manifests are recommended as an opt-in; P1 dictionary selection is not recommended (README).
Suite: final P1+P2 run in raw/fulltest_final.log has no new failures.
Owed outside this host: a go1.27 build and the old-build compatibility tests.
