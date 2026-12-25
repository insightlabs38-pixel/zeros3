# 1202 — bounded length-aware healthy manifest receiver

Test-only exact native operation fork against DF179. Known successful HTTP response size between 128 KiB and 4 MiB, first 64 KiB must actually be received before exact full allocation; preserve existing response-size limit, status and SHA proof, native parser, and normal unknown/small/large fallback. The first 64 KiB is copied once. All tests are healthy, locally authenticated native source reads, no repair writes. Compare rotated arms at four exact native manifest sizes, count process aggregate allocation and elapsed, exact full source and deep. No production acceptance yet or claim regarding failure cases.


Exact original historical artifact sha256: f750d7d2f1e553bd3e9bef14d3ef51c12d8dff76c983efcab11698410d85adf8. Independent study or checkpoint; not a cumulative patch.
