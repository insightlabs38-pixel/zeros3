# MA142: reuse read handles and stream proof-only loose files

**EFFECTIVE in the destination-proof path; select both scoped handle changes and lazy streaming.** Preferred base is MA141 on closed DF44. See raw/selected-hash.txt for exact patch and source SHA-256. No root engine edits on the publication branch.

The two parallel destination proof passes already provisioned per-worker pack handles for the non-placement case but ignored them in the placement case. The serial redundant-loose verifier also reopened for every packed proof. Reuse those private handles within the existing loops, then close; snapshot changes or pack switches invalidate the handle. Every candidate still gets the same tier/skip, header, codec, length and SHA-256 checks, including duplicate and hot-only loose fallback.

| Local packed workload | Old opens | Reused handles |
|---|---:|---:|
| 96 records in one pack, two workers | 96 | 2 |
| 384 records in four grouped packs | 384 | about 6–8 |
| 384 alternating records | 384 | 384 |

Local 64-byte grouped proof wall ratios were about .29–.30×; 4 KiB grouped .51–.70×. The initial wide cells had material timing swings. A 240-trial warmed same-file replay at 64 KiB did not reproduce the initial regressions: paired medians .925–.997× with GC disabled and .844–1.023× with ordinary GC. These isolate proof loops, not rebalance throughput or remote performance.

The independent loose case now hashes bytes as they stream, keeping 4 KiB local scratch for small files and a lazy reusable 32 KiB worker span for larger ones. In a 96-file proof lane, total allocated bytes dropped from **7.11 MB to 47.4 KB** for 64 KiB objects and **51.16 MB to 47.4 KB** for 512 KiB objects. The smaller 64-byte/4 KiB lanes both used 14.6 KB. Empty/corrupt/missing inputs preserved the prior digest decision and fallback errors.

**Native proof:** ordinary tier/rebalance, corruption, duplicate, crash, multipart and concurrent maintenance qualified. Authenticated loopback offloaded eight packs, explicitly compared direct and cached proof for 32 records across four remote stubs, then verified all object bodies. See QUALIFICATION.md for race/vet/build. Keep parallel-only, serial-only, eager streaming and combined controls as independent artifacts.
