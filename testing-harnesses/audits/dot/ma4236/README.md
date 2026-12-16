# MA4236: half-live packs save sampler allocation, not consistently CPU

In a 65,536-record alternating-half-live pack, 1 KiB-budget allocations
fall 288,520→26,376 B in both verified page states; unrestricted
allocations fall 293,440→30,360 B. The clustered half-live and
sparse-quarter holdouts retain material gains. The sparse prefix makes
the same allocation savings as the full sorted-coordinate scan,
not an additional memory win.

On warm alternating-half-live, sparse indexed execution shifts
1.81→1.89 ms (bounded) and 1.84→1.95 ms (unrestricted) vs incumbent.
It mitigates some of the sorted scan's penalty, but does not clear a
general latency gate. Cold pairs are mixed. No default change.
The hosted geometry differential covers 97,695 coordinates including
partial final blocks and equal cumulative values.

Three arms, four liveness fractions plus a clustered half and
fully dead, 1,188 ordinary and 396 race rows. The Go comparisons
require exact selected digest sequence, bytes, estimated float bits
and error. Linux mincore verifies the file-page state before timing;
this is not a media latency or whole-repack throughput claim.
