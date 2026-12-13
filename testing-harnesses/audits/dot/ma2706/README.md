# MA2706: guarded in-place digest sort in the actual bundle planner

Apply `guarded-bundle-inventory-sort.patch` to the MA2700 bundle engine
`c46912a3a8a9f8f4167c541cac37f62c09b258c4`. Inputs below 1,024 rows,
with little order disorder in a bounded sample, or with strongly skewed
first-byte buckets keep the existing comparison sort. Otherwise the
first byte is partitioned in place, with the exact existing full-digest
comparison inside each bucket. The checked reduction is unchanged.

[MA2702](../ma2702/README.md) measured the alternative on three real
release-member streams and deliberately skewed/ordered controls.
The selected width and comparator add no second descriptor array.
No format or wire changes, and no claim about total export time.

This is a source-only add-on with a narrow test scope; the generated
source stamp must be refreshed when folding it into a combined stack.

Five focused and five race checks passed, including byte-identical
delta export, wide manifest ordering and canonical export lifecycles.
