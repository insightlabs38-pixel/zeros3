# DF25 · Residual copies: approximate-match deltas for in-place structural drift

**Verdict: DF25_EFFECTIVE.** Delta frames can now hold *residual copies*: a COPY whose bytes are the
base range plus a stored bytewise residual (bsdiff's insight, inside the native XD envelope). The encoder
tries it in every frame and keeps it only where the frame gets smaller. No format is detected or parsed.
On the frozen rule, it is on by default. Cold-tier stores shrink **22.1% on Go executables** (yq, 4
releases), 7.1% / 2.2% on held-out caniuse JSON (mixed / archive), 1.8–2.7% on source tars (dev grep, held-out
sed) and 1.9% on held-out C busybox (archive). Every other family is unchanged, and none grows by more than one
4 KiB block. Optimize CPU is 1.03–1.36× the exact-copy control. Signed cold reads are unchanged within noise.
[Method](METHOD.md) · [Frozen rule](FROZEN.md) · [Reproduce](REPRODUCE.md) · [Ledger](LEDGER.md) · [Raw](raw/)

## Cold allocation, MB (after gc/repack/compact, recoded into the cold tier; `plan-cache/` excluded)

| family | CDC | exact mixed | **residual mixed** | exact archive | **residual archive** | structural archive | xz oracle | CPU mixed / archive |
|---|---:|---:|---:|---:|---:|---:|---:|---|
| yq Go ELF ×4 | 12.96 | 8.18 | **6.38 (−22.1%)** | 8.18 | **6.38 (−22.1%)** | 6.49 | 5.23 | 1.36× / 1.29× |
| grep tar ×4 | 9.82 | 3.10 | 3.02 (−2.6%) | 3.01 | 2.96 (−1.8%) | 2.96 | 1.82 | 1.05× / 1.09× |
| TypeScript JS ×4 | 5.58 | 1.823 | 1.827 (+0.2%) | 1.76 | 1.74 (−1.2%) | 1.74 | 1.16 | 1.03× / 1.11× |
| mime JSON, SQLite; random; .tgz; .tar.xz | — | | ±0 | | ±0 | (.tgz −46%) | | ≤1.33× (sub-second) |
| *holdout* caniuse JSON ×4 | 1.24 | 0.639 | **0.594 (−7.1%)** | 0.557 | 0.545 (−2.2%) | 0.545 | | 1.17× / 1.00× |
| *holdout* sed tar ×4 | 7.85 | 2.99 | 2.91 (−2.7%) | 2.87 | 2.80 (−2.4%) | 2.80 | | 1.12× / 1.10× |
| *holdout* busybox C ELF ×2 | 1.33 | 1.33 | 1.33 (CDC) | 1.33 | 1.30 (−1.9%) | 1.30 | | 1.10× / 1.33× |
| *holdout* caniuse SQLite (42 MB), .tgz, sed .tar.xz | | | ±0 | | ±0 | (.tgz −42.5%) | | ≤1.07× |

All 13 families verify deep in every lane. Full table: `python3 -I summarize.py raw/cold-*3.txt raw/lanes-dev3.jsonl raw/cold-hold.txt raw/lanes-hold.jsonl`.
Signed cold reads (archive lanes, [raw](raw/), `signed_sum.py`): yq 4 KiB median 2.78 vs 2.56 ms, 64 KiB
2.70 vs 2.74 ms, 1 MiB 4.9 vs 5.3 ms, whole 38 vs 35 ms. grep, sed and caniuse are within the same noise.

## Engine (`zeros3.go` 16e, XD envelope; default on, store feature `xd3`)

- **Format:** envelope version 3 is version 2 plus frame flag `xdModeResid`: a residual section, then
  tag 3 (base, shift-coded offset, length), whose bytes are the base range plus residual mod 256. Version-1/2
  envelopes are byte-identical when no frame benefits. `xd3` is raised before the first such record. Older
  builds refuse the store, transfer refuses a peer without `xd3`, export and import carry it.
- **Encoder:** per frame, each literal's ends are extended along the neighbouring copies' diagonals
  (+1/−1 score, best prefix and suffix). The result is coded split and shift-coded and DEFLATEd, and is kept only
  if strictly smaller. Work is linear in literal bytes. Every option still publishes only after apply re-encodes,
  matches SHA-256 and proves the record.
- **Reader:** `exec` copies base ranges as before, then adds residuals in place (any range, any depth).
  The optimizer prices diagonal-contiguous copies as one span (the same base bytes). That removed a 1.79× search
  slowdown on yq.
- **Ablation:** unexported `noResidual` (bound into the DF24 plan-cache key).

## What the panel showed before implementation (negative and boundary results)

- Native deltas on uncompressed histories already reach 0.30–0.36× CDC. The remaining gap to the xz-concat oracle
  is mostly the base codec (64 KiB restartable LZRC/DEFLATE vs whole-file xz), not missed structure. Existing
  structural reps (tar, SQLite page tree) add nothing there ([lanes](raw/lanes-dev-structural.jsonl)).
- On Go ELF, exact deltas cost 2.1× the oracle's incremental bytes: relocated pointers break COPY runs.
  B9's executable normalization recovers about 2%; residual copies recover 61% of the gap to the oracle.
- B8/B10 canonical and deep streams remain the only lever on compressed containers: .tgz −42 to −46%. They stay
  **opt-in**, because they cost 37–44 s optimize CPU per family against 0.2 s, 180 MB of temporary writes per
  17 MB family, and 16–40 ms cold 4 KiB reads (B8/B10). DF24's plan cache does not memoize them, so every pass
  pays this again. `.tar.xz` gets no help from any mechanism (no exact LZMA replay).
- Windowed records (objects over 32 MiB, e.g. the 42 MB SQLite) do not carry residuals yet.

## Qualification

Tested engine `8356c54` ([receipt](raw/qualification.txt)). Root suite once, with one compiled binary in 10
disjoint partitions: **1860 PASS, 227 SKIP, 0 FAIL**. Race on DF25/DF16/DF24/B6: 0 races. Fuzz: residual frames
829k execs, DF16 frames 196k. Vet, gofmt, stdlib-only standalone build, both source maps and identity: pass. The
DF24 binary refuses a store with `xd3` (verify, gc, authority status) and leaves it untouched.

## Handoffs

- **DF26 audit:** residual extension only grows from exact anchors. Pointer-dense code with no 16-byte exact runs
  is not reached, and xz still stores yq in 5.23 MB vs 6.38. Next steps: residuals in ZW windowed records;
  residual-aware discovery and estimates (`dwDcoreEstimateProgram` prices exact programs only); word-wise
  residuals. Audit the DF24 plan cache's disk use: 0.67 MB per 12.6 MB random family, 5.7–7.9 MB on yq's 9 MB store.
- **DF26/DF27:** promoting canonical/deep streams needs their options cacheable through `pairOpts` with
  an identity key, and decode work scheduled with `WorkBudget`. CPU is the obstruction, not storage.
- **DF27/DF28:** residual encoding added 2.5 s of CPU to the yq family's 27 encodes of 10 MB targets. Schedulers should
  count it in candidate-generation slices.
- Real cloud, real media, power loss: NOT RUN.
