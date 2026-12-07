# LR162 complete: sampled manifest coordinates survive held-out lookup tests

**PROMISING, isolated model only.** Read the native served index's cumulative 64-bit ends, chunk digest lane, half-open range convention and binary row bounds. Experiment: replace the ends lane only with 32-bit relative ends and an absolute 64-bit anchor per 32 or 128 rows. The adaptive controls use absolute 32-bit offsets below the 4 GiB boundary; the fixed restart controls are independent of object length. Byte order, digest data and persistent format do not change. With native 256 KiB maximum chunks, 128 validated lengths sum to at most 32 MiB per group.

| Shape | Fixed 128 / stock across 6 shape/seed cells | A/A | Ends lane |
|---|---:|---:|---:|
| Discovery 32 rows | 1.012–1.147× | .946–1.128× | 256→136 B |
| Discovery 512 rows | .938–1.008× | .959–1.191× | 4,096→2,080 B |
| Discovery 16,384 rows | .749–.917× | .896–1.022× | 131,072→66,560 B |
| Discovery 65,536 rows | .795–.888× | .959–1.043× | 524,288→266,240 B |
| Confirm 16,385 rows | .850–.902× | .989–1.027× | 131,080→66,572 B |
| Confirm 65,537 rows | .776–.975× | .927–1.063× | 524,296→266,252 B |

Each run compares row number, chunk start and end against stock before timing. Two acquisitions give 36 panels × 65,536 coordinates = 2,359,296 coordinates, each checked in four alternatives. The confirm program also checks every first/last byte on exact total lengths 4 GiB−1, 4 GiB, and 4 GiB+1. Seven rotating timed repetitions, no I/O, independently generated bounded width distributions and varied locality. Large fixed-128 passes the confirmation gate. Savings are near half of the ends lane, but only about 9.8% of the combined digest-plus-ends lane; no persistent-storage savings claimed.

Next: MA263 native cache charge, sequential traversal, boundaries, and packed/loose signed-range checks. Keep stock for narrow cases. Research cautions and source methods are in SOURCES.md. This model does not select a patch.
