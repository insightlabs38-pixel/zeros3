# F44: Persistent LLM KV cache storage and reuse

## Verdict

ZeroS3 can already store and reuse exact LLM attention KV caches. Every read-back is byte-exact, a crash
mid-repack recovers, and corruption fails closed. Its default CDC dedup also reaches the ideal radix-cache
prefix sharing (0.96-0.98x of the lineage ideal on held-out models), but only when the cache is stored
token-major or in token blocks.

Three limits are not about storage codecs:
- **Identity.** In bf16/fp16 the same token prefix does not give the same KV bytes across runtime geometry:
  threads, batch, prompt length, chunked prefill, or decode vs prefill. A token-chain key alone (the vLLM and
  LMCache style) therefore maps different bytes to one key. The key must also carry the model, dtype and compute
  geometry.
- **Isolation.** ZeroS3 has one credential per server and a store-wide CAS and `/v2/negotiate`. A second writer
  learns which of its chunks already exist, which reveals another writer's shared prefix. Each trust domain needs
  its own store.
- **Eviction.** A DELETE keeps the version as history, so eviction reclaims nothing until history is pruned and GC
  and repack run.

The prototype pack codec 8 is a byte-plane shuffle in front of DEFLATE. It cuts packed bytes by 5.5-6.3% on 8 of
10 held-out sets, at 0.87-0.97x the read speed of DEFLATE. It does nothing on token-major fp16, and only 2.4% on
16-token fp16 blocks. Adopt it at most as an opt-in repack/archive feature.

AuthorityOptimize (ZN7 and deltas) shrinks layer-major caches by 17-27% but reads them 3-7x slower. It does
nothing useful on token-major or blocked caches, so keep it off a hot KV path.

On CPU, loading a stored cache beats recomputing it over any link faster than 12-48 MB/s on the held-out models
(measured prefill, simulated link). A labelled GPU model moves that breakeven to 0.9-5 GB/s. There the codec's decode speed, not its
ratio, decides, so raw storage is the right default.

Labels used throughout:
- **measured:** this container, CPU, 4 cores, warm page cache.
- **simulated:** link arithmetic on measured inputs.
- **modelled:** assumed GPU constants.

Work done after the freeze commit is marked *post-freeze*.

## Pin and scope

- **Engine:** research/next `748c359bb`, which carries DF112_COMPLETE, DF113_COMPLETE and DF112_DF113_INTEGRATED.
  Its tested tree `871b634a3` passed `validate.sh` fast and authority (receipt DF113/raw/qualification.txt).
- **Audit branch:** `audit/f44-persistent-llm-kv-cache-storage` from `71678f1da`; claim `2ccb52c85`; freeze `5290f9463`.
- **Engine worktree:** pin plus `patches/planes-codec8.patch`, reproduced byte-for-byte by `code/apply_planes.py`.
  It was never committed to an engine branch.
- **Lab code:** `code/zeros3_f44lab_test.go.txt` and `code/zeros3_f44planes_test.go.txt`, built with `-tags f44lab`.
  Only focused tests were run: no `validate.sh`, campaigns or broad race runs.
- **Models:** local inert safetensors only, `trust_remote_code` off, no pickle, SHA256SUMS kept locally.
  - dev: EleutherAI/pythia-70m fp32 (MHA) and HuggingFaceTB/SmolLM2-135M bf16 (GQA 9q/3kv).
  - held-out: Qwen/Qwen2.5-0.5B bf16 (GQA 14q/2kv) and EleutherAI/pythia-160m fp16.
- **Runtime:** torch 2.15 CPU, transformers 5.27.1, sdpa, 4 threads.
- **Prompts:** public local text only, no private conversations or user caches.
  - dev, seed 4401: Python stdlib docstrings and repo markdown.
  - held-out, seed 4402: Go stdlib `doc.go` comments and `/usr/share/common-licenses`.
- **Workload:** 30 requests in each model's workload:
  - shared system prompt with 5 queries
  - 5-turn conversation
  - RAG with a shared template
  - 4-way fork
  - truncation windows
  - disjoint prompts
  - 2 decode traces of 64 generated tokens

