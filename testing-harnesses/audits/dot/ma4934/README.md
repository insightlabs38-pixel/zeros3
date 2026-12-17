# MA4934: exact streamed totals for whole-store stats

From pristine DF123/124. Only unfiltered stats reduces the existing pinned current and retained history views directly. It still opens the same two namespace observations, reads and validates every value, releases each view before the next read, scans the same files and checks the same liveness. Filtered stats, typed history decoding, journal/WAL durability and storage formats remain unchanged.

On the experimental decoded-stream arm of [MA4914](../ma4914/RESULTS.md), unfiltered stats on 2,305 retained versions used 5.697 MB versus 6.062 MB stock normally (race 5.980 versus 6.357 MB). That figure isolates the history list reduction and is not a new timing claim for this clean combined guarded patch. [MA4912](../ma4912/RESULTS.md) separately checked streaming the current bucket view. Options that change the decoder remain separate.

No changes should be applied to the pinned owner without a separate port.

Qualified after the extent copy retry: reused the original producer stamp,
ran ten normal and ten race groups, two focused retire-all groups, both
Linux builds, and independently applied and byte-compared the forward
and inverse patches. Focus included reopened folded history, exact sharing,
live concurrent stats, pack stats/reclaim and restore. The first failed
destination copy is not a test result; the successful retry independently
matched its alternate executable fingerprint. No full-suite or general
latency claim.
