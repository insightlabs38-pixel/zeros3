# LR228: packing small chunks helps size, not source lifetime

Repeat LR224's native archive, prune, reoptimize and reopen proof with small packing enabled throughout. Exact real release input, cache config and prune policy are unchanged. Compare the complete allocated store, independently of package bytes.

Small packing brings the compiled nginx pair to 1,695,744 B, compared to 1,859,584 B without it. After pruning and native survivor reoptimization, the small-packed compiled store still allocated 1,544,192 B vs 1,490,944 B for the stock CDC survivor (53,248 B larger). All 21 removed-basis chunks remained necessary to the kept representation. Lua dropped the five old raw basis chunks and returned to CDC with or without small packing.

Physical locality improves retained layouts but does not change which sources a delta keeps alive. Use small packing as an explicit companion to compiled transforms when the role fits, and test orientation or reoptimization independently for retention. No default change. Reproduce on selected MA443 with the LR222 archives and helpers, using the included test.
