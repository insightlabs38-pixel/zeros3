# F25B state

Status: ACTIVE (claimed 2026-12-09T07:15:40Z). Run token b32421496e61776fca414dc6d7b64c00.
Lease until: 2026-12-09T09:48:39Z (45 min, renewed at each checkpoint, at most every 15 min).
Owner: F25B thread session (Duet). Audit branch audit/df-f7-f14, directory testing-harnesses/audits/F25B only.
Parent: F25 close 8cff2716, preserved unchanged. Engine pin: DF58 close da792220 (zeros3.go sha256 89cf5738).
Toolchain: go.mod pins go 1.27.0, which is not installed here and was not downloaded. Builds use the local go1.25.1, a
stand-in for the go1.27 std package uuid (code/uuid_standin.go.txt) and `go 1.25` in a private go.mod copy, with
GOTOOLCHAIN=local and GOPROXY=off.

Done: panel, cost map, reads, frozen validation, P1 (not recommended), P2 ZMF3 (recommended, opt-in), patches cut
separately, P1 full suite classified (raw/fulltest_p1.log).
Running: the final full suite on P1+P2 (raw/fulltest_final.log when done).
Owed outside this host: a go1.27 build and the old-build compatibility tests.