## Selected paths and cost map

The engine paths a KV object takes, from `zeros3.go` at the pin:

| Stage | Path | What it costs a KV payload |
|---|---|---|
| PUT | CDC v1 (`findCDCBoundary`, 16/64/256 KiB), direct pack ingest | Chunks hashed; packs written **raw** (`directPackCompress=false`). |
| Dedup | store-wide CAS, `/v2/negotiate` | Identical byte runs ≥ a chunk are shared, wherever they sit in an object. |
| Maintenance | `maintainOnline` → raw-pack recompression | Recompresses only when sampled gain + dead bytes ≥ `archiveMinBenefit` 0.25, so outcomes are per pack and layout dependent (H3). |
| Repack | `repackStore` with `-compression auto -recompress` | DEFLATE-6 per 64 KiB record, Huffman-only retry, raw unless 1/16 saved. |
| Optimize | `AuthorityOptimize` (mixed/archive) | ZN7 model containers for same-named tensors, deltas; plans whole objects. |
| Delete | `DeleteObject` | Keeps a historical root; nothing is reclaimable until `pruneHistoryStore`, `gcCollect`, repack. |
| Read | pack record decode, range reads | One stream here: raw 0.6-2.0 GB/s, DEFLATE 0.25-0.73 GB/s (held-out medians). |

## Part A: what real KV caches look like (measured)

**Geometry.** Bytes per token = 2·L·kvH·D·width:

| Model | Layers | KV heads × dim | Dtype | Bytes per token |
|---|---|---|---|---|
| pythia-70m | 6 | 8×64 | fp32 | 24,576 |
| SmolLM2 | 30 | 3×64 | bf16 | 23,040 |
| Qwen2.5-0.5B | 24 | 2×64 | bf16 | 12,288 |
| pythia-160m | 12 | 12×64 | fp16 | 36,864 |

Safetensors header overhead is 0.01-0.16%. Raw files: `raw/*/analyze-*.txt`.

**Entropy.** For bf16 the low (mantissa) byte is near-random at 7.9 bits, while the high (sign and exponent) byte
carries only 2.9-3.0 bits, so the gain is in splitting the planes. DEFLATE-6 alone gets 0.78-0.80. A byte shuffle gets 0.68-0.70, and zstd-19 on a shuffle 0.65-0.67.
fp16 is harder (its high byte carries 5.6-5.9 bits): 0.86-0.88 raw and 0.73-0.82 shuffled. Two predictors were worse than the
shuffle alone:
- XOR against the previous token, which is CacheGen's token-locality idea in an exact form.
- XOR against the previous layer.

For the standalone 64 KiB record estimate (`code/chunkshuf.py`), the engine's rule against the same rule after a
stride-2 or stride-4 plane shuffle:

| Model | Engine rule | Best shuffle |
|---|---|---|
| pythia-70m fp32 | 0.861 | 0.781 |
| SmolLM2 bf16 | 0.790 | 0.715 |
| Qwen2.5-0.5B bf16 | 0.796 | 0.721 |
| pythia-160m fp16 | 0.883 | 0.790 |

**Prefix duplication.** Held-out lineage sharing is 25-27% of tokens; a full prefix trie gives 29-30%
(`raw/held/ideal.txt`). Text prefix is not token prefix: re-tokenizing the joined text differs from the
concatenated segment ids in 10 of 30 Qwen requests and 8 of 30 pythia requests (`raw/held/gen-*.txt`).

**Determinism.** Probes are in `raw/*/det-*.txt` and the capture logs. A repeated identical prefill is always
bit-identical. Everything else can change bytes:
- **Qwen bf16:** prefix rows from a longer prompt differ from a shorter prompt's in 28 of 29 length pairs (42-47 of
  48 tensors). Thread count, batch-of-2, incremental vs full, and decode vs prefill all change 46-47 tensors.
- **pythia-160m fp16:** full prefill is length-stable, but chunked prefill (16/64/128) diverges at P=512 (22 of 24
  tensors). Batch-of-2, incremental and decode also change 22 tensors.
