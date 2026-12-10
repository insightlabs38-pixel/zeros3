# MA836: precise REF ownership makes the leaf optimization useful on REF
Private scratch is eligible when there are no structural OFS children, and every output still receives its exact canonical object ID. If that verified identity actually has REF dependents, clone the buffer before retaining it as the next base. Against the stamped [MA833](../MA833/RESULT.md) conservative policy:

| Workload | Clone-only CPU | Clone-only allocated bytes | Actual promotions / borrows | CPU wins |
|---|---:|---:|---:|---:|
| Git REF | .671 | .197 | 45 / 960 | 7/7 |
| Libarchive REF | .623 | .223 | 90 / 962 | 7/7 |
| Git OFS | 1.008 | 1.000 | 0 / 915 | 2/7 |
| Libarchive OFS | 1.020 | .990 | 0 / 872 | 2/7 |

All entries, object identities, counts and sampled resolved bytes match in all eight fixture shapes. The 12-object SHA1 OFS clone control showed a one-run-set 17% CPU/byte increase despite identical branch geometry, so repeat it on frozen clean binaries before any generalized no-regression claim. The remaining tiny controls were around parity. Two timing areas are independent: compare the subsequent full native constructor separately.
The optional ownership-transfer arm detached only 6 and 4 payloads on the REF histories. It had lower CPU in this screen, with essentially unchanged allocation relative to cloning. Carry only the simpler clone-only version into qualification; a small unmeasured retention/cache effect is not enough reason to retain a second heuristic. [168 measured rows](raw/matrix.log), [summary](raw/summary.txt).
