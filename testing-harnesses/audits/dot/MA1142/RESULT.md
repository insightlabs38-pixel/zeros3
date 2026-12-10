# MA1142: large parsed root cost matters more broadly than fan-out

Two actually published and packed Concat roots, 128 and 8,192 references. Six bursts per shape/client-count/cache-state cell (1, 4, 16 synchronized clients, 504 exact signed 4 KiB responses per build). Zero fallback, normal/race and deep Verify passed. Root-cache purge is not cold storage; repeated fixture chunks keep data setup and I/O bounded.

- Warm controls always performed zero root loads. Small root normally did one cold load (one extra in one of six ordinary 16-client bursts). Wide root did one cold load always with one client; at both four and 16 clients it did a duplicate parse in three of six ordinary bursts, with at most two loads. Race often did two/three but is not deployment evidence.
- On the wide root, one-client ordinary allocation was 1.55 MB cold vs 0.52 MB warm, and the host's median burst was 0.62 vs 0.27 ms. Cold/warm allocation ratios at 4 and 16 clients were 1.73 and 1.18. These are within-fixture cold/warm comparisons, not a speedup from a change. HTTP, warm pack cache and layout remain part of the signed measurement.
- Address repeated growth allocation for every cold request first (MA1143), while preserving current parsing and validation. Single-flight remains an independent candidate only for concurrent large-root traffic; it cannot eliminate the first cold parse.