- **Continuing from a reused prefix:** this gave different greedy tokens from a fresh full prefill in 3 of 20 Qwen
  and 1 of 20 pythia requests, and different logits bytes in 13 and 4.

Reusing a cache is exact for the stored bytes. It is not equivalent to recompute.

## Part B: exact representations (measured)

Stored-subject layouts (`code/layouts.py`), all exactly invertible to the captured tensors:
- `hf`: one layer-major safetensors object per request.
- `tok`: one token-major `[T,L,2,kvH,D]` object per request.
- `c256`: LMCache-style 256-token objects, keyed by a SHA-256 token chain.
- `b16`: vLLM-style 16-token blocks.

Each layout comes in two variants:
- `reuse`: the stored prefix plus a new suffix, the bytes a cache-reusing server produces.
- `indep`: every request fully re-prefilled.

**Allocation against the ideal.** Final allocation after the default PUT and maintenance, as a multiple of the
lineage ideal:

| Model | hf-reuse | tok-reuse | c256-reuse | b16-reuse |
|---|---|---|---|---|
| pythia-70m (dev) | 1.065 | 0.996 | 0.994 | 0.999 |
| Qwen2.5-0.5B | 1.075 | 0.971 | 0.975 | 0.963 |
| pythia-160m | 1.192 | 0.963 | 0.979 | 0.966 |

Layer-major objects interleave each layer's prefix rows with that request's suffix rows. CDC therefore only shares
the long runs, and the default loses 7-19%. Token-major objects put the whole shared prefix first, so CDC finds it.
Fixed token blocks dedup by key before the store sees them.

**Representations and reads.** Stored pack bytes and median whole-object read speed (3 reps, interleaved, first
arm repeated as A/A, every read checked by SHA-256, `raw/held/store-*.txt`):

| Set | Default (raw) | + repack DEFLATE | + planes codec 8 | Planes vs DEFLATE: bytes / read |
|---|---|---|---|---|
| Qwen hf-reuse | 277 MB, 721 MB/s | 263 MB, 641 MB/s | 247 MB, 621 MB/s | 0.940 / 0.97 |
| Qwen tok-reuse | 250 MB, 1790 MB/s | 202 MB, 665 MB/s | 191 MB, 602 MB/s | 0.945 / 0.91 |
| Qwen c256-reuse | 251 MB, 606 MB/s | 207 MB, 272 MB/s | 194 MB, 250 MB/s | 0.941 / 0.92 |
| Qwen b16-reuse | 248 MB, 943 MB/s | 200 MB, 288 MB/s | 188 MB, 251 MB/s | 0.940 / 0.87 |
| Qwen c256-indep | 250 MB, 584 MB/s | 207 MB, 273 MB/s | 195 MB, 245 MB/s | 0.941 / 0.90 |
| p160 hf-reuse | 928 MB, 934 MB/s | 884 MB, 729 MB/s | 828 MB, 664 MB/s | 0.937 / 0.91 |
| p160 tok-reuse | 749 MB, 1916 MB/s | 749 MB, 1987 MB/s | 749 MB, 1960 MB/s | 1.000 / 0.99 |
| p160 c256-reuse | 765 MB, 1416 MB/s | 699 MB, 545 MB/s | 657 MB, 508 MB/s | 0.941 / 0.93 |
| p160 b16-reuse | 754 MB, 864 MB/s | 734 MB, 502 MB/s | 716 MB, 383 MB/s | 0.976 / 0.76 |
| p160 c256-indep | 769 MB, 1332 MB/s | 703 MB, 559 MB/s | 662 MB, 512 MB/s | 0.941 / 0.92 |

A/A spread on the first arm was 1-25% (worst: p160 tok-reuse at 1500-2016 MB/s). The repack arms also changed
the pack layout, so read differences under 10% are within noise here. The 4 KiB interior read is 59-426 µs in the default arm and
97-451 µs after repack.

Token-major fp16 records do not pass the engine's 1/16 rule with DEFLATE or with planes: per 64 KiB record they
mix all layers. Layer-major and 256-token objects of the same model compress.

