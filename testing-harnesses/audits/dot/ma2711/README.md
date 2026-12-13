# MA2711: Lazy verification issue pages

Healthy runs do not populate whole-object issue pages. A page is
published atomically before independent root slots are written.
Metadata workers each own a block; hash workers can report different
roots in one page concurrently. Final traversal still preserves sorted
root order and issue multiplicity.

The first non-atomic experiment dropped a report in the four-worker
window test. Atomic publication plus a same-page multi-writer
regression test fixes that failure. Six focused and six race test
groups passed, covering the layout/window matrix and damage tests.

| Issue distribution | Roots | Stock → paged allocation | Median time |
|---|---:|---:|---:|
| Healthy | 1,048,576 | 25.17 MB → 9.5 KB | 3.34 ms → 2.6 µs |
| Clustered | 1,048,576 | 25.17 MB → 39.0 KB | 3.01 ms → 11.6 µs |
| One per page | 1,048,576 | 25.22 → 28.01 MB | 3.83 → 10.73 ms |
| Densely damaged | 16,384 | 1.32 → 1.37 MB | 1.15 → 1.79 ms |

Four in-process repetitions of collector setup and write, not
whole-verification throughput. The worst cases regress, so preserve
this as a qualified comparison, not a default recommendation. A slot
for the single permitted report rather than a slice header per root is
a follow-up. Code-only patch on MA2709 `181564091a87c519b101d643ddbbba4376b92c61`.
Result `e5484bcc7bcc66988b89090c78149edb20a43068`.
