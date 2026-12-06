- Consider locality windows for other already-buffered manifest queries only
  after independently profiling those callers; avoid a permanent authority cache.
- The whole-page preview is a comparator, not an additional patch to apply.
- Shift next to multipart part-number selection; this is a distinct bounded
  integer problem with different lock and write-path constraints.