**AuthorityOptimize** (`opt` arm):
- **hf (layer-major):** applied ZN7 and deltas, cutting allocation by 23% on Qwen (277→214 MB) and 27% on pythia
  (933→680 MB). Whole reads ran at 0.35x and 0.19x of default.
- **tok:** applied nothing on held-out.
- **Dev:** on tok it saved about 5% at 0.05-0.06x read speed. On `b16` (1517 objects) it applied nothing yet left allocation
  17.5% higher (591→695 MB): *post-freeze*, all of it is the optimizer's disposable `plan-cache/` directory (104 MB in 11,339 files,
  budget 256 MiB), not data; pack bytes were identical to the default arm (`raw/post/b16-opt-diag.txt`).

**Native prototype: pack codec 8 (`packCodecPlanes`).** This is a one-file engine patch,
`patches/planes-codec8.patch`, 260 lines. On a record that DEFLATE leaves above 3/4 of its size, the compressor
also tries a stride-4 and a stride-2 byte-plane shuffle. An order-0 entropy screen runs first, then DEFLATE-6, with
a Huffman-only retry. The compressor keeps a shuffle only if it beats the incumbent and saves at least 1/16.

The record header stores the stride. Decode inflates exactly, de-interleaves, and the pack's existing SHA-256 is
checked over the logical bytes. Any store holding a codec 8 record records format feature `packplanes`, so a build
without it refuses to open the store. Selected-path evidence: codec counts per arm come from the store's own pack
index (`records=map[...]` in the build rows).

Focused tests (`TestF44Planes*`, on dev and both held-out fixtures, `raw/held/planes-*.txt`) all pass:
- **Round trip:** exact.
- **On/off store:** feature recorded only when codec 8 is used, and `verify -deep` is clean.
- **Corruption:** a flipped payload byte or bad width byte gives a read error and a verify issue, never wrong bytes.
- **SIGKILL:** before pack publish and after rename, then reopen. Reads are exact, verify is clean, and codec 8
  records survive.
- **Older build:** the pinned binary exits 1 with `requires the "packplanes" feature`.

## Part C: identity, isolation, lifecycle, economics

**Eligibility key.** A stored cache may be reused only when all of these match. Each item is backed by a
measurement above or by the references:
1. Model weights revision (content hash, not name).
2. Tokenizer hash and the exact **token-id chain**, never the text. Text prefix ≠ token prefix in 18 of 60
   held-out requests.
3. Position base and RoPE parameters (offset of the first stored token).
4. Adapter or LoRA identity.
5. Stored dtype and the model's compute dtype.
6. Attention implementation, torch/transformers versions, thread count, batch shape, prefill chunk size, and
   prefill vs decode origin. All of these changed bytes for the same tokens in bf16/fp16.
7. Layout and version of the stored object.
8. Tenant or namespace salt.

vLLM's block hash (parent, tokens, LoRA, multimodal and salt extras) and LMCache's key (model name, rank, chunk
hash) omit items 1, 5 and 6. SGLang's radix tree keys tokens only and stays in one process.

Without those fields the same key holds different bytes: chunk-keyed layouts of fully re-prefilled requests had
key conflicts on every model (`raw/held/layouts-*.txt`):

| Model | c256 conflicts | b16 conflicts |
|---|---|---|
| Qwen | 5 | 170 |
| pythia-160m | 1 | 24 |
| SmolLM2 (dev) | 11 | 261 |
| pythia-70m fp32 (dev) | 3 | 64 |

Even `reuse` Qwen had 1 and 15, where two lineages computed the same tokens independently. A conflict does not
corrupt anything; first writer wins. But a reader gets bytes that its own runtime would not have produced. Those
bytes are byte-exact as stored, and continuing from them changed greedy tokens in 3 of 20 Qwen requests.

**Isolation.** `TestF44Lifecycle` oracle, measured: a second writer asked the store which of its own chunks
already existed after a first writer stored a shared system prompt.

