# MA21: bounded work in verified reads and replication control

DF32 pin 923d85ad260e35c603cdb0a66255267dc7682605, reconciled lines 40167–42154. [Complete slice review](REVIEW.tsv), [methods](METHOD.md), [reproduce](REPRODUCE.md).

- Parsing the common numeric HTTP Range shapes went 27.76 → 17.51 ns in the selected retest; 8,000 comparisons and native signed range tests passed. Extended/malformed forms retain the previous grammar and errors.
- Native remote status with 2,048 unreferenced directory entries went 271 → 110 KB/op (4,127 → 2,194 allocations). With registered pack stubs it still saved ~161 KB/op; filesystem calls dominate and elapsed gains were noisy there.
- A rejected chunk-cache offer avoids cloning only if its exact cost exceeds a shard cap. At the real 1 MiB setting, 64–256 KiB rejected offers avoid allocating 64–256 KiB per offer and fall from 8.2–29.7 µs to 25–29 ns. The default 32 MiB cache has 2 MiB shards that can admit all tested sizes; their timings give no basis to claim a gain.
- Native stream writer emits the identical header/footer with one allocation instead of three. Authentication, framing, footer digest and wire length do not change.
- At 256 items the native replication batch describe handler went 1.28 MB → 0.77 MB and 11,349 → 3,320 allocations; paired median −53.65% in the local handler. Exact response matches stock virtual requests with the same manifest IDs. This is not a WAN benchmark.
- The repaired flight lookup kept the wide-input hash-map path intact. At one wanted digest, median 36.5 → 18.8 µs over eight overlapping active flights; paired −43.78%. The 32- and 128-digest medians were near stock, with noisy wider timing.

Retain unsupported alternatives as lab patches: repeated per-pack byte summing, input URL prefix hoist, cache door mask, both pipe variants, and the wide-lookup regression from the first flight variant. No new flags, formats, production defaults, or live service changes. Selected stack: six independently preserved patches. 33 baseline and 34 selected focused checks, 24 race-enabled checks, and a standalone build passed. 13 checks also passed with MA17–MA21 combined.
