# MA3137 · Scrub assignments, sparse blocks and actual remote GETs

On the pinned DF95/96 engine, scrubbed the same physical inventory
before and after ordinary cold offload into a signed loopback store.
A budget just below the first pack assigned nothing and sent no GETs.
An exactly fitting first pack plus its resumed suffix returned the
same pack and indexed-record totals as the unsplit proof. Whole
objects remained exact after reopen.

Across the 13-pack lanes, assigned file lengths were about 13.06 MB,
although the local pack files used only 114,688 allocated bytes.
Fresh signed GET responses carried 13.03 MB. Both individual-pack
offload and three bundle objects sent 12 GETs for the covered range;
bundling did not reduce this scrub's request count. Numbers exclude
sidecar-file allocation and refer to this stable loopback fixture,
not arbitrary WAN caps or cross-generation cursor behavior.

The assigned-size budget is not a sparse-disk usage budget.
No scrub behavior is changed. MA3147 tests bounded range grouping
separately before proposing any shared physical-read path.
