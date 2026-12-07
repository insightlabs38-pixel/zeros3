# MA546: the dense dictionary cell did not reproduce under either pinned control

**13,824 exact native ranges**, one real 256-column Snappy dictionary fixture, three sizes, both calibrated CPU masks, four exact-binary variants including stock alias. Previously held compact and field-view binaries are unchanged and their recorded hashes were verified.

| Dense 64 KiB relative to identical stock alias | Lower logical ID, two pairs | Higher logical ID, two pairs |
| --- | ---: | ---: |
| Compact (MA540) | 1.039× / 1.044× | 0.836× / 1.024× |
| Compact+fields (MA545) | 0.951× / 0.921× | 0.844× / 1.023× |

The earlier large unpinned dense discrepancy did not hold on either affinity. This does **not** prove the stack change caused it; both candidates now test relatively well on the contested input. The field version preserves the memory reductions and a smaller compiled common frame, so it is the candidate to forward together with the already-selected namespace change. Exact batch [MA549](../MA549/PLAN.md) redoes read/producer controls on that final combination.
