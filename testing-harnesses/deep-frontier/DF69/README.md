# DF69 · Journal parsing and replay

**Baseline:** `research/next` 12935983 (DF67_DF68_INTEGRATED). **Final engine:** `zeros3.go` sha256 fa26f222…
No journal format, frame validation, checkpoint/prefix proof, durable ordering or error text change. Replay-side decode/apply only.

## Cost map (40k-PUT store, 44k frames, 6.8 MB compact journal; pprof, no PMU)
Open ≈ 55 ms: journal scan+apply ≈ 45 ms (82%), pack/locator inventory ≈ 14% (out of scope).
Inside replay: frame read + CRC ≈ 5%; compact PUT decode 22%; JSON DELETE v2 decode 12%; namespace find/set 19%; GC ≈ 15%.
Avoidable work found: 8.4 allocations/frame, of which a predecessor digest hex-encoded by the decoder and decoded again by `histPrepare`, payload structs moved to the heap by the `json.Unmarshal` fallback, an uninterned bucket and content type per compact root, each UUID formatted to a heap slice then copied to a string, `nsKey` built two or three times per frame, and a whole `storeFormat` copy under its lock per compact PUT.
Necessary: CRC per frame, the retained strings and entries themselves, the checkpoint journal-prefix SHA-256 (≈3.6 ms, already overlapped with body verification).

## Changes (zeros3.go, sections 6 and 7)
- `decodeJournalBinPutTo`: compact PUT decode into caller storage; the archived digest stays raw; bucket and content type interned through the replay `strIntern`; `nsKey(bucket,key)` built in one allocation with `Key` as its suffix. `decodeJournalBinPut` keeps its contract (wrapper).
- `readJournalBinRoot`: UUID text formatted on the stack; UUID and MD5 ETag share one allocation; redundant-version check compares raw bytes (same order of checks and errors).
- `applyRecord` PUT v2 / DELETE v2: payloads by value (`decodePutV2JSON`, `decodeDeleteV2JSON`), one namespace key per frame (`objApplyCK`, `histPrepareCK`), `compactPutAllowedNow` instead of `formatSnapshot()`.
- JSON fast path: `version_id` equal to `manifest_uuid` reuses the string; `archived_at` quoted in a stack buffer.
- Generated: source map and `rgProducerSource` regenerated; producer sums unchanged.

## Evidence (raw/ab-final.txt, 6 interleaved rounds, medians, same host; raw/retained.txt)
| store / mode | time base→final | B/op | allocs/op |
|---|---|---|---|
| compact 40k, full replay open | 62.8 → 53.1 ms (0.845) | 30.3 → 20.8 MB | 368.6k → 156.6k |
| compact + V4 checkpoint, 2k suffix | 27.5 → 25.4 ms (0.924) | 14.2 → 13.4 MB | 34.6k → 16.8k |
| legacy JSON journal 40k | 82.4 → 80.7 ms (0.980) | 32.2 → 24.3 MB | 368.6k → 276.6k |
| replay only (scan+apply), compact / JSON | 0.816 / 0.921 | | |
Retained heap after open: compact 15.92 → 15.26 MB, 208k → 132k objects (less GC scan for the store lifetime). An earlier independent batch (raw/ab-open-replay.txt, step 3) agrees.

## Qualification (final binary)
- Focused families (journal, replay, checkpoint, FB01/FB10, compact, history, prune, version, recover, reopen, namespace, shared, consolidation, crash, delete, restore, DF45 producer identity, DF69): 456 run, 426 pass, 30 env-gated skips, 0 fail (raw/qual-focused.txt).
- New `zeros3_df69_test.go`: compact decode vs the public decoder on random payloads and 8 damaged/truncated/extended variants of each (error text equal); JSON by-value decoders vs fast-then-encoding/json; live namespace vs replay for both journal encodings, with and without checkpoint. A separator mutation is caught by all three.
- Fuzz 60 s each: `FuzzDF69BinPutDecode`, `FuzzFB10JournalBinPut` (raw/fuzz.txt). `-race` on DF69/journal/replay/shared/FB10: pass (raw/race.txt).
- gofmt, vet, source/test map check, standalone `CGO_ENABLED=0` linux/amd64 and arm64 (darwin/windows fail identically on the baseline).
- Q60-1 (`TestP3_RepackCrashPointsWithPipelinedStaging` heap fault) aborted the first focused run. Same-batch quiet comparison at GOGC=5: base 18/30, final 17/30 non-pass; default GOGC 0/12 vs 1/12. Controls on final: mmap rows disabled 6/10, `GOEXPERIMENT=nogreenteagc` 7/12, so neither the locator mapping nor the new GC is the cause (raw/q60-1.txt). Pre-existing, not worsened, not repaired.
- Not run (per protocol): root-qualify, authority lanes; `validate.sh fast` runs once at integration.

## Book (Bakhvalov)
§8.3 (temporary allocations first, amortise small allocations into one block): digest round trip, payload escapes, UUID+ETag co-allocation, single `nsKey`. §8.0 small-size buffers: stack UUID/timestamp formatting. §2.1/2.4 noise: interleaved alternating A/B, repeated batches; no PMU (no `cpu` event source, no perf).

## Reproduce
`ZEROS3_DF69_STORE=dir ZEROS3_DF69_N=40000 go test -run TestDF69Build .` (add `ZEROS3_JOURNAL_COMPACT=off` for JSON), `zeros3 namespace-checkpoint -store dir` for a checkpoint, then `code/ab.sh base.test cand.test 6 'DF69(Open|Replay)$' 15x dir...`.
