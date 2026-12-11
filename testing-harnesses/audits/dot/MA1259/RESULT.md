# MA1259: a strict idle cap is not automatically a better pool

**Outcome: hold explicit free lists.** The isolated 16-lease control
compared full stock sync.Pool, clipped-class sync.Pools, and exact
24/48 MiB caps shared by the same four sizes. At eight workers,
sequential class bursts left roughly 68/110/24/46 MiB after one forced
GC, but total allocation grew from 68 MiB stock to 188/166 MiB with
the two exact caps because reuse was dropped in the full-size phase.
The exact free-list memory stayed after a second forced GC, whereas
stock and smaller sync.Pool sizes dropped close to their starting heap.

The mixed 48 MiB cap reduced total allocation versus clipped sync.Pool
(26.5 vs 38.8 MiB) but pinned 26.5 MiB after the second collection;
the same mechanism benefits narrow stable traces without guaranteeing
shape changes. Active charges and observed leased capacity are a
separate measure. Do not port a permanent free list from this idle
model; compare actual native client shape transitions first.
