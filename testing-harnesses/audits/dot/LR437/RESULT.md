# LR437: bounded samples at three locations

**Decision: continue on mixed and near-threshold layouts; no default change.**
Same integrated DF69/70 source, Go toolchain, codecs and 35% threshold as
LR436. The experimental estimator samples at most 512 KiB of eligible
live raw records around each of three centers in each large pack. An
additional small selected pack may contribute to the run-wide total.
No record format or ordinary on-disk code changed.

The distributed probe agreed with the forced-all allocation oracle in all
eight prior shapes; the prefix screen missed two. For 30% compressible
first, it avoided rewriting 6.10 MB. For 60% compressible last, it reclaimed
4.58 MB using 3.81 MB of pack writes. The six other decisions were unchanged.

An additional content holdout paired the exact DF69/70 Go source with the
unmodified official curl 8.14.1 gzip in opposite orders. Against an
approximately 36.6% forced-rewrite allocation reduction, the prefix probe
rewrote only with Go source first. The distributed probe rewrote in both
orders, including 9,142,272 to 5,795,840 bytes allocated with the gzip first
(compared with prefix-screen outcome), at 5,784,677 pack bytes written.
Its run-wide probe used 1.43–1.46 MB in those two cases versus 1.61–1.70 MB
for the prefix. Across all 14 arms, 56 signed ranges and 14 full reads
were exact after reopen; all passed deep verification.

This is evidence for placement diversity, not for a fixed positional formula:
deterministic centers can miss periodic or narrow regions, the data is packed
as single objects, and the prototype does not extrapolate large raw records.
At the tested threshold, separated wins do not rule out near-boundary errors.
