# MA3110 · A pinned archive read survives generation replacement

In all three normal and all three race controls, a blocked historical
lookup pinned the old generation. An ordinary write and generation
consolidation completed while it waited. With the page cache disabled,
the resumed lookup read and checked one real page from the old file,
returned the exact archived body, and left the successor readable.
An internal stale-damage report did not poison the current generation.

This is an experimental lifetime proof, not the selected archive
patch and not p95 evidence. Continue to use the mutex-preserving
point reader until MA3128 compares actual concurrent traffic.
