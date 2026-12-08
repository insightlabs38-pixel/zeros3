# F25 state

Status: CLOSED 2026-12-08T07:03:49Z, verdict LIMITED. Lease released (no lease held after this commit). No successor launched.
Run token d85dc64539b360a57369904408610ea4 (the first claim commit 184af684 carried an empty Run line; the re-claim
4e66ead8 carried this token). Owner: F25 thread session. Audit branch audit/df-f7-f14, directory testing-harnesses/audits/F25.
Parent: F24 close 50ec6ae2 (LIMITED). Source: DF53 close 8d660e0d. main 2ac9caba untouched.
Toolchain: go1.27.0 per go.mod, GOTOOLCHAIN=go1.27.0 GOPROXY=off after a first automatic fetch (disclosed in EVIDENCE.md).

Last completed experiment: holdout addendum B (component-primed roots, -21.5/-34.0/-30.5%), after addendum A (record
groups, physical -10.1/-36.7/-10.5%) and the F25-I001 holdout (delta payload -17.4/-12.6/-17.0%). All exact.
Resume notes (if ever reopened): lab harness code/zeros3_f25lab_test.go.txt into a detached 8d660e0d tree, build with
-tags f25lab; corpora by code/fetch25.py (dev d-*, holdout h-*). Open: native XD frame mode for I001, component
lifecycle under DF47 for I003, measured (not modelled) read costs for I002.