| Model | Chunks present (shared store) | Chunks present (separate store) |
|---|---|---|
| Qwen | 103/119-126 | 0 |
| pythia-160m | 287/328-348 | 0 |

ZeroS3 has a single credential per server, so there is no in-store namespace that hides this. A salt in the
object key does not help, because dedup is by content. Advice: one store, or one server, per trust domain. Share
across a domain only what may be shared.

**Lifecycle.** Measured on `tok-reuse` lineages of 6 objects:
- Lineage allocation 22.4 MB for 47.1 MB logical (Qwen), and 64.4 MB for 138.2 MB (pythia).
- Evicting the ancestors reclaimed only 20-49 KB, because the newest turn holds the whole prefix. The newest
  object still read exactly.
- Evicting everything and running the history prune left allocation within 0.15 MB of the surviving
  system-prompt object.
- Without the prune (dev, `F44_NOPRUNE`), eviction reclaimed **0 bytes**, with 4-5 historical roots left.

**Economics.** Measured prefill, simulated link (`raw/*/econ-*.txt`):

| Model | Prefill (ms per token, 4 CPU cores) | Load beats recompute above (P=1024, RTT 1-50 ms) |
|---|---|---|
| pythia-70m (dev) | 0.35 | 82-120 MB/s |
| SmolLM2 (dev) | 0.45 | 62-84 MB/s |
| Qwen2.5-0.5B | 1.05 | 12-13 MB/s |
| pythia-160m | 0.91 | 42-48 MB/s |

The fit's maximum relative error is 0.23-0.59; the first request carries warm-up. At P=1024 over a 10 Gbit link,
loading is 8-57x faster than recompute on CPU (1.5-10x at 1 Gbit). Planes and DEFLATE lower the breakeven by 13-25%
at low bandwidth but cap load speed at the decode rate (0.25-0.66 GB/s). At 10 Gbit and above, raw loads
2-3x faster than compressed.

GPU, *modelled* (2·params/(989 TFLOP/s · 0.4), attention ignored):

| Model | Breakeven |
|---|---|
| 8B GQA | 3.2 GB/s |
| 70B GQA | 0.93 GB/s |
| Qwen2.5-0.5B | 5.0 GB/s |

At those rates a single CPU DEFLATE stream (0.25-0.73 GB/s) loses to recompute. Store KV raw, or decode in
parallel or on the GPU.

## Hypotheses (frozen in `FROZEN.md`, scored on held-out)

| # | Hypothesis | Qwen2.5-0.5B | pythia-160m |
|---|---|---|---|
| H1 | tok/c256 ≤ 1.05x ideal, hf ≥ 1.05x | PASS (0.97/0.98; 1.08) | PASS (0.96/0.98; 1.19) |
| H2 | bf16/fp16 indep gives key conflicts, and full-prefill prefix rows differ by length | PASS (5/170; 28 of 29 pairs) | PARTIAL: conflicts 1/24, but full prefill length-stable (chunked prefill differs) |
| H3 | default leaves ≥95% of KV records raw | FAIL (hf 20%, c256 81% raw; tok/b16 100%) | FAIL (hf 37% raw; others 100%) |
| H4 | planes ≤ 0.95x DEFLATE bytes, ≥ 0.70x read | PASS on 5/5 sets | FAIL on 2/5 (tok 1.000, b16 0.976); 3/5 pass |
| H5 | opt whole read < 0.5x default where applied | PASS (0.35) | PASS (0.19) |
| H6 | token-chain key insufficient | PASS (threads, batch, decode) | PASS (batch, chunked, decode) |
| H7 | breakeven within 2x of bytes-per-token/prefill ratio | PASS (11.7-12.9 vs 11.7 MB/s) | PASS (42-48 vs 40.5 MB/s) |
| H8 | every read-back byte-identical, verify -deep clean | PASS | PASS |

## Negatives

- **Default compression.** It neither reliably leaves KV raw nor reliably compresses it. Maintenance's sampled
  per-pack decision depends on layout (H3 fails).
