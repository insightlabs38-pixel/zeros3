# MA1872: Unlimited Verify can trade faster checking for slower readers

Stock DF79 vs clean MA1863, six rotated pairs per layout, ext4 scratch.
Two paced signed range clients start with back-to-back complete Verify
passes, and verification continues until both finish. All 5,376 reads
were byte-exact. Every completed Verify report matched its reference.
Unlike [MA1868](../MA1868/), all 224 reads per process are inside the
contention window.

| Fixture | Reader trace stock→scratch | Completed Verify passes before last read | Median trace p95 |
|---|---:|---:|---:|
| Raw 64 KiB | 362→840 ms | 5→18 | 941→1634 µs |
| DEFLATE 64 KiB | 382→1027 ms | 3→12.5 | 1672→1829 µs |

The optimized worker performed more maintenance and the readers took
longer under an unthrottled loop; less allocation is not a latency
guarantee. Counting the final pass, allocated MB was 525.68→114.03
(raw) and 375.12→99.72 (DEFLATE), despite more completed work in the
optimized variant. Different verification counts prevent a direct
per-request interpretation of the allocation figures.

This is a synthetic contention control with fixed paced clients, not a
network or production load result. Hold offered maintenance starts or
rate fixed in a separate experiment before comparing foreground fairness.
Use the adjacent test and launcher on stock DF79 and clean MA1863.
