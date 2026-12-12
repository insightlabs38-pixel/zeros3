# Bundle audit decision points

- Keep the standard reader size: larger passive scratch is
  preferable to a 9→124 call increase on the current wide file.
  The candidate only sizes the payload buffers against the
  verified inventory and defers successful-path diagnostics.
- For export, discard duplicate parsing, never digest evidence;
  emitting a manifest after a completed exact plan requires the
  reread bytes to match that already-validated manifest's SHA.
- Large random digest sorting improved, but the pure reverse
  lane was nearly 20x slower. Require a bidirectional, cheap
  algorithm-selection guard with almost-monotone controls.
  A guard can only choose the sort, never change its comparator.
- A heavily deduplicated owned plan should not pin its prior
  occurrence array across another plan's build. Measure live
  heap after collection, cumulative allocations and isolated CPU
  as different objectives. Do not call allocation a storage win.
