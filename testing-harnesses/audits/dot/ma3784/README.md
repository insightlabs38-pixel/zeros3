# MA3784: structural nested delta base read attribution

Pinned unmodified DF108/109 owner, with an independent trial adapter
for the existing native CAR and flat TAR ranges. Both normal and race
returned the exact original descendants: four signed ranges and one
whole signed reply per arm for each fixture. Both checked the published
base and proved the descendant had taken the authoritative range route.

Medians per normal stock or candidate batch of 12 fresh nested reads:

| Input | Median stock/candidate elapsed (ns) | Allocated bytes | Fetched bytes | Materializations |
| --- | ---: | ---: | ---: | ---: |
| car1 | 60,078,201 / 1,586,619 | 82,993,208 / 1,772,856 | 25,227,792 / 496,090 | 12 / 0 |
| car2 | 61,293,515 / 1,167,311 | 90,868,424 / 1,643,272 | 27,556,860 / 455,384 | 12 / 0 |
| tar | 113,024,607 / 1,700,666 | 101,162,788 / 2,762,472 | 46,632,960 / 1,360,773 | 12 / 0 |

The 10 baseline and five candidate prices are interleaved. Fetched
bytes are the engine's component logical count, not filesystem I/O.
These are forced real structural representations and small selective
delta reads, not an optimizer default, prevalence or whole-read speed
claim. The test-only toggle is not a patch to apply as-is.
