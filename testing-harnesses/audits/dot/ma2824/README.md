# MA2824: guard the backing capacity of compact-plan views

The guard keeps common contiguous views; if they would retain more than
12.5% spare capacity (with a 64-row floor), keep one exact-sized copy
instead of one growing copy per batch. All group boundaries, row order
and pack output stayed exact.

- **High-spare planner, 65,536 rows:** guarded views cut allocations
  51.9% and CPU 52.0% vs stock, with 4.7% fewer retained row slots.
  Unguarded views retained 90.6% more row slots. With ordinary spare
  capacity, the guard preserved the fast path and held 7.2% more slots.
- **Applied, 16,384 valid loose archive-slice records:** guarded views
  cut allocations 2.7% in every pair. CPU and wall times did not
  establish a robust improvement. Across 18 native compactions, all
  six packs per run were identical (3,211,744 total bytes), deep
  verification passed, and all 144 signed ranges matched after reopen.

Preserve the guarded variant as a modest memory candidate. This is a
deliberately dense loose-store fixture, not ordinary ingest or a claim
about typical maintenance. Keep the unguarded variant out. Each complete
paired cohort is independently retained to support resume.
[Summary](raw/summary.json) · [applied evidence](raw/dense-applied.log.gz).
