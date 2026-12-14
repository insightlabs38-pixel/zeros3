# MA3104 · Adjacent dirty-key repeats and graph mark overflow

On 12 real-store epochs per focused/race phase, an adjacent-key
deduplication shadow kept one current-key note and one history-key
note for repeated operations on the same key. With the deliberately
small log cap, stock rebuilt twice while the candidate advanced both
epochs incrementally. Alternating and unique keys still used the
ordinary overflow rebuild. Every outcome matched independent full
reachability and verified pack-usage counts.

This proves the mechanism, not frequency at the production cap or a
foreground performance gain. Keep default unchanged until the unique
long-key comparison and realistic write/mark cadence justify it.
