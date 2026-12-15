# DF110: numerical, tensor and model representation

**Baseline** research/next a3312015 (DF108/DF109 integrated). Host 4 vCPU, 15 GiB, Go 1.27.0. Branch research/df110;
DF111 integrates. Oracle: every read (whole and ranges) compared byte for byte with the original file; every store
`verify -deep` clean. Data (`code/fetch.sh`, Hugging Face, inert safetensors/GGUF only, nothing executed or unpickled):
dev pythia-14m fp16 steps 140k-143k (d-pythia), its bf16 RM fine-tune and the fp16+BOOL deduped model (d-pyx),
pythia-70m F16/Q8_0 and an alpaca Q8_0 GGUF (d-gguf); held out SmolLM2-135M bf16 steps 1.68M/1.92M (h-smol) and
Q8_0 base vs instruct GGUFs (h-smolq); 2x20 MB random control (c-rand).

## Cost map: the serving default stored model histories raw (baseline)
On d-pythia the default optimizer applied nothing: 4 versions, 112.8 MB allocated for 112.6 MB logical. Two causes:
1. **compress/flate levels 1-6 store a block outright when their match finder makes no match** (Go 1.27
   `deflateFast`). Float exponent planes and raw float words have skewed symbols and no repeats: an fp16 exponent
   plane is 1.00 at level 6 and 0.70 Huffman-only; raw BF16 0.96 (so raw under the 1/16 rule) and 0.78. The planner
   priced model reps from the same encoder (27.5 of 28.2 MB: "no saving") and packs stored such records raw.
2. **ZN7 (versioned numeric prediction, rANS) was reachable only from the legacy group migrator**; the global
   optimizer (the serving default) never offered it. Legacy `migrate` reached 85.6 MB online on d-pythia.

Probes (`code/probe.py`, `code/entropy.py`, raw/probe; DEFLATE-6, exact transforms): XOR+byte planes vs the previous
step 19.45 MB of 28.1, wrapping-difference planes 18.49 (-5%; held-out -2.2%, where XOR gains nothing over planes);
ZN7 realizes ~16.8 MB per predicted version, better than any plane/XOR/SUB variant, so no new residual op was added.

## Changes (candidate: see STATE)
* **Entropy fallback** (`packEntropyRetry`): a pack record whose level-6 DEFLATE leaves >= 7/8 of it is retried
  Huffman-only (plain DEFLATE: readers unchanged) and the smaller kept; `packPriceLen` prices the same rule.
* **ZN7 as a global option** (`zn7Opt`): model nodes (>= 1 MiB, safetensors/GGUF) get a container over their
  nearest model relatives and one over the key's newest version; priced by a dry encode (plan-cache kind `Z`), read
  model class `rgReplayZN7` (fitted below), applied by `zn7Encode` and proved like every delta.
* **Pre-existing defect fixed**: `keepOpt` parsed every delta record as an XD envelope, so once a store held any ZN7
  record (`zeros3 migrate` writes them by default) every default optimize pass failed with `dcore: invalid windowed
  delta` (raw/defects). ZN7 records are now priced as ZN7.
* **ZN7 ranges**: ranged reads over 256 KiB decoded aligned 4 MiB spans; all non-whole ranges now use the window
  directory (1 MiB: p50 25.8 -> 13.4 ms, CPU 79.5 -> 24.4 ms; 64 KiB, sequential, whole unchanged).
* **Model (kind 8) ranges** (F32 M2/M2c, re-measured): served ranges use `repMDReadModelRange`; base seeks only for
  sparse served reads. F32's half-object cap is dropped: measured cost is 3.3 ms/MiB vs 104 ms whole (raw/model-ranges).

