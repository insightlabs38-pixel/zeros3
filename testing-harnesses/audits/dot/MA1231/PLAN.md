# MA1231: price short scan-window buffers separately from budget admission

DF55 already coalesces sequential scan GETs, but each window charges
and obtains 4 MiB even when its immutable short pack needs much less.
Screen pooled 128 KiB/512 KiB/2 MiB size classes with the stock charge,
then independently charge the actual buffer class. Compare same
whole-pack bytes under deterministic simultaneous readers before
making any concurrency/performance proposal. Record actual leased
bytes, peak budget charge, failed admits and origin GETs/bytes; include
wide packs that still require full windows. No default change.

Before measurement: at 64 MiB, a 4 MiB charge admits sixteen pinned
initial windows regardless of payload; leaving that charge unchanged
should leave its lack of coverage unchanged when more readers arrive.
With class-sized charging there should be room for all short first
windows if measured class sizes still fit. All workers wait after the
initial exact read, so those first leases coexist. Release them before
joining, verify entire pack digests, and distinguish actual leased
payload memory from stored pool capacity or whole-process RSS.

Fixture correction: the first tiny-object build produced small packs
that were not eligible for offload. The screen uses normal sized
objects, splits their raw bodies into small replacement packs, and
counts only physical bodies actually verified and published remotely.
