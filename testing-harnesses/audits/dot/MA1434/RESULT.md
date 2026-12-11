# MA1434: graph invalidation works once counts are actually primed

One unchanged graph-delta mark after building the graph established the missing prior usage snapshot diagnosed in MA1433. Only then did the test change roots. On the warmed real history panel, all 24 candidate transitions exercised incremental invalidation and matched the forced-fresh probe decisions and outputs, and 15 unchanged marks kept their memo without sampling payload again. The incumbent differed on six developmental shapes. All clones retained exact data and passed deep verification.

The second control released 12 chunks whose content appeared in two physical packs. The nonprimary pack's 128 primary-live rows and byte geometry did not change. Both affected memos were nevertheless invalidated, the unrelated pack retained its memo, and the recalculated nonprimary estimate exactly matched a fresh sample. This is direct evidence against using primary-only counts to invalidate every physical-pack sample.

This validates a warmed graph path in scratch, not the cold/rebuild path. MA1430 remains the separately qualified narrow prune watermark and fairness result. Do not stack the experimental code, or use it where prior usage counts are absent; a combined design needs to certify which mark each estimate describes and measure the remaining fallback.
