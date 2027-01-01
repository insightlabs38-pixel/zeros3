# DF241 lab, 2026-12-31 (expectations: code/HOLDOUT.md, fixed before the lab ran)

Final binary (after the plan and run cost fixes); the first run, on 187c83fe, gave the same decisions and bytes within 44.
Data: 14 sdists of pip and 14 of setuptools from PyPI (code/fetch.py; releases.json sha256 5d18acdd3a56...), upload times as the
generations' times. Store built by TestDF241Lab (build phase, tag df241lab, 1m26s with compile), 122,851,328 allocated bytes:
P 14 generations, B (fork of P@7) 4, S (owner ci, captured @5) 14, V 15 (an empty first one). Driver: code/lab.py, checks
code/verify.py (a model of the rules from the release times, the store's directory, exports against tarfile/gzip). Rules: rules.json.
Machine: the cloud container; the lab ran alone. Timings per command in lab.jsonl (wall, user, sys, peak RSS of the child).

| | result | judged |
|---|---|---|
| E1 | after run: every root's generations on disk = the model's (P, B, S, V) | met |
| E2 | P@7 kept as "branch base: the common generation with B", S@5 as "capture SERIES@1"; plan held 2 | met |
| E3 | plan released unique bytes 70,275,745 = closures of all generations 70,275,745 (33 generations end) | met |
| E4 | fell 67,543,040 after gc + default repack (released local 70,684,545): 3,184,531 reclaimable stay in packs over 50% live; after repack -max-live-percent 100: fell 70,737,920, within the bound (+53,375) | miss as written, met with a full repack |
| E5 | 11 generations left of P, S and V export byte for byte as their releases | met |
| E6 | rules: put, plan, run + gc, repack (5 commands; with the full repack 0.41 s wall in all); incumbent: 60 commands (usage, 2 lists, per root generations + a show of every generation for its time (47) + retain, gc, repack), 2.64 s | met for the rules; the incumbent costs more than the 11 expected, because no listing gives times |
| E7 | incumbent reaches the same set (retain kept P@7 and S@5 without a word: output is only {"deleted": N}); retain has no dry run and no figure of bytes | met |
| E8 | two days on: classes GLACIER_IR 26 versions 40,090,582 bytes; cold tier holds 40,133,022 after rebalance (0.29 s); warm 3,167,925 for STANDARD_IA 3,164,873 | met |

Bounded runs (C): run -max 4 ten times reaches A's set (restartable, each run applies only what the rules still end).
First attempt found an export mismatch of P@12 (PKG-INFO): sdists give every file the time 1970-01-01 and an equal size between
releases, so sync without -checksum kept the old bytes (documented sync behaviour, present before any rule ran); the lab syncs with
Checksum since. Repack with compression auto first hid E4 (it also compressed what stays); the lab repacks with -compression off.
