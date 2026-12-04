# DF30 · Generalized delta coding and large-object reuse

**Verdict: DF30_EFFECTIVE** (scope and limits below). Objects above 32 MiB now get the same coded delta
frames as small ones: residual copies, shift coding and, in the cold tier, LZRC. That makes large executables
21-22% smaller on dev and on held-out families. The approximate-seed candidate (near seeds) was built,
passed its storage and CPU gate, and was then removed after signed reads showed a 4.6x slowdown. Canonical
.tgz analysis is now cached, including rejections, but stays opt-in.
Final engine `zeros3.go` sha256 `9c4efa46…`, tested at `d857743` (unchanged at the close).
[Frozen rules](FROZEN.md) · [Reproduce](REPRODUCE.md) · [Ledger](LEDGER.md) · [Raw](raw/)

## Engine changes (default on research/next)

| change | evidence |
|---|---|
| **ZW3 windowed records** (F9-005). Each 128 KiB segment of a windowed record (>32 MiB, 1 MiB authenticated frames) is an XD frame program over the one base, coded by `xdFramePayload` like an in-memory frame (shift, split, residual copies, DEFLATE). Cold publication recodes segments to LZRC under DF29's rule. Residual copies read only the base bytes next to each literal. Fenced: store feature `zw3` is raised before the first record; ablation `noWindowCoding` writes ZW2. | kubectl pair, one record: ZW2 7.67 MB, ZW3 7.07, with residuals 3.35 (in-memory XD 5.02) ([panel](raw/panel-dev.jsonl)). Tests cover malformed records, fuzzing, lifecycle (reopen, reclaim, transfer and refusal to a peer without zw3, repair, tier move, retirement, prune, replan) and the ablation. |
| **Demoted copies** (`xdDemote`). Each frame also tries a program in which off-diagonal copies shorter than 64 B are literal, so residual extension can carry the surrounding diagonal. The smaller coded frame wins. | L swept on dev only: 16 no change, 64 best or within 1% ([sweep](raw/panel-demote-sweep.jsonl)). kubectl ZW3 residual record: 5.19 → 3.35 MB. |
| **Canonical analysis cache** (F9-006). A gzip container's recipe, chunks and stream identity are cached in the disposable plan cache. A later pass inflates and checks the stream, and publication proves the recipe again. New in this run: a "no exact recipe" verdict is cached too (only the search's own verdict, never I/O or cancellation). | 4 TypeScript .tgz: canonical stage 12.5 → 1.37 s, pass 21.5 → 11.3 s, same plan. Damaged entries are misses. A rejected container is analyzed once (`TestDF30CanonRejectCache`). |

## Storage (cold allocation after cold recode, plan cache excluded; d29 = same engine with ZW3/demotion off)

| set | archive | mixed | optimize wall |
|---|---:|---:|---:|
| dev (yq, kubectl, SQLite, TS, grep, mime, random; 9 families) | 69.15 → 64.15 MB (−7.2%) | 69.70 → 64.80 (−7.0%) | 1.04x |
| holdout, frozen before run (terraform 89 MB, Go src tar 132 MB, sed, caniuse, BusyBox, .txz, .tgz) | 109.09 → 95.04 MB (−12.9%) | 109.38 → 95.45 (−12.7%) | 1.23x |

By family: kubectl −22.4/−21.8%, terraform −21.8/−21.5%, caniuse SQLite −2.9/−2.5%, Go src −0.5/−0.8%,
caniuse JSON −0.8/0%, yq −0.4%, TypeScript −0.5%, sed −0.15/+0.14%. Compressed, random and BusyBox
families are unchanged. Every store verifies ([summarize.py](summarize.py), [holdout](raw/cold-holdout.txt)).

## Reads (signed GETs through the native S3 handler, windowed delta served, page cache dropped per read)

Medians ([signed](raw/signed-windowed.jsonl); hot-tier DEFLATE segments; 48/24/12/4 samples, lanes rotated):

