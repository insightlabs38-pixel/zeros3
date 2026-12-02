# DF23 · Native codec, restartable cold records and the cold-read path

**Verdict: DF23_EFFECTIVE.** Cold packs now hold LZRC records, a native
LZ77 + adaptive binary range coder in restartable 64 KiB blocks. On the
untouched confirm set they store **12.9% less than DEFLATE-6**, and **15.5%
less** in remote bytes on the held-out DF20 histories. Cold 4 KiB reads
fetch only authenticated blocks: overfetch drops from **45.4× to 5.8×**.
Costs: LZRC encodes at about 5 MB/s and decodes at 30–90 MB/s per core, so it
is used for cold data only. All remote numbers come from a local S3-compatible
endpoint behind DF22's network simulator; real-cloud validation is NOT RUN.
[Baseline map](BASELINE.md) · [Method](METHOD.md) · [Reproduce](REPRODUCE.md) ·
[Raw](raw/) · `python3 -I summarize.py raw/*.jsonl`

## Engine changes (all on by default; `zeros3.go` 4b2, 4b, 13f, 13g)

- **LZRC (§4b2):** LZMA-family stream (lc=3, pb=2, 4 rep distances, optimal
  parse) written from scratch, stdlib only. Its streams have no end marker and
  must end exactly; the decoder is bounded, branch-free on literals, fuzzed.
- **Codecs 6 and 7:** codec 6 is a restartable LZRC record (codec 2's table
  with coder byte 1, ≥1 block). Codec 7 is the pack dictionary as an LZRC
  stream; its decode also yields the **warm model** blocks start from.
  Both copies are stored. Fenced by store feature `packlzrc`; stable `main`
  refuses such a store cleanly. Codecs 0–5 are unchanged.
- **Selector:** every pack staged into the cold tier (compact, repack,
  rebalance, maintenance) uses LZRC with 64 KiB blocks. An order-0 entropy
  screen skips incompressible blocks, and DEFLATE is kept when it is smaller,
  so `packPriceLen` bounds every cold record. Hot and warm packs keep DEFLATE.
- **Read index (A1/A2):** offload re-hashes each pack locally (it must
  reproduce its id) and writes into the stub hole: SHA-256 per 16 KiB page
  (object-aligned) of raw records, block tables, and dictionary records. A
  partial remote read takes metadata only from this local index and fetches
  only the covered blocks. A forged table plus block is therefore impossible.
  Bad bytes are dropped from both caches and read once more uncached.
- **Rebalance (D3):** whole moves into cold that look compressible are
  *recoded* (4.6 MB logical written as 1.66 MB). With a remote configured, an
  applied rebalance continues with the ordinary verified offload. Missing
  credentials refuse the run before anything changes (`-offload=false` opts
  out). Cold replacement packs keep live manifests apart from data.
- **Read-ahead (D1):** EWMA RTT/throughput. The window is 2×BDP, from DF22's
  4 MiB up to 16 MiB; gaps are merged up to BDP/4; parallel GETs of BDP/2 only
  above 32 MB/s. Range prefetch plans only the blocks of partial chunks.
- **Disk cache (D2):** `remote-cache/`, 1 GiB by default, one file per object
  named by store remote root, key, object SHA-256 and page size. Pages are
  CRC-32C slotted, whole files are evicted LRU, nothing is fsynced.

## Storage (stored+tables+dictionaries ÷ logical; LZRC vs DEFLATE-6, same blocks)

| Set, 64 KiB blocks | source | binary | database | logs/JSON | model | high-entropy | all |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| dev | −10.4% | −18.4% | −33.0% | −12.1% | −7.3% | 0.0% | −9.5% |
| val (Parquet-heavy) | −9.8% | −18.5% | 0.0% | −28.9% | −7.3% | 0.0% | −4.3% |
| **confirm** | −8.6% | −20.6% | −36.6% | −11.6% | −6.9% | −0.9% | **−12.9%** |
| confirm, reference codecs vs zlib-6 | zstd-19 −6.7% | −10.7% | −19.7% | −9.8% | 0.0% | — | zstd-19 −4.8%, LZMA-6 −8.7%, Brotli-11 −9.0% |

