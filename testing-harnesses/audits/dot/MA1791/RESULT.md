# MA1791: recover the chunk buffer after unified transaction publication

Native signed known-length PUT benchmark on DF79. The unified writer takes over chunk views from the segment sink but used to let the owner buffer be garbage-collected rather than return it to its size-class pool. The experiment carries the owner until the root publication queue has fully joined the segment commit, then returns the buffer. Existing split publication is a control. The prior commit and fsync sequence, durability conditions, and byte layout are not changed. Three rotated pairs per arm; every ETag and 2,496 whole signed reads after reopen matched.

| Workload | Median allocated bytes, current → recycle |
|---|---:|
| Unified, 96 × 384 KiB, serial | 46,727,960 → 5,857,080 (−87%) |
| Unified, 96 × 384 KiB, 6 clients | 56,788,472 → 15,626,928 (−72%) |
| Unified, 128 × 32 KiB, 6 clients | 9,118,392 → 3,948,216 (−57%) |
| Split, 96 × 384 KiB, 6 clients | 12,657,416 → 13,455,304, unsystematic; recycling path is not used |

Large and variable fsync timings make a latency comparison inconclusive; the serial lane included unusually slow peer samples. Report this as a strong allocation reduction, not a throughput or peak-RSS result. The final patch needs the conditional-rejection, failed-commit, concurrent group, reopen, and producer identity qualifications tracked separately.

Reproduce on a disposable pinned source copy: apply `generate.py`, gofmt, add this root test, run `go test -short -v -count=1 -run '^TestMA1791ReuseTxnPutBuffers$'` with **GOTMPDIR** on ext4.
