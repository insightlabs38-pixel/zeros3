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

## Holdout (frozen in HOLDOUT.md before any holdout input was read)
`raw/patch_holdout_bytes.tsv`, receipts `raw/holdout_cold_base.txt`, `raw/holdout_cold_patch.txt`, binary hashes
`raw/holdout_binaries.txt`. Cold pack bytes over 10 holdout stores 54,310,537 -> 52,913,234 (-1,397,303, -2.57%):
jsonB -14.6% / -21.8%, can-json -12.0% / -9.0%, npmB -4.4% / -4.5%, rollup-node -1.6% / -1.0%; binB +10,791 /
+16,404 B (+0.057% / +0.089%), inside the frozen 0.1% limit: accepted. binB's growth is the sampled COVER
dictionary priming 750 records slightly worse than the legacy sample (FINDINGS F15-002).

## Tests
- New `zeros3_f15_cover_test.go`: COVER determinism/budget/shared-segment, a small-object cold pack gets
  a dictionary and reads/verify -deep exactly, the admission rule rejects a one-record batch and admits
  300 small objects. Mutation check: forcing `nativeDictPays` to true fails TestF15NativeDictPays; to false
  fails TestF15NativeDictPays and TestF15ColdDictSmallObjects.
- Targeted: `go test -run 'TestDF23|Dict|Native|Cold|Rebalance|Tier|Recompress|Repack'` PASS (156 s,
  `raw/patch_targeted.txt`); `go vet` clean. Root suite: NOT RUN. Race: NOT RUN (no shared state added;
  the functions run inside one staging call). Fuzz: not added (no parser or format change).

## Missing production gates
Full root suite, review at the live
development head, CPU budget review for very large cold batches (the sample is capped at 4 MiB and the
trial at 32 x 16 KiB, so the extra work per pack is bounded), and a decision on whether hot/warm DEFLATE
pack dictionaries should get the same selection (not measured here).

# F15-X-big-native-dict.patch (research prototype, format change, not a candidate)

- Applies on top of F15-cover-cold-dict.patch over e8e86c5 (checked with `git apply --check` and `git apply` on
  a pristine worktree; the result is byte-identical to the measured tree). Binary sha256 in `raw/big_binary.txt`.
- Change: codec-7 (cold dictionary) records may hold up to 256 KiB - 4 (`nativeDictMaxBytes`, the largest whose
  magic-prefixed copy is still a record under `maxPackedChunkBytes`). `bigNativeDict` runs COVER over a larger
  sample (4,096 records, 64 KiB each, 32 MiB; 2^22 d-mer table) and tries the last 64 KiB, 128 KiB and all of
  it (COVER puts the best segments last) against the incumbent 32 KiB dictionary on whole probed blocks,
  keeping the best net of its two stored copies. 1 MiB was tried first and refused by the record length rule.
- Evidence: `raw/big_bytes.tsv`, `raw/cold_big.txt`: 22 dev + holdout stores, cold pack bytes 131,667,567 ->
  128,190,521 (-3,477,046) against patch v3, none grows, all `verify`; `verify -deep` with the prototype on
  jsonB, npmA, ts-js. An e8e86c5 binary reports every chunk missing on a prototype store
  (`raw/big_oldbinary_verify.txt`): a port needs a store feature flag.
- Tests: `TestF15XBigDictLifecycle` (a cold pack gets a 256 KiB dictionary; after deleting half the objects,
  pruning history, gc and a cold repack, the large-dictionary pack is retired, survivors read exactly, verify
  -deep passes); `go test -run 'TestF15|TestDF23'` PASS (`raw/big_targeted.txt`). Root suite, race, fuzz: NOT RUN.

# F15-dict-window-pool.patch (reader only, no format change)

- Base: e8e86c5; sha256 7b7cceca93bd6d9217e98dff9ee985710d77226ac78fa2c92c21186b3583fc60. Applies alone, on top of
  F15-cover-cold-dict.patch, and on top of both earlier patches (checked with `git apply --check`).
- Change: a decoded LZRC pack dictionary (`packDictValue`, already cached per pack) carries a `sync.Pool` of decode
  windows whose prefix holds the dictionary. `lzrcDecode` writes only past its start, so `decodeBlock` takes a
  window, decodes, copies the block out and returns the window, instead of copying the dictionary into a fresh
  window per block (and allocating one per record). DEFLATE and dictionary-less reads are unchanged.
- Evidence (`raw/decode_timing_pool0.txt`, `verify -deep` CPU, medians of 5 on a shared host): jsonA 0.15 -> 0.12 s,
  npmA 0.57 -> 0.49 (patch v3 store 0.60 -> 0.47), jsonB 0.57 -> 0.45, npmB 0.70 -> 0.64, binA 1.19 -> 1.08,
  esb-elf 2.30 -> 2.29. With the F15-X prototype's 256 KiB dictionaries the gain is larger (npmA 0.80 -> 0.44,
  jsonB 0.72 -> 0.32, `raw/decode_timing_pool.txt`). All stores `verify -deep` with the patched binary.
- Tests (`raw/pool_targeted.txt`): new `TestF15DictWindowPool` (pool path equals the copy path, a damaged block
  is refused and leaves the pooled prefix intact, 8 goroutines decoding one cached dictionary agree) PASS, also
  with `-race`; mutation check: a window pool without the dictionary prefix, or one cleared on return, fails it.
  Targeted `go test -run 'TestDF23|Dict|Native|Cold|Rebalance|Tier|Recompress|Repack|Range'` PASS (266 s).
  Root suite NOT RUN; fuzz not added.
- Missing gates: root suite, review at the live development head, memory review (one pooled window of
  dictionary + 64 KiB per concurrent reader per cached dictionary; the cache holds 64 dictionaries).
