# MA2872 — Separate typed run metadata opening costs

Compared ordinary file-backed open, exact pack-descriptor reservation,
64 KiB fingerprint/bucket CRC+decode, and the composition. Tested
the two genuinely persisted runs at 1,114,112 records plus three
small native runs from the original archive cohort. Every typed
descriptor, fingerprint, boundary and distinct count was exact.

On natural large runs, reserve alone used 0.733× CPU (seven of seven)
and 0.853× allocation; stream alone used 0.845× CPU and 0.736×
allocation. Both together used 0.898× CPU and 0.589× allocation.
On the small lane the combined arm only reduced allocation 2.7%;
standalone descriptor reserve CPU was mixed and slightly worse.
This is opening native run metadata, not full store reopen.
[MA2874](../ma2874/PLAN.md) prices borrowing the buffered portion
before any clean implementation.
