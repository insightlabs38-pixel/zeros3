# MA148: austere authenticated remote range planning

**EFFECTIVE. Select isolated geometry only.** Planning used to construct three owning arrays (block lengths, offsets and hashes) to find two endpoints. The selected path validates the same full wire table and records the requested start/end during the offset scan, without retaining metadata. The existing owning parser, authenticated range decoder, and underlying proof implementation are byte-for-byte unchanged.

| Warm authenticated-index plan | Calls / pass | MA147 allocated | Isolated allocated | Paired wall |
|---|---:|---:|---:|---:|
| DEFLATE-blocked | 8,640 | 24,330,240 B | 0 B | 0.241× |
| Native LZRC | 30,960 | 2,082,240 B | 0 B | 0.625× |

48 paired passes per codec in six alternating process cohorts. All physical offsets matched, and the measured planner issued no object GETs. An independent qualified run checked exact sampled read-back against whole chunks using real authenticated loopback sidecars; these are not end-to-end GET latency ratios. No new cache, stored format or I/O work.

The independent reusable scratch and borrowed sequential metadata variants eliminated allocations in pure parsing. Borrowing in complete large-block proof did not give a dependable timing gain beyond the prior MA147 proof work; keep that candidate as evidence only. The extra scanning logic is isolated to planning, using original block-length/tiling checks and retaining ordinary decoder ownership.

The isolated arm passed generated endpoint equality over 4,096 queries plus malformed-prefix and boundary checks, native cold/blocked/raw reads, and MA147 targeted proof regression. See qualification for build and race status. The signed loopback transport is not an actual remote cloud service.

**Next:** MA149 tests whether the warm authenticated index cache's global linear LRU hit path becomes material as the number of small cached packs rises. Preserve its exact eviction and identity rules.
