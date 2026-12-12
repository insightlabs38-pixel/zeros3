# MA1917: Qualify batched exact similarity catalog reuse

The bounded catalog walker borrows complete rows and writes the same
ordered bytes once per slab. A monotone cursor walks the already
validated retired ordinals, preserving exact retention and reactivation.
The earlier-generation verification, checksums, hardlink sequence and
publication fence are unchanged. No bitmap or persisted format change.

[MA1914](../MA1914/) measured 24.27→17.09 ms on a sparse 131,072-row
catalog, 18.74→12.52 ms with dense striped retirements and
18.33→11.55 ms with clustered retirements. Reuse-phase CPU only.
A separate native full-stage comparison is useful to attribute the
end-to-end effect.

Six focused and five race checks pass, including refresh, snapshot
reactivation, publication recovery and compaction. Exact zero-fuzz
apply, unchanged producer sums and both Linux builds verified.
