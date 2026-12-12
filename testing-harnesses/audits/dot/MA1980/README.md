# MA1980 — operation-scoped sparse backup copy buffer

Four rotated pairs on actual ext4. In the 192-file lane captures exactly 373,182 logical bytes per arm. The 199-file
lane includes sparse and all-hole files plus a dense file (95,945,577
logical bytes). Both arms produce an identical inventory SHA-256,
file count, logical byte total and summed st_blocks allocation.
Selected output and input files also matched by independent SHA-256.

| Lane | Median cumulative process allocation | Allocated ext4 file bytes, both |
| --- | ---: | ---: |
| 192 metadata files | 201,690,680 → 306,116 | 737,280 |
| 199 mixed files | 209,079,616 → 1,398,432 | 1,961,984 |

The scratch is allocated only for the first reported data extent,
grows by powers of two to at most 1 MiB and is reused serially.
CPU and wall times are in the receipt; the big stock CPU outliers
are not suitable as a headline benchmark. This is a capture-phase
allocation measurement, not retained heap or whole-backup speed.