- **ZN7/delta optimize.** It is a poor fit for caches: slow reads everywhere, and its disposable plan cache
  (up to 256 MiB per store) showed up as +17.5% allocation on dev `b16` with nothing applied. The held-out `opt`
  allocation figures include that cache too.
- **Exact XOR predictors.** Token-to-token (CacheGen's locality, made exact) and layer-to-layer XOR both did worse
  than a plain byte shuffle.
- **Token-major fp16.** Neither DEFLATE nor planes saves the 1/16 per record.
- **Text-keyed reuse.** It is wrong for 30% of requests here.

## Tradeoffs and adoption advice

1. **Layout (adopt).** Store KV caches token-major, or as token-block objects keyed by a full eligibility key with
   a manifest per request. That gets the radix-tree ideal from plain CDC, keeps raw reads at 0.9-1.9 GB/s, and makes
   a prefix read a contiguous range. Avoid per-request layer-major files (7-19% lost).
2. **Identity (adopt, outside the engine).** Write the eligibility key above into the object key or metadata, and
   refuse reuse on any mismatch. Treat stored KV as exact-for-its-producer, not as recompute-equivalent.
3. **Isolation (adopt).** Use one store per trust domain. Nothing inside one ZeroS3 server separates writers.
4. **Eviction (adopt).** An evicting cache must run history prune (`KeepLast 0`) before GC and repack, or nothing is
   freed.
5. **Compression.**
   - Keep KV raw on the hot path, which is the default for token-major and blocked layouts.
   - Use `repack -recompress` for cold tiers, where it saves 0-19% over the default.
   - Pack codec 8 adds 5.5-6.3% more on bf16 and on fp16 layer-major or 256-token objects. It costs about 10%
     read speed, a new format feature, and older-build refusal. Adopt it only as opt-in, after review, if cold
     KV capacity matters.
6. **Optimize.** Keep AuthorityOptimize off KV caches.

## Thin spots and limitations

- **Read conditions.** All reads were warm page cache on one local disk. Cold-disk and network reads are simulated
  only, and GPU numbers are modelled.
- **Timing contention.**
  - Dev store timings for pythia-70m ran beside analysis jobs, so dev read numbers carry contention. Held-out runs
    were sequential and alone.
  - A/A spread up to 25% on fast raw reads.
- **Small models.** Models are 70M-500M parameters with short prompts (≤ 1,900 tokens). Large-model KV
  (128 KiB+/token) was not captured, only modelled.
- **Prototype scope.**
  - Codec 8 acts only where packs are recompressed (repack, maintenance). Direct ingest, bundles and the bulk v2
    wire keep their own codecs.
  - `decodePlanesPayload` allocates a scratch buffer per record.
- **Measurement gaps.**
  - The concurrent-reader and sparse/batch read paths were measured only as prefix and 4 KiB interior ranges,
    not as many parallel clients.
  - The optimizer's plan cache (up to 256 MiB per store) was found post-freeze; it was not measured on held-out.
  - The economics fit treats the first request's warm-up as data (fit error up to 0.59).
- **Determinism scope.** Determinism probes cover one CPU build. GPU kernels have their own, usually larger,
  nondeterminism.
- **Post-freeze additions:** `code/summarize.py` and `code/ideal.py` (reporting helpers only), the b16 opt
  diagnostic, and reruns of `chunkshuf.py` and dev `layouts.py` to save their output.

## Files

- `FROZEN.md`: hypotheses, comparators and held-out rules, committed before held-out.
- `code/`:
  - `gen_workloads.py`, `capture.py`, `determinism.py`, `analyze.py`, `layouts.py`, `chunkshuf.py`, `econ.py`
  - `apply_planes.py`
  - `ideal.py`, `summarize.py`
  - Go lab tests (`*.go.txt`, build tag `f44lab`)
- `patches/planes-codec8.patch`: the codec 8 prototype against the pin.
- `raw/dev/`, `raw/lab/`, `raw/proto/`: dev evidence. `raw/held/`: held-out evidence. `raw/post/`: post-freeze diagnostic.
- `IDEAS.md`: ideas beyond scope. `STATE.md`: lease and obligations.
