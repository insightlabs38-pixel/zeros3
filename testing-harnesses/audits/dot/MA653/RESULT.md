# MA653: right-size native verification reader for small packs

700 exact native full pack checks: five raw/encoded shapes, A/A plus independent reader/record bounded variants and their combination, two pins, 14 receipts per pin/arm/case. Every case matched the original pack digest and entire decoded record index. Same ephemeral store setting, native v2 pack builder and same proof path. Results are warm small/large pack microbenchmarks, not global verify throughput.

- **Reader only:** 33 KB raw, 1.58 MB → 0.57 MB allocated, 187–271 µs → 71–74 µs. 132 KB raw, 1.58 → 0.67 MB and 322–402 µs → 186–200 µs. 405 KB coded, 1.91 → 1.20 MB and 3.57–3.94 ms → 3.15–3.21 ms. At 4.37 MB coded and 10.49 MB raw, capacity was unchanged; no large-pack benefit claimed.
- **Reader + bounded records:** small allocations fell further (33 KB raw to 0.31 MB, 405 KB coded to 0.77 MB). It was less consistently fast than reader-only in raw cases, and had a small dense-raw timing regression at one pin. The record-size pass is therefore held, not silently bundled.
- **Choose the simpler reader-only candidate** for clean legacy/empty/abort/truncation and real signed remote proof checks. The structural pass already checks header/footer/index and size; bound the 1 MiB bufio capacity by entire body extent, leaving proof, decode, checksum and large reads intact. Nothing changes disk format, signed APIs or cache behavior.

[Patch](reader-only-df55.patch) independent on stock closed DF55; not selected yet. If reducing repetition for larger packs, test per-worker scratch reuse with an explicit retained memory budget, not a global pool by default.
