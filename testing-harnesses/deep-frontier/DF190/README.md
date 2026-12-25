# DF190: a copy settles as small as its source

Baseline research/next bf6bbafe (DF184-DF187, engine 3ffafc0f). Contributor slot 3; DF191 integrates, qualifies and publishes. Engine blob e07a3f76.
Host: 4 vCPU, 15 GiB, ext4, Go 1.27.5. KB = 10^3 allocated bytes. **Outcome: packs of records that arrived compressed are examined and coded like raw ones, online and by `repack`. No format, feature or flag is new.**

## What was wrong
Clients on slow links (`replicate`, `transfer`, replicas, pools, `gocache`) and bundles bring chunks as DEFLATE records, each coded alone, and the store keeps them so.
Maintenance rests on an older rule: a pack with any coded record was coded here, so its raw records were tried and failed. For these packs that is false:
- they were never examined, so what their records repeat stayed stored again and again, and **one DEFLATE record kept all raw records of its pack raw for good**;
- when a pack was rewritten for another reason, its raw records and long DEFLATE records were copied as they were;
- `repack -recompress` helped only packs with a raw record in them. DF175 had measured 42% on a build cache and left it open.

Compared first: metadata (6% of a settled mixed store: not worth a mission), prices per coder for joint rewrites (DF168's idea: less CPU, larger stores), typed roots (have their own compaction).

## What was built (zeros3.go: `arrivedCoded`, `realizeCand.price`, `selectRawGain`, `newColdCarry`)
1. **Told from the index.** A pack of nothing but raw and DEFLATE records, without reference or context, is as it arrived. The ledger names the few that a rewrite here leaves like that.
2. **Priced** by what a sample saves over the bytes stored now, plus what records repeat of one another (DF155's sketches). A quarter by coding alone goes at once, the rest when its rent is paid. Reads count
   against it, so a cache that is fetched several times a day keeps the records it can send as they are.
3. **Coded** when rewritten, not copied. 4. **Offline `repack`** takes such packs at its bar, with and without `-recompress`, and keeps what it read in the ledger.

## Held-out results (code/HOLDOUT.md, fixed before the fetch; raw/holdout.txt)
Real binaries, first release of a family, KB of packs after `repack -apply`, pin to new:

| | came raw (both) | by `replicate -wire-link-mbit 100` | as a bundle |
|---|---|---|---|
| chart.js | 193 | 922 to **193** | 312 to **197** |
| gateway-api CRDs | 74 | 328 to **74** | 250 to **70** |
| date-fns locales | 361 | 1233 to **361** | 844 to 480 |
| TypeScript libs | 308 | 533 to **308** | 447 to **324** |
| PyYAML wheels; float16 weights | 4539; 12030 | level | level |
| build cache, `go vet` of client_golang, 2 versions | - | 58598 to **44340** (-24%) | - |

Online scheduler on a moved clock, 120 days, everything in one store (weights and wheels are three quarters of it):

| | end KB | mean KB | written MB | maintenance CPU s |
|---|---|---|---|---|
| one release, wire: pin, new (raw arrivals) | 16019, **14967** (14967) | 15435, 14596 (14618) | 36, 46 (35) | 2.1, 5.3 (3.7) |
| all releases, wire, 2 runs | 30755, **29854** (30349) | 27580, 26744 (27137) | 87, 95 (86) | 12.7, 15.5 (15.8) |
| sliding windows, wire, 2 runs | 999, 995 | 5054, 5066 | 71, 73 | 13.2, 14.4 |
| wheels and fonts only; raw arrivals anywhere | level | level | level | level |

Development families (all text but one): one release -14%, all releases kept -8.4% (mean -9.5%), CPU +4%, writes level.

**Bounds missed:** 1, h-first -6.6% (8) and h-kept -2.9% (5), as opaque content fills that mix; 4, CPU of h-kept +22% (15), which brings it to what raw arrivals cost; 5, date-fns as a bundle is 33% above raw (10); why was not
looked into. Met: 2, 3, 6, 7. Reads of h-kept: p50 level at every length; 4 KiB p99 210 to 248 us (raw arrivals 208), 1 MiB p99 466 to 521 us (561).

## Limits
- After the upgrade, packs that arrived earlier are due at once, since rent counts from their file time. They go in the usual slices (`MaxSourcePacks`, `MaxRewriteBytes`); those that only rent admits, an hour after the start at the earliest.
- `replicate` decides by timing whether to compress, so the share of raw records, and with it the pin's loss, varies from run to run.
- A build cache whose records were recoded has to compress them again for a slow client (90 MB/s a core).
- Without the ledger a pack that a rewrite left without a reference is looked at once more (128 KiB sampled, and a sketch).
- Raw packs that only repeat themselves (wheels) still wait for online rent; offline `repack` does not price that. Cold and remote packs keep their rules. One host.

## Tests (raw/tests.txt, raw/defects.txt). No fast, authority or other blanket gate was run
7 new tests with 67 neighbours in both storage modes, 99 s: one failure, TestDF72ScreenMixtures, **a flake of the pin** (2 of 40 there, 0 of 40 here), not fixed. Race clean on five tests. Twelve planted defects are
caught, one only after a test was extended. The pin's binary verifies what the new one writes.

## For DF191 (and DF188, DF189)
- Nothing reserved: no section, feature, format field, route, flag or report field. `packUsage.arrived` is set by selection only; `packUsage.uncoded(fact)` replaces `CompressedRecs == 0 && !tried`. **Whoever writes a pack of raw and
  DEFLATE records that must not be coded again calls `noteCoded`** (stagePackWithin does). A new ingest path that uses `putEncoded` needs nothing. DF188: publication is untouched. DF189: indexes are only read.
- `selectRawGain` has a parameter more. Offline `repack` and `compact` may now write `plan-cache/packs`.
- Regenerate the source map and producer sums; add the costs of 7 new tests (seconds in raw/tests.txt).

Commands: `export S=<scratch>`; DF155's fetch155.py with code/collections.tsv; code/bld.sh, mix.sh, DF168's sum.py; code/cli.sh, gocache.sh; code/defects.py. Read: the current source, DF46/47/72/120/155/168/175.