| object | lane | 4 KiB | 64 KiB | 1 MiB | whole |
|---|---|---:|---:|---:|---:|
| terraform 1.9.1 (89 MB) | ZW2 → ZW3 | 1.7 → 1.1 ms | 2.3 → 1.2 | 8.7 → 2.4 | 726 → 210 ms |
| kubectl 1.31.1 (56 MB) | ZW2 → ZW3 | 1.0 → 1.1 ms | 1.3 → 1.3 | 2.5 → 2.3 | 124 → 142 ms |

Partial reads decode only the frames and segments they cover; residual copies read their own base range.

## Negative and limited results

- **Near seeds (B, approximate nomination): built, then removed.** A screen over the literals left after
  residual extension compared word-difference and spaced seeds (low byte of each 32-bit word masked); the
  spaced seed won. In the engine (rule 6, `6d6a599`), a literal run of 32 B or more became a residual copy
  of the region its seeds nominated when at least 3/4 of its residual bytes were explained. The held-out
  families met the pre-registered gate: −0.11%/−0.10%, at most +0.36% on one family, wall 1.08x. The screen's
  −10% on kubectl had used the sparse in-memory matcher as its baseline. Signed reads then showed the cost:
  near copies reach distant base regions, and terraform's windowed delta read 974 ms instead of 210 ms
  whole, and 10.8 ms instead of 2.4 ms per 1 MiB range. Removed ([FROZEN](FROZEN.md) rule 6).
- **Canonical streams by default (D): not adopted.** Archive lanes with `Canonical`: TypeScript .tgz
  17.10 → 9.26 MB (−46%), caniuse .tgz 8.69 → 4.81 (−45%), mime .tgz −18%. The first optimize pass costs
  13-17 s instead of 0.13-0.16 s, about 0.5 s per container MB, and stages whole plain streams (127 MB for
  4 TypeScript containers). The plan cache grows by 0.2-0.5 MB ([canon](raw/cold-canon.txt)). It stays
  opt-in. Under CLI defaults (`AllowRep`), `repOpts` already analyzes gzip containers, so a profile default
  would analyze each container twice. The replay read cost and streaming staging also need their own
  qualification.
- Approximate nomination in general: after DF25 residuals and demotion, the transform-tolerant screens left
  ≤ 2.5% of a record (yq) and nothing on text, tar or JSON ([gate](raw/approx-gate.jsonl)).
- Wall cost of ZW3: holdout optimize 1.23x overall, terraform archive 33 → 58 s. Encode CPU is not cached
  across passes beyond DF24's plan cache.

## Qualification ([receipt](raw/qualification.txt))

Root suite at `d857743` in 10 resumable partitions: 1,895 PASS, 242 SKIP, 0 FAIL. The one failure on the
first pass came from a test helper that forged a windowed record with ZW2's trailer, but ZW3 is now the
default record. The helper now keeps the record's version, and the forgery is still refused. Targeted race
(DF24/25/28/29/30, B8, partial-read binding): 0 races. The B8 crash matrix ran in the root suite, not under
race. Fuzzing: ZW3, residual and LZRC frame decoders, no failures. Also checked: vet, source map,
standalone stdlib-only build, and old-reader refusal by the DF29 binary.

## Handoffs (DF31 lifecycle and later)

- Canonical admission: a container qualifies when its key holds another gzip version, in the archive profile.
  It would share one analysis with `repOpts`, stream the staging and price the replay; the economics above
  are the starting point.
- Near-style nomination is only worth revisiting with base locality priced in (window-bounded nominations
  or a planner read-cost term for scattered base reads).
- F15 cold-dictionary patch candidates (COVER dictionary, window pool) are outside DF30's delta scope.
  F9-010/011 (cross-frame context, conditional program coding) are still open.
- Not run: real cloud, real media, power loss. Signed reads used a local httptest server; there was no WAN
  emulation in this batch.
