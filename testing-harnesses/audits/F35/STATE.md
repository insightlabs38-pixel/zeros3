# F35 state

Status: ACTIVE (claimed)
Owner token: f4b23bdb43716779ee606650ce36f317
Lease: heartbeat 2026-12-14T21:43:24Z, expires 2026-12-14T22:43:24Z (60 min, renewed about every 40 min while work runs)
Branch: audit/f35-durable-write-economics, directory testing-harnesses/audits/F35 only.
Engine pin: research/next 619728c8156c3cf814211c0eee9e356c83e35194 (DF92_COMPLETE DF93_COMPLETE DF92_DF93_INTEGRATED; fast PASS, authority PASS).
Not pinned: research/next head 0fdbf4758 (DF97_DF98_INTEGRATED) and e2a62797a (DF95_DF96_INTEGRATED): their published fast/authority receipts are FAIL (1 fail each, TestDF92LooseInventoryConcurrentPublish, called a pre-existing load flake), so they do not meet the fast+authority PASS bar. No zeros3.go hunk between 619728c81 and 0fdbf4758 touches a sync call or the PUT/publication path (checked at claim; re-checked in README).
Predecessor: F34_COMPLETE 1e6b4f7b3 (remote STATE.md: lease released 2026-12-14T15:06:11Z).
Checkpoints: claim; freeze (FROZEN.md).
Resume point: build P1/P2 patches, then A/A, screening and confirmation runs per FROZEN.md.
Remaining: prototypes, scored runs, crash and failure checks, held-out, qualification, README/IDEAS, close.
