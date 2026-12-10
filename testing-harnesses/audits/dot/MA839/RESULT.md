# MA839: precise REF reuse holds in full native construction
Compared exact stamped MA833 and MA838 as separate fresh-process binaries. Native manifest construction, verified recipe identity, authority publication and exact readback all passed. Timing covers construction (including its normal proof), not the initial PUT or later publication/read. Seven interleaved pairs per large fixture:

| Workload | Paired CPU | Wall | Allocated bytes | CPU wins |
|---|---:|---:|---:|---:|
| Git REF | .788 | .849 | .470 | 7/7 |
| Libarchive REF | .739 | .812 | .479 | 6/7 |
| Git OFS | 1.027 | 1.040 | 1.000 | 2/7 |
| Libarchive OFS | .980 | .939 | .997 | 5/7 |

Separate 13-process-pair tiny controls (384 loops per process) had exact object-ID receipts and allocation parity. The SHA1 OFS slowdown from the earlier screen did not reproduce (CPU .998), but SHA256 REF landed at 1.080 CPU / 1.056 wall while SHA256 OFS went the other direction. Do not claim universal parity or a large SHA256 benefit from this set. Keep these scope limits if reusing the [MA838 patch](../MA838/RESULT.md). [Paired summary](raw/summary.txt), [56 native receipts](raw/native-receipts.txt), and [104 tiny receipts](raw/tiny-receipts.txt).
