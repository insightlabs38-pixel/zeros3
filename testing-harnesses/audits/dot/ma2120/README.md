# MA2120: reduce work before publishing a sealed journal segment

Seal independent byte-identical clones of each native test store.
Compare stock, fold the expected outer digest from the first
body SHA plus trailer rather than rereading all output, right-size
the staging verifier's buffer, and both. Every arm still runs the
independent staged-file hash, index, and exact decoded source proof.
All 40 arms produced identical physical segment bytes and descriptor
bytes within their lane; sampled objects matched after reopen.

| Segment bytes | Stock allocated | Size scratch | Fold outer SHA | Both |
|---|---:|---:|---:|---:|
| 17,070 | 2,505,496 B | 1,475,352 B | 2,472,520 B | 1,442,376 B |
| 1,473,399 | 5,209,952 B | 5,201,768 B | 5,168,792 B | 5,168,792 B |

Small-segment scratch alone saves 41.1% allocation in all five
pairs, with mixed timing. The fold avoids a distinct complete
logical read pass but did not measurably improve the large native
seal by itself. Do not infer physical disk traffic from this test.
Qualify the minimal scratch change separately (MA2123), and retain
the digest-fold experiment without changing the default.
