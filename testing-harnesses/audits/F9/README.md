# F9 · Compression algorithms and information-theoretic frontier

**Verdict: LIMITED** (closed with the explicit exclusions below). Source `6e24966` (DF26 close). 13 findings, no
CRITICAL or HIGH. Detail: [FINDINGS.md](FINDINGS.md) · [FINDINGS.tsv](FINDINGS.tsv) · [METHOD.md](METHOD.md) ·
[REPRODUCE.md](REPRODUCE.md) · [STATE.md](STATE.md).

LZRC is a real gain, but 27% of DF23's headline over Go DEFLATE-6 is Go `compress/flate` trailing zlib-6. Against
matched zlib-6 LZRC saves 12.2%, and it sits 1.2% behind LZMA-6 (5% on SQLite pages, cause open). The largest
measured remaining gaps are block restarts in pinned bases, DEFLATE-only XD frame programs and, on JSON, frame-local
program coding. The xz reference for yq is one solid stream; with independent reads the realizable target is
≈5.88 MB, not 5.23.

## Matched absolute bytes (11 objects, 84.34 MB, 64 KiB fixed blocks, min(coded, raw))

| Coder | Bytes | | Coder | Bytes |
|---|---:|---|---|---:|
| Go DEFLATE-6 (engine) | 47,844,718 | | LZMA-6 (liblzma, raw LZMA1) | 39,658,361 |
| zlib-6 | 45,750,654 | | best of all per block (oracle) | 39,636,932 |
| LZRC (engine) | 40,150,492 | | LZRC, engine CDC records + table | 40,581,858 |
| LZRC depth 256 / nice 273 | 40,102,967 | | whole object: LZRC / LZMA2-9e | 37,491,548 / 36,538,268 |

DF23-overlap objects (7): LZRC 30.58 MB, zstd-19 32.64, Brotli-11 30.28, LZMA-6 30.16 (zstd/Brotli from DF23
receipts, fingerprints matched). Co-located speeds: LZRC encode 3–6 MB/s, decode 37–50 MB/s on binaries, source
and SQLite; DEFLATE decode with DF19's inflater 220–740 MB/s.

## Gap to the LZMA oracle (cold residual archive store vs solid pin + conditional deltas)

| Family | Engine | Oracle | Pin blocks | Delta coder | Frame locality | Parse | Overhead |
|---|---:|---:|---:|---:|---:|---:|---:|
| yq | 6,377,472 | 5,252,321 | 369,740 | 563,737 | 73,759 | −1,818 | 119,733 |
| TypeScript JS | 1,740,800 | 1,163,224 | 416,697 | 10,760 | 19,379 | 31,906 | 98,834 |
| caniuse JSON | 544,768 | 257,211 | 136,250 | 11,372 | 52,169 | 27,973 | 59,793 |

## Ranked candidates for DF29/DF30

1. **LZRC frame mode for XD programs** (F9-003, DF29): per-frame min(DEFLATE, LZRC), frames stay independent.
   Delta bytes −18% yq, −8.6% TypeScript, −5.1% caniuse; store −7.8% / −0.5% / −1.6%. Cost: xd version fence,
   slower cold replay (LZRC ~40 vs DEFLATE 220+ MB/s). Falsifier: <5% on grep/sed/BusyBox, or replay misses tier.
2. **Cache canonical .tgz recipes** (F9-006, DF29): every structural plan pass costs 23 s CPU and 92 MB writes,
   ~510× a cached default pass, with no reuse. Falsifier: proof must re-decode, leaving only 9 s of candidate work.
3. **128 KiB cold records for whole-read objects** (F9-008, DF30): real cold recodes −1.0% yq, −2.1% TypeScript,
   −4.5% caniuse vs 64 KiB; 256 KiB (−8.3% LZRC bytes, unprimed harness) needs a format change. Cost: 2× decode
   per 4 KiB read. Falsifier: tier amplification or whole-read latency limits.
4. **Residuals and LZRC in windowed >32 MiB deltas** (F9-005, DF29/30): today 2.12× XD residual bytes on yq pairs.
   Falsifier: an authentic >32 MiB family already within 10% of the conditional oracle.
5. **Shared per-record program context** (F9-010, DF30, conjecture): bound −33% caniuse, −20% TypeScript delta bytes.
6. **Copy-address coding** (F9-011) and **LZRC parse on SQLite** (F9-002): low priority, measure first.

## Negatives retained

Semi-static literal model ≤3.6% before table cost (F9-007); base choice and complementary bases are not the yq gap
(F9-012); compressed and random data are cheap hard negatives (F9-013); literal+rep0 parse step and faster price
refresh both falsified (F9-002); residuals stay worth −37% under LZRC frames (F9-009); deeper LZRC search +0.12%.

## Exclusions and disclosures

- NOT RUN: grep/sed and BusyBox families (egress 403), zstd/Brotli on new objects (install needs owner's yes),
  authentic >32 MiB families, bounded nomination search sweeps, stride/approximate oracles beyond LZMA's
  conditional coder, cold read latency and decoder memory, DF15/DF12/B6 revisits, full root suite.
- Panel substitutes (caniuse, ripgrep binary, zlib tar) replaced egress-blocked objects; all inputs SHA-256 pinned.
- Harness blocks are unprimed; the engine's pack dictionary already recovers part of the restart loss.
- Timings come from one 4 vCPU container with overlapping jobs; they are indicative, never conclusions.
- No production patch: every lever changes the stored format. Prototypes are in code/experiments (falsified).
