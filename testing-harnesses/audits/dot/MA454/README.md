# MA454: price retained compiled recipes when enforcing explicit read limits

LR239 confirmed the generic retained-record layout can count only two components at p95 where the same frame work touches 6–40. Test using the existing exact frame profiler whenever an active sparse or whole read budget needs the retained compiled record, even when the generation flag is off. Unbudgeted behavior and creation of new compiled recipes do not change. No new CLI flag, data format or cache identity.

Use three verified release pairs as existing relative authority records with shared 32 KiB pins. Compare on the same immutable graph: generic costing, explicitly enabled frame profiling, and sparse/whole budget checks with generation disabled. Compute the actual optimizer node budget decision against each node's ordinary CDC option; this first test does not apply a plan.

| Pair | Generic sparse / whole ratio vs CDC | Profiled sparse / whole ratio |
|---|---:|---:|
| Lua | 1.37× / 3.54× | 5.98× / 7.42× |
| nginx | 1.31× / 3.46× | 6.29× / 6.82× |
| zlib | 1.77× / 4.19× | 12.21× / 10.17× |

The generic path accepts all three at 2.5× sparse or 6× whole; the budget-aware candidate matches the explicit profiler and rejects all three at those limits. No-budget criteria stay identical. Exact source/read integrity, DF45 producer identity and DF17 unchanged-default tests passed. Local graph builds added roughly tens of milliseconds per one-compilation cell, a real cost when many stored recipes need pricing. These limits are based on the model, not a guarantee about elapsed service latency.

Keep the patch for full native optimizer dry-run/apply and portable-pin qualification before selecting. Reproduce on the exact MA451 DF49 overlay with original LR222/LR236 inputs and the LR232 compiler helper. Run the included test stock and after independently applying this patch, with `MA454_CANDIDATE=1` only on the patched build.
