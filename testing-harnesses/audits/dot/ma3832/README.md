# MA3832: borrow a single checked Git replay piece
Avoid reconstructing an identical contiguous buffer only when a zlib
entry has exactly one verified component. The multi-piece concat path,
64 MiB bound, sequential output/error behavior and final digest remain.
No format or disk footprint change.

Two native Git packs and eight historical SHA-1/SHA-256 recipes
replayed exact bytes under normal and race. A deliberately split valid
zlib stream still exercised the native multi-piece fallback, and
existing short-write/error boundaries passed. The separate read-only
producer assertion, Linux amd64/arm64 builds and exact patch inverse
closed after reconnect without repeating the ordinary/race tests.

Independent paired MA3804 replay allocated 4.96→3.34 MB on native
default/REF and 14.52→9.77 MB on full (all five allocation pairs).
The respective clean checks allocated 3.34 MB and 9.77 MB. Elapsed was
not conclusive. This is different from the MA3848 root-ID memory patch;
each has a separate source stamp.
