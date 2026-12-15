# MA3768: test hidden FIFO backing after pressure removes its prefix

A Go FIFO backed by a resliced array can keep the original allocation
after large front eviction even if visible capacity looks small.
MA3752 clears discarded keys and compacts stale tickets under root
churn, but pressure from other entry classes can evict many otherwise
live roots without another root write. Test giant and gradual pressure
using real native cache ownership with synthetic, explicit entry charges.

Compare the clean ticket patch with an experimental dead-prefix counter;
when discarded slots exceed remaining backing room, detach the current
roster in order. Reset the counter on real growth, compaction or purge.
Require exact surviving root identity, live FIFO order, charge and
other-class entries. Force GC and distinguish queue footprint from
retained map capacity. No default timing, cache size or disk change.
