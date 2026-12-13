# MA2715: Store one issue pointer per affected verifier slot

Whole collection either settles a root and records at most one
issue, or schedules it for hashing. A hash worker also reports at
most once for that root. Keep this invariant explicit, preserve the
original collector call signature, and publish an affected page
with compare-and-swap before its distinct hash workers write slots.
The final report still follows unchanged manifest order.

This replaces MA2711's per-slot slice headers; it does not depend on
that patch. Six focused and six race groups passed, including
multiple concurrent writers to one page, window partitioning and
exact reports for damaged content, lengths and digests.

| Collector fixture | Stock → slots allocation | Stock → slots median |
|---|---:|---:|
| Healthy, 1,048,576 roots | 25.17 MB → 9.5 KB | 3.49 ms → 2.6 µs |
| Clustered, 1,048,576 roots | 25.17 MB → 21.4 KB | 3.59 ms → 6.7 µs |
| One report per page | 25.21 → 9.80 MB | 3.58 → 2.24 ms |
| All 16,384 roots damaged | 1.18 → 1.20 MB | 1.26 → 0.97 ms |

These are collector allocations and timings, not full verify results.
The densest controlled case still allocates slightly more, but the
every-page regression of the slice-header experiment is gone.
Code-only independently against MA2709
`181564091a87c519b101d643ddbbba4376b92c61`; result
`17366af9e11ab36fec3cead8ea1a38f4a478f827`.
