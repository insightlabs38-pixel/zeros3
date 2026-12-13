# MA2783: lazy hot-copy selection for packed whole reads

Early exit only after an ordinary verified hot copy. If it cannot
complete the read, preserve exact candidate preference, skip-set,
loose tier, retry and error behavior. The hosted ordering model
matched 200,000 cases; a native control matched multiple physical
tier orders with and without retired packs.

Native large and untouched archive-byte packs: 24 alternating
replays, each with 24,576 requests at each of 0/30/100% hits.
Every actual payload or not-found result matched. At 100% hits,
the separate counting run visited 18,432→6,109 levels; at 30%,
18,432→14,858. All misses visited the same levels. The counters
were off in throughput runs.

- 100% hits: paired CPU 0.820× on large and 0.864× on archive.
- 30% hits: paired CPU 0.831× and 0.726×, respectively.
- 0% hits: ~5–6% more CPU (four of six); allocation effectively
  unchanged. Preserve this control against an exact owner build.

This is a same-binary native read-path diagnostic, not service
throughput or fewer physical payload bytes. No product patch yet.
Keep the ordinary checksum validation and separately qualify the
serving-window first-copy path before claiming S3 benefit.
