# F15 state

- Batch: F15 Fundamental compression and redundancy frontier
- State: **closed: LIMITED** (claimed 2026-12-03T09:03:38Z, closed 2026-12-03 ~10:55Z)
- Run token: ac272c7bf869e136d96b0b36f4cd4066
- Lease: released at close (no successor claimed; coordinator assignment: F15 only)
- Audit branch tip at claim: 244ebfc (F14 close: LIMITED)
- Predecessor: F14 closed LIMITED at 244ebfc (terminal close verified on remote)
- Primary source pin: e8e86c5 (DF27 close, newest closed development batch)
- Development state at claim: research/next 8915546 (DF28 active, provisional, not a stable baseline)
- Main at claim: 2ac9caba60cc050a595cefef7b791aa718803c0e (unchanged)
- Launch context: launched alone by the owner's coordinator after F14 closed. Coordinator assignment: F15 only, no successor claim; owner away.

## Next step
None in F15. Report to the coordinator; F16-F18 are not claimed from this batch (handoffs in DECISIONS.md).

## Progress
- 2026-12-03T09:12Z: panel fetched and pinned (code/fetch_panel.py, raw/inputs_manifest.tsv): 13 families, 5,604 objects, 294 MB; dev 8 families, holdout 5 families (frozen, not opened before confirmation). TypeScript and caniuse hashes equal the DF20/F9 pins.

