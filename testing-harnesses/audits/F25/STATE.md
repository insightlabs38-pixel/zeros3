# F25 state

Status: ACTIVE (claimed 2026-12-08T06:14:52Z). Run token d85dc64539b360a57369904408610ea4. Lease until 2026-12-08T07:36:28Z (45 min, renewed every 10-15 min; correction: the first claim commit 184af684 carried an empty Run line because the token tool was missing; this re-claim commit carries the real token and supersedes it).
Owner: F25 thread session (Duet). Audit branch audit/df-f7-f14, directory testing-harnesses/audits/F25 only.
Parent: F24 close 50ec6ae2ac2ee6e21ce1f1a253560faa081ee832 (LIMITED, explicitly closed, lease released).
Source pin (planned): DF53 close 8d660e0d (latest closed development batch at claim). research/next at claim
5267a0af (DF54 active, provisional only). main 2ac9caba (reference only, must stay untouched).
Toolchain: go.mod pins go 1.27.0; local go is 1.24.7, so GOTOOLCHAIN fetched go1.27.0 from the official Go
proxy on first use (sumdb-verified). All builds afterwards run with GOTOOLCHAIN=go1.27.0 GOPROXY=off.

Last completed experiment: dev panel (7 npm families; default/deep/strong; solid, patch-chain and block controls; all
lanes exact + verify -deep) and screen F25-I001 (hybrid delta frames: engine long copies + one LZRC literal stream primed
with the copy-source base ranges). Dev: jquery -21%, lodash -28%, caniuse -6% of delta payload (per-frame best-of), exact.
Record bodies 4 KiB/file overhead = record groups off by default (ZEROS3_RECORD_GROUPS=1: 287K -> 25K alloc on jquery).
Raw receipts raw/dev/, lab harness code/zeros3_f25lab_test.go.txt (build tag f25lab, copied into a detached 8d660e0d).
Holdout rules frozen in HOLDOUT.md (this commit, before any holdout fetch).
Next step: fetch holdout, 3 interleaved runs per family, then roots component screen and native-patch decision.
