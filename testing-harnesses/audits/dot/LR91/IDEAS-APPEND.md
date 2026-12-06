- Larger serial ranges saved requests beyond 256 KiB only when actual
  pack extents were large enough. Revisit size selection with measured link
  settings and large real populations before adding tunables. Do not
  mistake cache fill's concurrency assumptions for this uncached reader.
- A pipeline could marginally help very large, high-bandwidth restores
  after request sizing, but it adds private staging space, cancellation and
  original-prefix publication obligations. Kept as a future idea only.
- The short-response retry counters omit failed-response application
  payload from successful GET bytes. Keep the independent proxy meter
  when evaluating a wider block cap, not just the successful payload total.
