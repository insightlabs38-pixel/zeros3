# MA2363: bounded, immutable singleton upload snapshot

For a single pack up to 2 MiB the key is already known. Hold one bounded buffer and prove that exact buffer against the pack ID; hash and PUT the same snapshot, then use it for the signed sidecar/stub. Keep the separate HEAD, streamed SHA verification, original reader lease and durability rules. Bundles and larger singletons retain the original implementation. No new checksum contract or endpoint behavior. Validate exact sidecars, stub allocation, object counts/verified bytes and deep restored data on deterministic pairs. Measure CPU and allocation by whole lifecycle, not by counting removed passes alone. It is possible that retained buffer costs outweigh less local I/O; no choice until the native replay.

## Result

Five rotated A/A/snapshot repetitions over 12 verified singleton packs matched every sidecar byte, object verification count/size and sparse stub allocation. Applied objects and deep reads were exact in both additional control shapes. The large singleton used the stock path; the bundle arm used the stock path for its multi-pack group (its eligible singleton tails can still use the snapshot).

On the target family, snapshot/first-stock CPU was .918 and snapshot/second-stock 1.004 (median paired); the two stocks split .914. Allocated bytes fell only 1.7–1.8%; allocation counts fell under 1%. One candidate and one stock had substantial CPU outliers. This does not justify a second near-duplicate writer path or retention of a full buffer through verification. No patch selected. A true cold, local I/O-limited workload would be a distinct follow-up, not inferred from this loopback run.
