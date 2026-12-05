# MA35: exact sparse and dense pack accounting

**Verdict: keep two tested fast paths; don't promote as a blanket default.** The out-of-line split preserves exact accounting and selection. It removes most pack-usage scan work when few resident records survive, and removes iterator overhead on freshly opened dense single-level stores. A small dense fallback regression was not ruled out, so both stay as reusable audit patches.

### Actual pack accounting, separately timed from complete maintenance

The stores used real 2 KiB archive fragments with ordinary inline manifests: 4,179 libarchive and 6,144 CPython objects. Dense tests ran before expiration; sparse tests used real delete, one batch history prune, normal reopen, 12/17 live chunks plus 12/17 manifest digests, and an old snapshot-only object. Tables are medians, not whole-pass timings.

| Lane | libarchive: stock → candidate | CPython: stock → candidate | Repeats |
| --- | ---: | ---: | ---: |
| Dense single resident level, process CPU | 685 → 179 µs | 1,025 → 455 µs | 6/6 faster each |
| Sparse lookup, wall-clock kernel | 262 → 1.81 µs | 346 → 2.34 µs | 3/3 faster each |
| Warm tagged forced-lookup control (not enabled), process CPU | 726 → 9.02 µs | 814 → 10.76 µs | 6/6 faster each |

The sparse path used the same one allocation and 1,792/2,688 bytes per call. No claim about end-to-end maintenance speed, cold storage IOPS, or production workload distribution. Tagged-generation mode still uses the stock branch by default; the measured control was deliberately forced into the alternate loop in the test.

### Qualification

- Equivalent entire ordered usage records, live/manifest totals, selected pack order, and exact source/fully-dead/deferred budget counts across 216 deterministic states at three caps. Cases cover missing/loose-equivalent digests, open segments, dictionaries, manifest overlap, tiers, duplicate primaries, and retired positions. Three actual online passes per native store, deep verify, and 54 signed full/range responses plus two expired 404 and snapshot-only byte comparisons on reopen.
- DF37: 20 exact or affected tests and five focused race tests on the split patch; the independent sparse patch also passed a native retention race run. Zero-dependency standalone build passed. Tested final source SHA-256 `53e4631766a95339d5532a377904a0813ae99797011ef41a58fb197c33d5f22e`.
- DF38 closed at `7a97e801e273c9a56317590a25b14cfd5549bb70`. All four audited source sections are unchanged. The split applies cleanly there and passed three targeted smoke tests; native timing remains a DF37 acquisition.
- Dense-only probe reorder was mixed. Generalized resident merge helped four-level synthetic states but added allocations. Unconditional lookup lost on dense one-level inputs. The 18-cell fallback dispatch control included medians up to +7.3% and one consistent +4.1% cell; the frozen 3% broad non-inferiority bar is not met. See [controls](CONTROLS.md).

[Combined tested patch](patches/split.patch) · [Sparse-only tested patch](patches/sparse.patch) · [Dense-loop independent patch](patches/resident.patch) · [Audit](AUDIT.md) · [Reproduce](REPRODUCE.md) · [Raw receipts](raw/)
