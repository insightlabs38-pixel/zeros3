# MA4854: no extra pass to size already-buffered v1 JSON

Tested signed HTTP/2 object describe (real 64 MiB repeat-block object,
768 stored chunk references, 72,013 response bytes) and v1 negotiation
(1,024 distinct absent digests, 68,621 reply bytes). Every selected
response matched expected length and exact body; small and failed
negotiation stayed unchanged. An intentionally lower peer read bound
still rejects with the oversize sentinel in both arms. It may report a
different detail because the known-size refusal occurs before reading.
Normal and race both passed.

| Wide route/lane | Allocation kB A / known / B | Known beat both alloc controls | CPU / wall wins versus both |
|---|---:|---:|---:|
| Describe ordinary | 726 / 339 / 752 | 3/3 | 1/3 / 1/3 |
| Negotiate ordinary | 1925 / 1781 / 1921 | 3/3 | 1/3 / 1/3 |
| Describe race | 775 / 631 / 518 | 1/3 | 3/3 / 3/3 |
| Negotiate race | 2184 / 2045 / 2179 | 2/3 | 0/3 / 0/3 |

The ordinary describe experiment's two quieter rounds saved around
131–135 kB; the noisier round made the median difference look larger.
The exact reader-buffer geometry predicts roughly 131 kB, not
387–413 kB of attributable savings. The effect is real but these small
wire responses do not justify a broad header change. Price a larger
real streamed-object descriptor before recommending that narrower scope.
