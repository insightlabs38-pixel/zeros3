# Method

Source pin a87a40f (DF39 close), pristine. Engine binary `zeros3` = F20's `zeros3-df39` (sha256 933a249b...,
`vcs.revision=a87a40f`, unmodified). Applier/reader `f21.test` = a87a40f plus the build-tagged file
`code/zeros3_f21_test.go` only, built in a disposable detached worktree. Plan cache off (`ZEROS3_PLAN_CACHE=off`) so
both lanes pay full optimize CPU. One 4 vCPU host, three arrivals in parallel; CPU is per child process (user+sys).

## Arrivals (`code/arrivals.py`, `raw/arrivals.tsv`)
Registry publish times of stable versions (F20's `raw/lines/_times`). For react, express, typescript, protobufjs and
axios, every release whose natural base (highest stable version below it published before it) is not among the two
most recently published stable versions before it: 97; axios 0.30.4 skipped because the registry no longer serves
0.30.4 and 1.14.1 (`raw/skipped.tsv`). Times: the base is pruned when the second release after it is published;
the arrival is pruned when the second release after it is published (or is still live on 2026-12-05).

## Content (`code/fetch_f21.py`)
241 tarballs, each checked against the registry's sha512 integrity, members extracted with the first path component
stripped and recorded with SHA-256 (`raw/members.tsv.gz`, 17,793 members). typescript is sampled to `lib/typescript.js`
and `lib/tsc.js`; other packages use every file. Content is not published.

## Lanes (`code/run_step1.py`, rules frozen in STEP1_RULES.md before the fetch)
Per arrival, three fresh stores: BASE (L2, L1, then v), RES (b, L2, L1, then v; b's paths absent from L1 and L2
deleted right after their put, so b is history only) and CDC (v alone, no optimize). Puts go through the in-process
PutObject path; maintenance (`authority optimize -apply`, `gc -apply`, `repack -apply -recompress
-max-live-percent 100`, `compact`, `gc -apply`) runs as separate CLI processes. Measures: store allocation
(st_blocks) without plan-cache/remote-cache (primary, frozen) and payload allocation (packs, chunks, tier packs;
secondary). After the final maintenance every current and history version of every key is read in full through the
served GET path and the history reader and compared by SHA-256 with the model and the manifest digest.

## Evaluation (`code/step1_eval.py`)
G_live = A1 - A0, G_nat = R1 - R0, C = R0 - A0, net_after = A1 - R1; S = sum(G_live - G_nat) / sum(L_v);
B = sum(net_after * T_after - C * T_before) in GiB-months; dCPU = sum of RES minus BASE maintenance CPU;
V(r) = r * B - dCPU for r in {0.1, 0.5, 2, 10} CPU-hours per GiB-month. Clause 1: S < 1% closes NEGATIVE; clause 2:
V(r) <= 0 at every r closes NEGATIVE.

## Cross-check (`code/lzma_bound.py`, not the engine)
Per changed member, conditional LZMA2 sizes (64 MiB window, preset 1): |xz(base || v)| - |xz(base)| for b, L1 and L2
(same path only), and the cost of holding b's member given L1 or L2. Tests whether the conservation bound
(RETENTION_MODEL.md) also holds for an independent coder, and whether the engine leaves natural-base headroom unused.

## Pricing sensitivity (exploratory, labelled)
The same 96 arrivals rerun with `optimize -profile archive` on both lanes (F21_OPT_ARGS, outputs tagged -archive;
`raw/step1/step1-archive.jsonl`, `archive-summary.tsv`, `archive-arrivals.tsv`). Not part of the frozen rule; it asks
whether a storage-weighted planner finds natural-base savings the default (mixed) profile left. Counts of arrivals
with positive gain or net use a 16 KiB floor (twice the per-store allocation noise).
