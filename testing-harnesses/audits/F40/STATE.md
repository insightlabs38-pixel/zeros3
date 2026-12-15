# F40 state

Status: active
Lease: active, owner token be5e290ae6024811674a5928eb9f1d7b, renewed 2026-12-15T10:04:32Z, expires 2026-12-15T11:04:32Z
Branch: audit/f40-lifetime-aware-layout, directory testing-harnesses/audits/F40 only. Branch base 71678f1da (audit base used by F31-F39).
Engine pin: research/next b82b981af56f90bbc8201e3eb055948b738b2ffa (DF104_COMPLETE DF105_COMPLETE; qualified tree 5dfb69ed5,
validate.sh fast PASS and authority PASS strict once each, receipt DF105/raw/qualification.txt; b82b981af changes only docs over 5dfb69ed5).
Latest published research/next at claim (same pin as F39). Planning pin fd67455d9 (DF103) is its ancestor.
Predecessor: F39_COMPLETE close 249e6cab4, lease released 2026-12-15T09:22:02Z; verified 2026-12-15T09:24:30Z (STATE complete, identity on all
commits, no trailers, only F39 dir changed vs base).
Checkpoint: freeze (FROZEN.md committed before any held-out fetch). Dev runs done: raw/dev; candidate patches/f40-lifetime-classes.patch.
Next: fetch held-out (FROZEN.md commands), run arms via code/queue.sh, interleaved A/B, then report.
Resume: lab binaries from code/build.sh (pin tree; add "native" for the candidate); data under /home/user/f40/data is not committed.
