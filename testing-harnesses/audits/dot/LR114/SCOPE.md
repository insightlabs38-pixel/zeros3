# LR114: reuse authenticated paged catalog structure, not physical proof

Compare restoring root row objects, reusing exact canonical entry JSON,
and caching recently decoded pages after each fresh read+digest. Use
native repeated, alternating and moving roots, with tight temporary
caps. Recompute each snapshot's separate portable digest before
returning a summary. Demonstrate that changed or missing page bytes
cannot pass after a cache hit. No maintenance or default change.
