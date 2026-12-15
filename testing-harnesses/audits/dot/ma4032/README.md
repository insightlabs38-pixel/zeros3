# MA4032: clean bounded verified-window carry

Pristine DF110/111 and one producer stamp. A direct signed
request wider than one authority piece can keep verified windows
between pieces. At most 256 KiB of decoded bytes are kept after
each piece. The existing in-piece budget, whole-read behavior and
fresh per-piece dependency lookup remain. Short reads carry none;
no cache is shared between requests.

Signed ordinary/race tests check tiny bypass, bounded first and
second pieces, separate request state, four simultaneous reads,
exact output and no fallback. Both Linux builds and patch inverse
passed. [MA4016](../ma4016/RESULTS.md) is the separate measured
evidence, not a deployment p95 or whole-process memory limit.
MA4050 tests interaction with the independently clean destination
change before any combined patch is considered.
