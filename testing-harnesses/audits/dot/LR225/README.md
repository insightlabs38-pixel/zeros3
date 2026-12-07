# LR225: filesystem rounding explains the pack/total discrepancy

Repeat the native optimizer with compiled transforms and small-pack placement toggled independently. Reopen and prove exact release bytes. Count actual allocated blocks by file class and verify the class sums equal the native total. This separates data-layout costs from optimizer pricing and the on-disk plan cache.

| Family | Stock archive, total | Compiled, small packs off | Compiled, small packs on |
|---|---:|---:|---:|
| Lua | 573,440 B | 606,208 B | 565,248 B |
| nginx | 1,871,872 B | 1,859,584 B | 1,695,744 B |

With small-pack placement off, compiled translation left 10 loose chunks using 106,496 B for Lua and 44 using 233,472 B for nginx. Both classes had zero loose-file allocation after small packing; the smaller net reductions (40,960 and 163,840 B) include the new pack. The plan cache's allocation did not change between these cells. For these pairs, using the existing two options together is more effective than adding LR222's new directory. It does not solve LR224's retention problem or justify a global default. Reproduce on selected MA443 with the verified LR222 release archives and this native test.
