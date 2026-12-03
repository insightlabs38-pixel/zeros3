# F15-cover-cold-dict.patch

- Base: e8e86c5 (DF27 close). `git apply --check` and `git apply` verified on a pristine detached worktree;
  not rebased onto research/next (DF28 was provisional at claim). Not integrated anywhere.
- Scope: cold (LZRC, codec 6/7) pack dictionaries only. `stageNativeDict` now
  1. samples up to 256 records spread over the batch, of any size (the old sample skipped records of 4 KiB
     or less, though every cold record is primed with the dictionary), keeping those whose first 8 KiB
     DEFLATE compresses, at most 64 KiB (the middle) of each and 4 MiB in all (`nativeDictSample`);
  2. selects the 32 KiB dictionary by COVER (`coverPackDict`: Liao, Petri, Moffat, Wirth, "Effective
     construction of relative Lempel-Ziv dictionaries", WWW 2016; the method of zstd's dictBuilder/cover.c,
     reimplemented: k=1024, d=8, 2^20-entry d-mer table, distinct-record frequencies, best segment per epoch,
     chosen d-mers zeroed, up to four passes, best segments placed nearest the data) instead of four
     128-byte samples per record;
  3. admits the dictionary only when a trial pays for its two stored copies (`nativeDictPays`: first 16 KiB
     of up to 32 records halfway between sampled ones, coded with and without it; mean saving per probed
     block start times the batch's 64 KiB block count must exceed twice the dictionary's stored stream).
- Format: unchanged. Dictionaries stay codec 7, at most 32 KiB, stored twice; a base (e8e86c5) binary
  reads and `verify -deep`s stores written by the patched binary (jsonA, npmA x2, ts-js, esb-elf checked).
  DEFLATE (hot/warm) pack dictionaries (`stagePackDict`, `trainPackDict`) are untouched.
- Behavior change: a cold pack of small records (all under 4 KiB, such as manifests) can now get a
  dictionary. `TestDF23NativeDamage`'s helper assumed only the data pack had one; it now picks the pack
  with multi-block LZRC records (assertions unchanged).

## Evidence (dev panel, production cold path `tier policy ... cold` + `tier rebalance -apply`)
`raw/patch_dev_bytes.tsv`, receipts `raw/cold_base_timed.txt`, `raw/cold_patch.txt`. Cold pack bytes, base -> patch:
jsonA 756,270 -> 460,574 (-39.1%); npmA cdc 3,440,856 -> 3,185,177 (-7.4%), def-archive 2,679,023 ->
2,461,296 (-8.1%); ts-js cdc -76,827, def-archive -16,133; esb-elf cdc -57,867, def-archive -30,465;
binA -22,300; bert, rnd, tgz unchanged (no dictionary either way). Total over 16 stores 92,048,407 ->
90,757,717 (-1,290,690). Every store verifies. Rebalance wall time (single runs, other jobs sharing 4
cores, noisy): +7% to +38% over base per store (jsonA 0.47 -> 0.66 s, esb-elf cdc 4.57 -> 5.96 s; the COVER pass and the trial encodes).
Version 1 without the admission rule regressed bert by +22,021 bytes (`raw/cold3_cover_noadmit.txt`); a
per-byte trial (v2, `raw/cold_patch_v2_bytetrial.txt`) still admitted it, because priming pays mostly at
block starts; v3 (this patch) scales per block start and leaves bert unchanged.

## Tests
- New `zeros3_f15_cover_test.go`: COVER determinism/budget/shared-segment, a small-object cold pack gets
  a dictionary and reads/verify -deep exactly, the admission rule rejects a one-record batch and admits
  300 small objects. Mutation check: forcing `nativeDictPays` to true fails TestF15NativeDictPays; to false
  fails TestF15NativeDictPays and TestF15ColdDictSmallObjects.
- Targeted: `go test -run 'TestDF23|Dict|Native|Cold|Rebalance|Tier|Recompress|Repack'` PASS (156 s,
  `raw/patch_targeted.txt`); `go vet` clean. Root suite: NOT RUN. Race: NOT RUN (no shared state added;
  the functions run inside one staging call). Fuzz: not added (no parser or format change).

## Missing production gates
Holdout confirmation (see HOLDOUT.md and the README result), full root suite, review at the live
development head, CPU budget review for very large cold batches (the sample is capped at 4 MiB and the
trial at 32 x 16 KiB, so the extra work per pack is bounded), and a decision on whether hot/warm DEFLATE
pack dictionaries should get the same selection (not measured here).
