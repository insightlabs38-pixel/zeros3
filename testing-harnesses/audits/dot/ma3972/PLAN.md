# MA3972: real signed cold/warm scope holdout
After the independent sparse patch qualifies, price actual
loopback-signed reconciliation through existing source/dest
endpoints. Same 96-key scope differing at one key, interleaved
stock/experimental mode, cold cache resets and warm repeats.
Then journal-update the actual cached scope past 128 populated
leaves, compare exact plan and persist tree identity, and exercise
two-entry eviction with distinct prefixes. Both modes retain exact
auth checks and relative-key results. Native process allocations
and warm/cold endpoint times, no deployed throughput claim.