Whole-chunk LZRC is −11.8% (dev). Restart cost at 16 KiB blocks is large
(−6.8% only), so 64 KiB was chosen. Pack dictionaries with a warm model add
5–15 points on text and logs (val logs/JSON: −32.5% vs codec 2). The model-weight gain is
over **Go's** DEFLATE, which stores those blocks raw; zlib-6 matches LZRC
there. Entropy attribution ([entropy.jsonl](raw/entropy.jsonl)): on binaries
and databases the gain is context-modelled literals and repeat matches
(SQLite literals 202 vs 242 KB/MiB static order-0). On text it is match
coding; adaptive literals there cost 6–15% more than a semi-static order-1 code.

## Cold path, held-out DF20 histories (109 MB logical; 50 ms RTT; cold cache)

| Encoding | Remote bytes | 4 KiB p50 / overfetch | 16 KiB overfetch | whole p50 @100M / @1G | local whole |
| --- | ---: | ---: | ---: | ---: | ---: |
| raw, DF22 stubs | 107.3 MB | 72.9 ms / 45.4× | 12.0× | 592 / 201 ms | 2.3 GB/s |
| raw + read index | 107.3 MB | 53.8 ms / 7.6× | 3.1× | 592 / 203 ms | 2.1 GB/s |
| DEFLATE (codec 1) | 20.1 MB | 56.8 ms / 10.0× | 2.6× | 189 / 90 ms | 630 MB/s |
| **LZRC 64 KiB** | **17.0 MB** | 55.5 ms / 5.8× | 1.5× | 221 / 117 ms | 140 MB/s |

Recoding cost 25.6 CPU-s for LZRC and 1.8 s for DEFLATE. Read-index stubs are
0.2–0.6 MB per 100 MB. On dev, 16/32/64 KiB blocks stored 34.5/32.3/30.5 MB
with 2.8×/3.2×/3.8× overfetch.

**Read-ahead** (holdout, whole-object p50, fixed → adaptive): 50 ms/1 Gbit
210→202 ms (p95 266→220); 1 MiB ranges at 1 ms/1 Gbit 23→14 ms. On 100 Mbit
links it is unchanged at DF22's GET count. Dev gains were larger (1 ms/1 Gbit
160→80 ms). **Disk cache** (dev, 50 ms/100 Mbit): a warm restart takes 56 ms
and 0 GETs versus 13.2 s and 299 GETs memory-only. The first pass costs the
same and writes 33 MB to disk. **Concurrency** (20 ms/1 Gbit): whole-object
reads scale 90→275 MB/s from 1 to 32 clients, CPU-bound on decode.

## Qualification ([qualification.txt](raw/qualification.txt))

Tests cover LZRC round trips at edge lengths, truncation, damaged blocks,
tables, headers and dictionaries, forged and torn cache pages, eviction,
old-binary refusal, and crash cuts at six publication boundaries of a recode
rebalance. Results: see the receipt.

## Limits, negative findings and DF24 handoffs

- LZRC decode (30–90 MB/s) makes cold whole reads 17–30% slower than DEFLATE
  where the link is fast. Encode at about 5 MB/s makes a first cold
  transition CPU-bound. Hot data stays on DEFLATE.
- Clustered nearby 4 KiB reads of **raw** remote records regress (p50 0.1→53 ms):
  16 KiB verification blocks no longer pull in whole chunks. 64 KiB raw blocks
  did not fix it. LZRC packs mostly avoid it (0.6 ms).
- DF22's saturated-link regression (whole p50 4–8% above naive at 100 Mbit)
  is **not** fixed; adaptive equals fixed there.
- DEFLATE-9 gains 0.2%; zstd-style LZ+tANS (zstd-19) reaches only half
  LZRC's gain. Brotli-11 beats LZRC on text and logs through its static
  dictionary.
- DF24 leads: semi-static literal tables (text), a faster LZRC parse level for
  bulk cold transitions, decode parallelism across blocks for whole reads,
  real-cloud validation.