## Results (allocated MB after online maintenance; raw/builds, raw/queue*.log)
| family | baseline (selected) | candidate (selected) | change | compacted | optimize CPU s |
|---|---|---|---|---|---|
| d-pythia 4x28 MB fp16 | 112.8 (none) | 87.6 (3 zn7) | -22.4% | 80.4 (base 113.9) | 6.2 -> 16.9 |
| d-pyx fp16/bf16/fp16+BOOL | 76.9 (1 rep-model) | 65.2 (1 zn7, 2.9 MB) | -15.2% | 65.2 | 4.2 -> 7.7 |
| d-gguf F16, Q8_0, alpaca Q8_0 | 294.9 (none) | 210.3 (1 zn7: Q8_0 from F16 in 23.7 KB) | -28.7% | 210.3 | 22.2 -> 31.1 |
| h-smol 2x269 MB bf16 (held out) | 504.8 (1 rep-model) | 471.3 (1 zn7, 178 MB) | -6.6% | 449.0 (base 504.8) | 17.7 -> 32.0 |
| h-smolq 2x145 MB Q8_0 (held out) | 289.3 (none) | 266.3 (none; entropy only) | -8.0% | 266.3 | 31.7 -> 36.9 |
| c-rand control | 40.4 | 40.4 | 0 | 40.4 | 1.04 -> 1.02 |
Ablations: d-pythia without the fallback 87.5 (ZN7 only), without ZN7 113.9 (no change); h-smolq without the fallback
289.3 (all of its -8% is the fallback: maintenance recodes the packs the corrected prices show compressible); d-gguf
ZN7 alone 218.9. The newest version of a key stays CDC under the default order and is not recompressed online.

## Read cost of the selections (raw/reads1.txt; p50 over all versions incl. the newest CDC one, two interleaved runs)
d-pythia CDC -> ZN7: 4 KiB 0.08 -> 2.0 ms, 64 KiB 0.17 -> 1.7 ms, 1 MiB 1.3 -> 9.5 ms (baseline engine on the same
store 15.9), whole 13.6 -> 110 ms (CPU 39 -> 265 ms). d-gguf: whole 42 -> 200 ms, 1 MiB 1.5 -> 17 ms (baseline engine
41 ms). The `mixed` profile values these below the bytes saved; the `hot` profile prices the same options and
rejects all of them (raw/builds/d-pythia.b6hot.txt), so the choice adapts through the existing read model.
Kind-8 ranges, baseline -> candidate (raw/model-ranges.txt): 4 KiB 103 -> 0.29 ms, 1 MiB 100 -> 6 ms, 10 MiB 104 ->
34 ms, 20 MiB 112-132 -> 69 ms, whole unchanged (~104 ms). Forced kind-8 reps realize no saving online (loose raw
components, F32's known gap); the default no longer selects them on these families.

## Interfaces and compatibility (for DF111)
No persistent format change: Huffman-only records are ordinary DEFLATE (codec byte unchanged; every build decodes
them); ZN7 records are those the legacy migrator writes, behind the existing `zn7`/`zn7iq3s` store features.
Changed: `packPriceLen` and the pack writer for every record kind (DEX/CLR included: prices of skewed, match-free
bytes drop); `OptimizeReport.ZN7` (json `zn7`); plan-cache kind `Z` (exe identity, no producer sum); `rgReplayCost`
gains an entry (persistent read-tab key changes once). Refactor: `Store.authZN7InfoFor`. Private: `rgOpt.zn7`,
`rgGraph.zinfo/zn7St`, `packCompressor.hw/hbuf`, `packNoEntropyRetry` (tests). Generated: Source map
(DF106 `code/tocshift.py`) and `rgProducerSource` regenerated; regenerate both after any merge.
Tests (`zeros3_df110_test.go`): TestDF110EntropyRecords (decode, price = writer, text/random unchanged),
TestDF110ZN7GlobalOption (all versions whole and in ranges through reopen and reclaim, feature fence, idempotent
second pass, NoZN7), TestAuthorityDF110ModelRanges (native authority suite: it needs CDC-held objects to admit kind-8
reps, which the retire-all lane replaces first; boundaries, stored-byte bound, damaged packs).

## Method
`code/build.sh FAM POLICY STAGES ARM` with `code/mkbin.sh` (lab tag `df110lab`, `code/zeros3_df110lab_test.go.txt`
derived from DF108's): PUT, optimize (`o`), legacy migrate (`z`), forced reps (`r`), online maintenance (`g`),
compact (`k`), exact read-back, verify -deep; `TestDF110Read` read classes (`rkN` = N KiB), `TestDF110Opts` option
dump, `TestDF110RepPrice` component pricing. Ablations: `DF110_NOENTROPY=1`, policies `nozn7`, `hot`.
