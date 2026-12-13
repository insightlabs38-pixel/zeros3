# MA2713: Bound read results when a verification plan shares no reads

When every read serves one reference, first-use order is read-ID order.
The serial verifier can consume immediately; the parallel verifier keeps
one result per pending read in the existing claim window. The result
is copied out and its slot cleared before the next read can reuse that
slot. Read order and dispatch barriers are unchanged. A plan that serves
multiple references from any read still uses the original tables.

The before/after test compares healthy results and exact damage reports
with unique and reused reads, two budgets and 1/2/4/9 workers. Six
focused and six race groups passed, including production and loose-store
verification under injected changes.

On 32,768 small unique records, five paired warm local execution runs:

| Workers | Allocated bytes, stock → ring | Paired elapsed ratio | Faster pairs |
|---|---:|---:|---:|
| 1 | 38.93 → 37.49 MB | 1.033 | 2/5 |
| 4 | 38.97 → 37.49 MB | 0.924 | 5/5 |

These are execution-stage allocations and timings, not whole-verify
wall time or peak RSS. The serial control was mixed; select this
primarily for bounded execution bookkeeping. Production-format bytes,
whole-plan arrays, and read cache admission are unchanged.

Code-only against MA2709 `181564091a87c519b101d643ddbbba4376b92c61`.
Result engine blob: `7ba35cec2c13db769803a2b8ea53703d51120ff1`.
