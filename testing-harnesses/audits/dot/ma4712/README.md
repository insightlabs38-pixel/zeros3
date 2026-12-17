# MA4712 complete: direct locator preserves real offload metadata

On exact DF121/122 the test-only direct lookup matched every keep
decision, cold inline-manifest residency, pack ID, prune cohort,
object group and byte offset. It verified the actual signed writes,
reopened bodies, and deep verification. Both normal and race passed;
the race retry moved the managed endpoint's fixture files to ext4
after the earlier 507 and reused the exact ordinary receipt.

With 1,024 hot roots and cohorts enabled, median ordinary wall per
three plans was 15.13 / 8.67 / 15.07 ms (stock / direct / stock),
but the ignore-cohort control did not beat both stock medians. Memory
was effectively flat from the binary baseline in this full path.
Race again improved the cohort-enabled hot case, not all cases.
[MA4716](../ma4716/README.md) isolates the large resident-index
classification gain; [MA4720](../ma4720/PLAN.md) tests the persisted
locator before selecting any policy.
