# F24 state

Status: ACTIVE (claimed 2026-12-07T11:33:01Z). Run token ec8531ae6f8e4b9c1e20eac93e96bb74. Lease until 2026-12-07T12:18:01Z (renew every 10-15 min).
Audit branch audit/df-f7-f14, directory testing-harnesses/audits/F24 only. No writes to research/next,
main or other audit directories; no PRs. F24 ends the authorized campaign (no F25, no DF batch).
Parent: F23 close 9dfe9ab38cafb7c98a4edfe789e0849f6e2fc9e1 (COMPLETE).

Source pin (primary): DF49 close a43758fb9a605e0da132f2e5d9fc9589ea12a7dc (DF49_PARTIAL; root-qualify and
authority PASS at the close), zeros3.go sha256 125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f.
Secondary reference: DF48 close 3ab035dd (F22/F23 pin, zeros3.go 2c18b77d...). research/next at claim
e75e0892 (DF50 active, engine 718cbe01..., provisional only). main 2ac9caba (reference only).

Next step: reconciliation (F22/F23 HANDOFF rows, DF38-DF49 recovery contracts), FAILURE_MODEL and
TRANSITIONS from the engine source, then the fault harness with an independent oracle.
