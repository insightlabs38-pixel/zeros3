# MA1005: bit-patch reads allocate less for a verified multi-source COPY

All 1,080 signed native ranges and 12 full exact restores matched. Three separately screened changes: sparse source memo, exact join capacity, and wide shifted-bit copying. These are actual engine reads with controlled valid stored programs, not claims that the optimizer would choose the same program on release archives. The source-load counts and bytes were identical for each arm/lane.

| Shifted PE, 2 KiB source members | Stock allocation / group | Exact join capacity | Ratio |
| --- | ---: | ---: | ---: |
| Six 4 KiB reads | 3.69 MB | 3.08 MB | 0.833× |
| Six frame-crossing reads | 5.31 MB | 4.05 MB | 0.763× |
| Six 512 KiB reads | 37.67 MB | 27.26 MB | 0.724× |

Aligned 64 KiB-member ELF control stayed within allocation noise. Sparse memo saved only ~4.4% in the narrow PE lane and nothing wide. Wide shift alone did not reduce allocation, and timing was not stable versus A/A; hold each. Qualify exact join capacity separately in MA1011. No format or read verification changes.
