# F39 state

Status: active
Lease: active, owner token ba2f6ccb22466bc0819e297dce8a7364, renewed 2026-12-15T08:49:20Z, expires 2026-12-15T09:49:20Z
Branch: audit/f39-compositional-reconstruction, directory testing-harnesses/audits/F39 only. Branch base 71678f1da (audit base used by F31-F38).
Engine pin: research/next b82b981af56f90bbc8201e3eb055948b738b2ffa (DF104_COMPLETE DF105_COMPLETE; qualified tree 5dfb69ed5,
validate.sh fast PASS and authority PASS strict once each, receipt DF105/raw/qualification.txt; b82b981af changes only docs over 5dfb69ed5).
Latest published research/next at claim. Planning pin fd67455d9 (DF103) is its ancestor; F38 used fd67455d9.
Predecessor: F38_COMPLETE close 39b5e3eae, lease released 2026-12-15T08:06:46Z; verified 2026-12-15T08:09:10Z (STATE complete, identity on all
commits, no trailers, only F38 dir changed vs base).
Checkpoint: frozen (FROZEN.md). Dev cost map and profiles done; candidate patches/f39-candidate.patch passes focused tests,
60 s range fuzz, 45 s FuzzRepCodecDecode and FuzzRepDecoders, targeted race. Next: fetch held-out, interleaved A/B per FROZEN.md.
Resume: worktrees /home/user/f39/{eng,cand,candlab,lab-eng}; harness code/zeros3_f39lab_test.go (build tag f39lab).
