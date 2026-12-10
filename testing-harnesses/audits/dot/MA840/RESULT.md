# MA840: stop copying single compressed pieces on verified Git reads
116 fresh process receipts exercised the **actual Git decoder** six times per whole-read lane and six times per 4 KiB range lane, with exact body and representation ID. Each process built/published on stamped MA833 before selecting the read variant. Times cover the two read lanes together.

- Single-piece borrow only: paired allocated bytes .837/.851/.849/.871 on Git OFS, Libarchive OFS, Git REF and Libarchive REF. CPU .954–1.002; no latency headline. Take this smallest change into native qualification.
- Header buffer only: 19–26% fewer allocation events but negligible allocated bytes; Libarchive REF CPU 1.100 and Git REF wall 1.094. Hold independently.
- Combined: 29–35% fewer allocation events and 14–17% less allocation volume, but the smaller single-piece change achieves nearly all of the byte benefit without taking the header candidate. Small SHA-256 was an exact-output control, not a timing result. [Paired summary](raw/summary.txt) and [receipts](raw/receipts.txt).
