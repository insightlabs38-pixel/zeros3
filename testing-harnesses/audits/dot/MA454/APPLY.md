# MA454: the full optimizer honors its modeled read budget in this fixture

Start each scratch store from a proved 32 KiB shared basis plus an existing compiled relative target. Run the optimizer dry, verify the target's authority did not change, then apply with a modeled 2.5× sparse-read limit and new compiled generation disabled. Repack and collect, reopen, and verify both original release outputs whole and by range before recording physical storage.

| Family | Stock plan | Corrected plan | Stock → corrected total allocated bytes |
|---|---|---|---:|
| Lua | keep compiled | CDC | 475,136 → 851,968 |
| nginx | keep compiled | CDC | 1,392,640 → 2,682,880 |
| zlib | keep compiled | CDC | 1,978,368 → 3,059,712 |

Dry-run and applied plans agreed in all three families, and deep verification passed. This is the expected **larger-storage** outcome of enforcing the requested modeled budget, not a free speedup. No previously unbudgeted policy was changed or tested as a deployment default. The exact-component profiler makes the decisions consistent with the existing profiled control, but its elapsed-cost estimate still needs calibration on large zlib frames (LR240). Keep the correction available separately instead of silently changing the cumulative overlay.

Reproduce using [the exact original MA454 patch and source pin](README.md) with the LR222/LR236 original inputs plus the included native optimizer plan test: `go test -count=1 -run '^TestMA454NativeBudgetPlan$' -v`. Use `MA454_CANDIDATE=1` on the patched build. All authority changes are confined to fresh local test stores.
