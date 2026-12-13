# MA2773: isolate authority decoder storage reuse

64 four-arm native replays on an actual default-width pin history
and libarchive. All group files and verify reports matched. The
ordinary pin/delta/representation transition test also matched
allocating decode exactly and showed that oversized piece storage
is not retained by a subsequent small decode. No check is skipped.

| Valid 56,832-frame history | Stock | Extent reuse | Decode reuse | Both |
|---|---:|---:|---:|---:|
| Shallow whole verify | 95.57 MB | 81.53 MB | 84.66 MB | 70.62 MB |
| Deep whole verify | 81.56 MB | 67.52 MB | 70.65 MB | 56.61 MB |

Both cut 26% shallow and 31% deep allocations in all eight pairs.
History CPU was about 0.87× with both (seven of eight shallow,
six deep). Libarchive group's own allocation was 0.62×, but
whole verification was 0.99× allocation and 1.04× wall, only
two wall wins. Decode alone lost roughly 11% group elapsed there.

Qualify extent reuse independently. Do not adopt decoder reuse
alone from these results. Recheck the clean combination versus
the exact owner and a light holdout before offering a faster
history-verification option. No format, integrity, or disk claim.
