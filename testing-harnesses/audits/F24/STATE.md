# F24 state

Status: CLOSED LIMITED (claimed 2026-12-07T11:33:01Z; closed by the commit "F24 close: LIMITED"). Run token
ec8531ae6f8e4b9c1e20eac93e96bb74. Lease released at close; the renewer is stopped.
Audit branch audit/df-f7-f14, directory testing-harnesses/audits/F24 only. No writes to research/next,
main or other audit directories; no PRs. F24 ends the authorized campaign (no F25, no DF batch).
Parent: F23 close 9dfe9ab38cafb7c98a4edfe789e0849f6e2fc9e1 (COMPLETE).

Source pin (primary): DF49 close a43758fb9a605e0da132f2e5d9fc9589ea12a7dc (DF49_PARTIAL; root-qualify and
authority PASS at the close), zeros3.go sha256 125c8761766169172da147656111cc47c64c3e6259f72a2c33b3267d2d2d8f5f.
Secondary reference: DF48 close 3ab035dd (F22/F23 pin, zeros3.go 2c18b77d...). research/next at claim
e75e0892 (DF50 active, engine 718cbe01..., provisional only). main 2ac9caba (reference only).

Progress (13:50Z): all four 7C domains ran with 0 unsafe outcomes in 850 non-superseded FAULT_MATRIX rows
(D1 590, D2 66, D3 117, D4 16, holdout 61). Holdout H1-H7 ran; H6 mutants M1, M3, M4, M5 detected, M2 missed
by its frozen case (F24-012). F24-001 (HIGH, published in FINDINGS.tsv): versionId ignored on single-object
GET/HEAD/DELETE; DELETE ?versionId=<any> removes the current object, permanently under history pruning.
Candidate patch passes vet, targeted, authority and validate.sh vectors+fast (raw/tests/p49).
Correction: HOLDOUT.md was frozen in commit 711cd5fd at 13:03:48Z (its text says about 13:15Z); the first
holdout receipt is 13:09:09Z, so the freeze preceded every holdout run.
Close (14:01Z): LIMITED. All four 7C domains ran with real coverage and 0 unsafe rows, and every deliverable
is written (README.md, MANIFEST.tsv). Not COMPLETE because of the exclusions in METHOD.md (replication,
real SDK replay, real power loss and media, cgroup memory, takeover concurrency, cache poisoning, slow
clients, cold cache, 10^7 objects, F23 P3, full Q1 suites, no 7D prototype) and the holdout miss of M2
(F24-012). F24-001 (HIGH) is unresolved on research/next and reproduces on 75e1846b; the candidate patch is
in patches/. Remote at close: main 2ac9caba (unchanged), research/next 75e1846b (DF50 close, not written
by F24). F24 ends the campaign: no F25, DF batch or integration was started.
