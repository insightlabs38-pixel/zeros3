# Superseded by MA4156: do not rerun the mixed-cache attempt

The normal attempt intentionally refused nine zero-backing-read scopes
because it did not explicitly set the independent verified chunk cache.
No product failure or partial quantitative result was inferred.
[Exact failed measurement attempt](../ma4156/raw/ma4136-mixed-cache-refusal.log)
is preserved unchanged. [MA4156](../ma4156/RESULTS.md) replaces it with controlled
zero/32MiB verified-cache runs, 216 matching normal/race rows and exact
signed current plus archived reconstruction. Native recovery must skip
this experiment and retain the corrected receipts.
