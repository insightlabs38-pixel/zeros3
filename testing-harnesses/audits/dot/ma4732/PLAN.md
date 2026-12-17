# MA4732: conservative offload metadata lookup candidate

Gate on the persisted-locator control. Apply the proven direct
binary path with an additional conditional indexed lookup. Only
select lookup if a live non-open pack alone has at least 32 Ki
distinct records and live manifest digests are at most 1/64 of
its count. That guard avoids using a sum inflated by pack copies.
Use batched lookup for larger requests over persisted levels,
single lookup for tiny/resident requests, and the binary sweep for
small and denser cases. Require exact kept metadata, a persisted
guard witness, real signed offload, recovery and authority controls,
both Linux builds and inverse. Remains a standalone audit candidate.

The initial wide assertion expected lookup for 1,025 manifests,
but 65,536 / 64 is 1,024. The implementation correctly kept the
sweep, so the fixture now explicitly tests one manifest and 513
as eligible (including the persisted batch branch), and 1,025 as
ineligible. The guard itself is unchanged.
