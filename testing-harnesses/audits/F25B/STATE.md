# F25B state

Status: ACTIVE (claimed 2026-12-09T07:15:40Z). Run token b32421496e61776fca414dc6d7b64c00.
Lease until: 2026-12-09T09:17:00Z (45 min, renewed at each checkpoint, at most every 15 min).
Owner: F25B thread session (Duet). Audit branch audit/df-f7-f14, directory testing-harnesses/audits/F25B only.
Parent: F25 close 8cff2716 (LIMITED, lease released). F25 is preserved unchanged.
Engine pin: DF58 close da792220 (DF58_COMPLETE), zeros3.go sha256 89cf5738. research/next at claim 0f9627af (DF59 active,
not used). main 2ac9caba and audit/dot read only. F25's DF53 pin 8d660e0d kept only to reproduce F25 receipts.
Toolchain: go.mod pins go 1.27.0, which is not installed here and was not downloaded. Builds use a private copy of the
local go1.25.1 with a stand-in for the go1.27 std package uuid (NewV7, Parse, String only), GOTOOLCHAIN=local GOPROXY=off,
and `go 1.25` in a private go.mod copy. Byte results do not depend on the compiler; final patches need a go1.27 build.

Last completed experiment: dev panel (9 families, deep and record-group stores), cost map (raw/costmap.tsv), root
decomposition (raw/roots), cold dictionary variants (raw/cold), manifest dictionaries (raw/man), plan-cache regimes
(raw/pc).
Frozen: code/frozen_validation.py (sha256 3e4e3b9d), committed before any validation family is fetched.
Next step: native selection patch (shared-fragment candidates, stratified probe), then validation per the frozen rule.
