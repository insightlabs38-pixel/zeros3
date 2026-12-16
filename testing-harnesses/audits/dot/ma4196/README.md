# MA4196: disjoint ZN7 range geometry and a strong CDC control

18 hash-verified public Pythia/OLMo row slices (36,704,256 bytes), from
disjoint regions relative to MA4106. Three reconstructed versions per engine
store. The same 32 KiB authenticated pieces in each ZN7 arm; only logical
window width changes. Index 1 naturally used ZN7, and latest index 2 did not.
Byte-checked signed current and verified archived reads, with cache off and
a separate 32 MiB verified-chunk-cache sequence. Source counters include
bytes read by the application from pack files, not disk traffic or timing.

| Archived 4 KiB × 8, cache off | CDC | Stock 64K | 32K elements | 16K elements |
|---|---:|---:|---:|---:|
| Pythia packed bytes | 791,757 | 4,997,193 | 3,868,620 | 3,329,219 |
| Pythia packed calls | 8 | 80 | 60 | 49 |
| OLMo packed bytes | 825,184 | 4,637,580 | 3,135,005 | 2,349,707 |
| OLMo packed calls | 8 | 94 | 65 | 48 |

Ext4 allocations stayed 13,758,464 B Pythia and 15,327,232 B OLMo across
the three window widths, 23.0% and 12.8% below CDC respectively. At 16K,
warm 4 KiB had 39.6% and 46.5% fewer source bytes than stock on the two
fixtures, but both still lost to CDC for that scope. Warm 512 KiB on OLMo
reversed versus stock (1.27 vs 1.09 MB). Whole archive source stayed
essentially flat between widths and remained higher than CDC in both cases.

The directory-based shadow matched top-container payload in all 18 cold
partial scope batches. The OLMo whole read fetched ~10–11 KB more than the
unique-piece shadow. At 16K, cold 4 KiB Pythia/OLMo top-container source was
695/767 KB, versus the uniform planner proxy of 160/279 KB. The proxy
misses mandatory metadata and real payload placement. Neither shadow
predicts base access, cache hits, replay CPU or device costs. Narrower
geometry is a useful application-dependent choice, but neither it nor ZN7
is a blanket replacement for CDC. Keep defaults; MA4208 isolates actual
piece identities from exact top geometry in the graph.