## Decisions made while the owner was away
- Primary baseline e8e86c5 (DF27 close). DF28 heads are provisional.
- yq/grep/sed/busybox are unreachable here (GitHub releases 403, GNU/busybox mirrors refused); a Go ELF family (@esbuild/linux-x64) and a Rust .node family (rollup, holdout) come from the npm registry instead.
- Patch v1 changed which cold packs get a dictionary (small-record packs now can), so TestDF23NativeDamage's helper picked a manifest pack; the helper now picks the pack with multi-block LZRC records (assertions unchanged).
- Prime harness: dictionaries above 32 KiB are decoded with the codec-7 stream semantics but without the 32 KiB reader limit; such modes are labelled format-changing.
- External controls installed in a scratch venv from PyPI: zstandard 0.23.0, brotli 1.1.0, pyppmd 1.1.1 (outside engine runtime).
- 2026-12-03T09:20Z: RECONCILIATION.md written. Engine baselines via production cold path (tier policy cold + tier rebalance -apply) for 8 dev families, receipts raw/cold2.txt. The DF25/F9 cold method (repack -recompress -record-blocks 64) leaves small-record packs DEFLATE (selectReblockable), so it is not used for small-object families.
- 2026-12-03T09:22Z: prime screen (code/zeros3_f15_prime_test.go, raw/prime.jsonl) reproduces the engine's pack-dictionary path within 4 bytes; COVER-selected 32 KiB dictionary cuts jsonA cold payload 698,570 -> 403,972 (-42%) and npmA 3,493,212 -> 3,151,609 (-9.8%), reader-compatible. Dictionaries >32 KiB run with a harness-only decode path (format change, labelled).
- 2026-12-03T09:41Z: screen rerun with distinct CDC chunks (raw/prime.jsonl; v1 without dedup kept as prime_v1_nodedup.jsonl). Patch v1 (COVER over 256 sampled records of any size) on the real binary: jsonA cold pack 756,270 -> 460,574, npmA 3,440,856 -> 3,185,177, bert +22,021 (dictionary does not pay for its two copies). Patch v2 adds a trial admission rule; dev real-binary rerun in progress. Holdout freeze written (HOLDOUT.md) before any holdout input was opened.
- 2026-12-03T09:41Z: CLIB (collection phrase library) standalone codec written (code/zeros3_f15_clib_test.go): jsonA smoke test 1 MiB in-sample library, records+library 333,662 B, fresh-process decode exact, 96/96 damaged copies refused.
- 2026-12-03T09:54Z: patch v3 (COVER selection + per-block-start trial admission) in patches/F15-cover-cold-dict.patch: dev real binary -1,290,690 cold pack bytes over 16 stores, no store grows, all verify; base binary reads patched stores (verify -deep). Targeted tests PASS; new tests mutation-checked. CLIB dev battery running.
- 2026-12-03T09:56Z: CLIB dev battery (raw/clib.jsonl): a library trained on other objects of the collection does not beat a pack's own 32 KiB COVER dictionary once charged (npmA q1->q4 1 MiB 858,877 vs self 573,416; even->odd 1,462,767 vs 1,539,424); a large library trained on the pack's own records (in-sample, write-time) does (npmA 1 MiB 2,282,961 vs 32 KiB 2,940,938). Metadata measured: npmA journal 915,073 B raw JSON (xz 204,816), manifests 733,962 B stored DEFLATE per record (LZRC + COVER 32 KiB 241,021).
- 2026-12-03T10:05Z: holdout candidate 1 (patch v3, frozen): cold pack bytes 54,310,537 -> 52,913,234 (-2.57%) over 10 holdout stores, all verify; binB grows +10,791 / +16,404 B (+0.057% / +0.089%, inside the frozen 0.1% limit): accepted. Cause of binB growth: the patch's sampled COVER dictionary primes 750 records slightly worse than the legacy dictionary (raw/patch_holdout_bytes.tsv).
- 2026-12-03T10:12Z: holdout candidate 2 (out-of-sample library) rejected on all three collections; candidate 3 (pack-scope 1 MiB vs 32 KiB, one copy) accepted on all five families (-3.9% to -47.6%); every holdout configuration decoded exactly in a fresh process, 96/96 damaged copies refused (raw/clib_holdout.jsonl). Solid 1 MiB groups and binB diagnosis in raw/prime_holdout.jsonl (post-holdout, disclosed).
- 2026-12-03T10:15Z: in-place anchor library refuted on dev (raw/prime_anchor.jsonl); PPMd6 primed estimate (code/controls_ppmd.py, raw/ppmd_prime.jsonl): npmA -13% vs LZRC at 32 KiB, equal at 1 MiB, JSON loses. Journal check: `namespace-checkpoint -pages` adds a 208,315 B V4 checkpoint and leaves the 915,073 B journal in place (npmA).
- 2026-12-03T10:20Z: engine prototype `big` (format change, not a candidate): codec-7 dictionaries up to 256 KiB - 4 (the record limit), size chosen by trial from COVER suffixes. A 1 MiB dictionary needs the record limit lifted (maxPackedChunkBytes fixed buffers) or a multi-record dictionary.
- 2026-12-03T10:30Z: prototype stores fully decoded (`verify -deep`) 1.08-1.65x the CPU of the 32 KiB stores; cause: decodeBlock copies the dictionary into a fresh window per block. A window pool keeping the dictionary prefix (lzrcDecode writes only past it) brings the prototype to 0.9-1.05x of the 32 KiB stores (raw/decode_timing_pool.txt) and cuts current-format decode CPU too (raw/decode_timing_pool0.txt). Reader-only patch F15-dict-window-pool.patch over e8e86c5 with TestF15DictWindowPool (race and mutation checked) and the targeted suite PASS (F15-012).
- 2026-12-03T10:50Z: external controls finished (raw/controls.jsonl, 126 rows); headroom.tsv regenerated. README, REPRODUCE, patches/MANIFEST.tsv written. Close: LIMITED (root suite NOT RUN; 1 MiB dictionary only as a research codec; metadata coding measured, not prototyped; PPM estimate only).

## Close
- Verdict: LIMITED. Source e8e86c5. Branch audit/df-f7-f14, this directory only; research/next and main not written.
- Tests: patch v3 targeted suite PASS, unit + mutation PASS; window pool targeted suite PASS, unit PASS incl. -race, mutation PASS; prototype TestF15|TestDF23 PASS incl. lifecycle; root suite NOT RUN; race NOT RUN beyond TestF15DictWindowPool; fuzz NOT RUN (not added).
- Findings: no CRITICAL or HIGH; MEDIUM F15-001 (patch ready), F15-005; LOW F15-002, F15-006, F15-011, F15-012 (patch ready).
