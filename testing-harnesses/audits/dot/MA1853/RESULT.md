# MA1853: A single raw read slice restores reuse in serial staging

Instrumented DF79+MA1841. Continue to use serial staging where the
existing 128-record parallel gate says so. If the private raw-read lane
is enabled, borrow one bounded slice for 16–256 KiB records, reused
across outputs and discarded before publication. The pack writer copies
it synchronously; exact verification and durability rules are unchanged.

Two rotated fresh-process pairs per layout, actual 12 MiB target:

| Go-source layout | Existing total allocated | Reused total allocated | Outputs |
|---|---:|---:|---:|
| Mixed 8–256 KiB | 71.16 MB | 11.76 MB | 5 |
| Fixed 256 KiB | 175.26 MB | 19.57 MB | 12 |
| Fixed 8 KiB | 9.52 MB | 9.90 MB | 1 |

The first two spent 461 and 576 reads, respectively, in the serial reuse
lane. The short control allocated no serial scratch. All outputs matched
lengths within each lane, carried exactly 576 records, and passed all
36 signed ranges after reopen. Median process CPU fell 301→219 ms and
1183→713 ms for mixed/wide; two pairs are not a universal timing result.
Allocated bytes are not process RSS.

The clean patch is separate; do not change pack size to enable borrowing.
Reproduce with the adjacent launcher/generator/test on MA1841, the
signed fixture helper and the LR596 corpus.
