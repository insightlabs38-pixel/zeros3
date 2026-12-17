# MA4578: packed real-data holdout confirms a smaller practical gain

1,047 actual Go distribution files (12,593,481 input bytes) plus
an offloaded control produced a 23-file managed artifact. Exactly
6,678,780 remote bytes were verified in each capture, linked
capture and reader restore in both arms. Each of the four
stock/candidate normal/race runs also returned all 32 exact
signed object reads. The patched build here is exactly MA4564.

| Operation | Stock allocation | Scratch allocation |
| --- | ---: | ---: |
| Capture | 74.90 MB | 53.20 MB |
| Linked capture | 88.77 MB | 43.23 MB |
| Reader restore | 65.12 MB | 40.82 MB |

Ordinary process allocation includes local peer and client, not
peak RSS or device writes. Capture and restore wall time were
neutral in the ordinary pair; the linked run was shorter but
one pair and race are not latency qualification. This pack-heavy
fixture bounds the scope of MA4564's file-heavy allocation result.

The arenas were backed by the runner's temporary filesystem. This
is why the allocation comparison is useful but the timing is not
an ext4 durability or physical-write measurement.
